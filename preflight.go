package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// A look at the mods before playing: is anything one of them needs missing, turned off or too old? And has the
// game itself changed since it was last played with mods?

const (
	needMissing  = "missing"
	needDisabled = "disabled"
	needOld      = "old"
)

type Need struct {
	Kind    string   `json:"kind"`
	Name    string   `json:"name"` // the package that is needed
	Version string   `json:"version,omitempty"`
	Have    string   `json:"have,omitempty"`
	By      []string `json:"by"` // enabled mods that need it
	CanFix  bool     `json:"canFix"`
}

type GameChange struct {
	When time.Time `json:"when"`
	Old  []string  `json:"old"` // enabled mods last updated before that
	Of   int       `json:"of"`  // enabled mods, without counting libraries
}

// BrokenMod uses parts of the game that the installed version doesn't have (modcheck.go).
type BrokenMod struct {
	Name    string   `json:"name"`
	Missing []string `json:"missing"`
	Update  string   `json:"update,omitempty"` // a newer version of the mod
}

func (b BrokenMod) key(build string) string { return "game:" + strings.ToLower(b.Name) + ":" + build }

// broken lists the enabled mods made for another version of the game, and what tells them apart from the next time.
func (m *Manager) broken() (list []BrokenMod, keys []string) {
	all := m.brokenMods()
	build, _ := installedBuild(m.activeGameID(), m.settings.GamePath)
	newer := map[string]string{}
	for _, u := range m.updates() {
		newer[u.FullName] = u.To
	}
	list = []BrokenMod{}
	for _, k := range sortedKeys(all) {
		if r := m.state.Mods[k]; r != nil && r.Enabled {
			b := BrokenMod{Name: k, Missing: all[k], Update: newer[k]}
			list = append(list, b)
			keys = append(keys, b.key(build+"@"+r.Version))
		}
	}
	return list, keys
}

type Preflight struct {
	Broken []BrokenMod `json:"broken"`
	Needs  []Need      `json:"needs"`
	Game   *GameChange `json:"game,omitempty"`
	Loader bool        `json:"loader"` // the loader is missing
}

func (n Need) key() string { return n.Kind + ":" + strings.ToLower(n.Name) + ":" + n.Version }

func (m *Manager) needs() []Need {
	found := map[string]*Need{}
	for _, r := range m.state.Mods {
		if !r.Enabled {
			continue
		}
		for _, d := range r.Dependencies {
			dn, dv := ParseDep(d)
			if dn == "" || IsLoaderPackage(dn) || hiddenPackages[dn] {
				continue
			}
			n := Need{Name: dn}
			if dep := m.findInstalled(dn); dep == nil {
				if m.isUnmanaged(dn) {
					continue // put there by hand: the game finds it
				}
				n.Kind, n.CanFix = needMissing, m.cat.Find(dn) != nil
			} else if !dep.Enabled {
				n.Kind, n.CanFix = needDisabled, true
			} else if dv != "" && !dep.Local && dep.Version != "" && dep.Version != "0" && !m.isHK() && CompareVersions(dep.Version, dv) < 0 {
				p := m.cat.Find(dn)
				n.Kind, n.Version, n.Have = needOld, dv, dep.Version
				n.CanFix = p != nil && p.Latest() != nil && CompareVersions(p.Latest().VersionNumber, dv) >= 0
			} else {
				continue
			}
			k := n.Kind + strings.ToLower(dn)
			if f := found[k]; f == nil {
				n.By = []string{r.FullName}
				found[k] = &n
			} else {
				f.By = append(f.By, r.FullName)
				if CompareVersions(n.Version, f.Version) > 0 {
					f.Version, f.CanFix = n.Version, n.CanFix
				}
			}
		}
	}
	out := []Need{}
	for _, n := range found {
		sort.Strings(n.By)
		out = append(out, *n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].key() < out[j].key() })
	return out
}

// isUnmanaged reports whether something in the mods folder that Loomfly didn't install has this package's name.
func (m *Manager) isUnmanaged(full string) bool {
	_, name, _ := strings.Cut(full, "-")
	for _, u := range m.unmanaged() {
		if strings.EqualFold(u, full) || plainName(u) == plainName(name) || plainName(u) == plainName(full) {
			return true
		}
	}
	return false
}

func (m *Manager) Preflight() Preflight {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p := Preflight{Needs: []Need{}, Loader: m.state.Loader == nil}
	ignored := map[string]bool{}
	for _, k := range m.settings.IgnoredNeeds[m.activeGameID()] {
		ignored[k] = true
	}
	for _, n := range m.needs() {
		if !ignored[n.key()] {
			p.Needs = append(p.Needs, n)
		}
	}
	p.Broken = []BrokenMod{}
	list, keys := m.broken()
	for i, b := range list {
		if !ignored[keys[i]] {
			p.Broken = append(p.Broken, b)
		}
	}
	p.Game = m.gameChange()
	return p
}

// FixNeeds installs, enables or updates what the enabled mods are missing.
func (m *Manager) FixNeeds() error {
	return m.run(m.L("taskFix"), func() error {
		for round := 0; round < 4; round++ { // what gets installed may need something more
			did := false
			for _, n := range m.needs() {
				if !n.CanFix {
					continue
				}
				m.taskStep(displayName(n.Name), -1)
				var err error
				if n.Kind == needDisabled {
					err = m.setEnabled(m.findInstalled(n.Name).FullName, true)
				} else {
					err = m.install(m.cat.Find(n.Name).FullName, "", n.Kind == needMissing)
				}
				if err != nil {
					return err
				}
				did = true
			}
			if !did {
				break
			}
		}
		return nil
	})
}

// IgnoreNeeds stops mentioning what is being asked for now; anything new is still said.
func (m *Manager) IgnoreNeeds() {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := []string{}
	for _, n := range m.needs() {
		keys = append(keys, n.key())
	}
	_, broken := m.broken()
	keys = append(keys, broken...)
	if m.settings.IgnoredNeeds == nil {
		m.settings.IgnoredNeeds = map[string][]string{}
	}
	m.settings.IgnoredNeeds[m.activeGameID()] = keys
	m.saveSettings()
}

// ---------------------------------------------------------------- game updates

type gameSeen struct {
	Build string    `json:"build"` // last one played with mods
	Path  string    `json:"path"`
	Now   string    `json:"now,omitempty"`  // the one installed, when it is another
	When  time.Time `json:"when,omitempty"` // when it appeared
}

func (m *Manager) gameSeenFile() string { return filepath.Join(m.dataDir, "game-builds.json") }

var (
	acfBuildRe   = regexp.MustCompile(`"buildid"\s+"(\d+)"`)
	acfUpdatedRe = regexp.MustCompile(`"LastUpdated"\s+"(\d+)"`)
)

// installedBuild identifies the game's version: Steam's build number, or the contents of a small file that
// every build of a Unity game has and no mod touches.
func installedBuild(gameID, dir string) (string, time.Time) {
	if common := filepath.Dir(dir); strings.EqualFold(filepath.Base(common), "common") {
		acf := filepath.Join(filepath.Dir(common), "appmanifest_"+GetGameConfig(gameID).SteamAppID+".acf")
		if b, err := os.ReadFile(acf); err == nil {
			if mm := acfBuildRe.FindSubmatch(b); mm != nil && string(mm[1]) != "0" {
				when := time.Time{}
				if u := acfUpdatedRe.FindSubmatch(b); u != nil {
					if n, _ := strconv.ParseInt(string(u[1]), 10, 64); n > 0 {
						when = time.Unix(n, 0)
					}
				}
				return "steam:" + string(mm[1]), when
			}
		}
	}
	ggm := filepath.Join(filepath.Dir(hkManagedDir(dir)), "globalgamemanagers")
	f, err := os.Open(ggm)
	if err != nil {
		return "", time.Time{}
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, 16<<20)); err != nil {
		return "", time.Time{}
	}
	info, _ := f.Stat()
	return "file:" + hex.EncodeToString(h.Sum(nil))[:16], info.ModTime()
}

func (m *Manager) gameChange() *GameChange {
	id, dir := m.activeGameID(), m.settings.GamePath
	if !IsGameDirFor(id, dir) {
		return nil
	}
	build, when := installedBuild(id, dir)
	if build == "" {
		return nil
	}
	all := map[string]*gameSeen{}
	readJSON(m.gameSeenFile(), &all)
	s := all[id]
	if s == nil || s.Build == "" || s.Path != dir || strings.SplitN(s.Build, ":", 2)[0] != strings.SplitN(build, ":", 2)[0] {
		all[id] = &gameSeen{Build: build, Path: dir} // the first look: nothing to compare with
		_ = writeJSON(m.gameSeenFile(), all)
		return nil
	}
	if s.Build == build {
		return nil
	}
	if s.Now != build {
		s.Now, s.When = build, when
		if when.IsZero() || when.After(time.Now()) {
			s.When = time.Now()
		}
		_ = writeJSON(m.gameSeenFile(), all)
	}
	c := &GameChange{When: s.When, Old: []string{}}
	for k, r := range m.state.Mods {
		if !r.Enabled || r.Dependency {
			continue
		}
		c.Of++
		p := m.cat.Get(k)
		if p == nil {
			continue
		}
		if up, err := time.Parse(time.RFC3339, p.DateUpdated); err == nil && up.Before(s.When) {
			c.Old = append(c.Old, k)
		}
	}
	sort.Strings(c.Old)
	if c.Of == 0 {
		return nil
	}
	return c
}

// GameChangeSeen accepts the installed build: said once, not at every launch.
func (m *Manager) GameChangeSeen() {
	m.mu.RLock()
	id, dir := m.activeGameID(), m.settings.GamePath
	m.mu.RUnlock()
	if build, _ := installedBuild(id, dir); build != "" {
		all := map[string]*gameSeen{}
		readJSON(m.gameSeenFile(), &all)
		all[id] = &gameSeen{Build: build, Path: dir}
		_ = writeJSON(m.gameSeenFile(), all)
	}
}
