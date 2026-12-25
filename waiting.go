package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Mods made for another version of the game: what is known of their newer versions, and looking inside a version
// before installing it.

// Not looked at on Loomfly's own initiative: too much to download for a hint.
const lookMax = 150 << 20

// WaitingMod is an installed mod that may fail with this version of the game.
type WaitingMod struct {
	FullName string   `json:"fullName"`
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Missing  []string `json:"missing"`
	Enabled  bool     `json:"enabled"`
	Pinned   bool     `json:"pinned"`
	New      string   `json:"new,omitempty"`
	// none: there is no newer version. later: there is, but it hasn't been looked at. works, fails: it has.
	// unknown: it has, but it couldn't be read.
	State string `json:"state"`
}

// BrokenError stops an installation until the user says what to do.
type BrokenError struct {
	Mods []BrokenMod
	text string
}

func (e *BrokenError) Error() string { return e.text }

func versionKey(pkg *TSPackage, ver *TSVersion) string {
	return pkg.FullName + "@" + ver.VersionNumber
}

func (m *Manager) versionChecksFile() string {
	return filepath.Join(m.dataDir, "modcheck", m.activeGameID()+"-versions.json")
}

// versionChecks are the ones made for the installed game.
func (m *Manager) versionChecks(game string) map[string]checkedMod {
	c := checkCache{}
	readJSON(m.versionChecksFile(), &c)
	if c.Game != game || c.Mods == nil {
		return map[string]checkedMod{}
	}
	return c.Mods
}

// archiveOf tells where a version is downloaded from, where it is kept, and its SHA-256 if known.
func (m *Manager) archiveOf(pkg *TSPackage, ver *TSVersion) (url, file, sha string) {
	if !m.isHK() {
		return ver.DownloadURL, m.cachePath(pkg.FullName, ver.VersionNumber), ""
	}
	build := gameBuild(GameHollowKnight, m.settings.GamePath)
	url, sha = linkFor(ver.OSLinks, build, ver.DownloadURL, ver.SHA256)
	ext := ".zip"
	if strings.HasSuffix(strings.ToLower(url), ".dll") {
		ext = ".dll"
	}
	return url, filepath.Join(m.dataDir, "cache", pkg.FullName+"-"+ver.VersionNumber+"-"+build+ext), sha
}

// fetchVersion downloads a version, unless it is already there.
func (m *Manager) fetchVersion(pkg *TSPackage, ver *TSVersion) (string, error) {
	url, file, sha := m.archiveOf(pkg, ver)
	if err := m.download(url, file, pkg.Name+" "+ver.VersionNumber); err != nil {
		return "", err
	}
	if sha != "" && !verifyFileSHA256(file, sha) {
		_ = os.Remove(file)
		return "", m.Lerr(nil, "corruptPkg", pkg.Name)
	}
	return file, nil
}

// archiveDLLs reads the assemblies in a mod's archive, or the assembly itself.
func archiveDLLs(file string) (out [][]byte) {
	if strings.HasSuffix(file, ".dll") {
		if b, err := os.ReadFile(file); err == nil {
			out = append(out, b)
		}
		return out
	}
	zr, err := zip.OpenReader(file)
	if err != nil {
		return nil
	}
	defer zr.Close()
	for _, f := range zr.File {
		if !strings.HasSuffix(strings.ToLower(f.Name), ".dll") || f.UncompressedSize64 > 64<<20 {
			continue
		}
		if rc, err := f.Open(); err == nil {
			if b, err := io.ReadAll(io.LimitReader(rc, 64<<20)); err == nil {
				out = append(out, b)
			}
			rc.Close()
		}
	}
	return out
}

// lookInside examines downloaded versions. Nothing is returned for those that can't be compared with the game.
func (m *Manager) lookInside(files map[string]string) map[string]checkedMod {
	out := map[string]checkedMod{}
	managed, main, game := m.gameCode()
	if managed == "" || len(files) == 0 {
		return out
	}
	m.checkMu.Lock()
	defer m.checkMu.Unlock()
	all := m.versionChecks(game)
	var types *gameTypes
	changed := false
	for k, f := range files {
		done, ok := all[k]
		if !ok {
			if types == nil {
				if types = m.knownTypes(managed, main); types == nil {
					return out
				}
			}
			missing, read := types.check(archiveDLLs(f))
			done, changed = checkedMod{Read: read, Missing: missing}, true
			all[k] = done
		}
		out[k] = done
	}
	if changed {
		_ = os.MkdirAll(filepath.Dir(m.versionChecksFile()), 0o755)
		_ = writeJSON(m.versionChecksFile(), checkCache{Game: game, Mods: all})
	}
	return out
}

// Waiting lists the installed mods that may fail. With ask, their newer versions are downloaded and looked at.
func (m *Manager) Waiting(ask bool) []WaitingMod {
	list, todo, game := m.waiting()
	if !ask || len(todo) == 0 {
		return list
	}
	files := map[string]string{}
	for k, v := range todo {
		if v.size > lookMax {
			continue
		}
		if err := m.fetchTo(v.url, v.file, lookMax, nil); err != nil {
			continue
		}
		if v.sha != "" && !verifyFileSHA256(v.file, v.sha) {
			_ = os.Remove(v.file)
			continue
		}
		files[k] = v.file
	}
	m.mu.RLock()
	if m.activeGameID() == game {
		m.lookInside(files)
	}
	m.mu.RUnlock()
	list, _, _ = m.waiting()
	return list
}

type toLook struct {
	url, file, sha string
	size           int64
}

func (m *Manager) waiting() (list []WaitingMod, todo map[string]toLook, gameID string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list, todo = []WaitingMod{}, map[string]toLook{}
	broken := m.brokenMods()
	if len(broken) == 0 {
		return list, todo, m.activeGameID()
	}
	_, _, game := m.gameCode()
	m.checkMu.Lock()
	checks := m.versionChecks(game)
	m.checkMu.Unlock()
	for k, missing := range broken {
		r := m.state.Mods[k]
		w := WaitingMod{FullName: k, Name: r.Name, Version: r.Version, Missing: missing, Enabled: r.Enabled, Pinned: r.Pinned, State: "none"}
		if p := m.cat.Get(k); p != nil && !r.Local && p.Latest() != nil && CompareVersions(p.Latest().VersionNumber, r.Version) > 0 {
			v := p.Latest()
			w.New = v.VersionNumber
			if c, ok := checks[versionKey(p, v)]; !ok {
				w.State = "later"
				url, file, sha := m.archiveOf(p, v)
				todo[versionKey(p, v)] = toLook{url, file, sha, v.FileSize}
			} else if len(c.Missing) > 0 {
				w.State = "fails"
			} else if c.Read {
				w.State = "works"
			} else {
				w.State = "unknown"
			}
		}
		list = append(list, w)
	}
	order := map[string]int{"works": 0, "later": 1, "unknown": 1, "fails": 2, "none": 3} // what can be done, first
	sort.Slice(list, func(i, j int) bool {
		if a, b := order[list[i].State], order[list[j].State]; a != b {
			return a < b
		}
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list, todo, m.activeGameID()
}

// lookBefore downloads what is about to be installed and stops if any of it is for another version of the game.
// A mod that already may fail isn't made worse by its update.
func (m *Manager) lookBefore(plan []installStep) error {
	files, by := map[string]string{}, map[string]installStep{}
	for _, st := range plan {
		if st.ver == nil {
			continue
		}
		f, err := m.fetchVersion(st.pkg, st.ver)
		if err != nil {
			return err
		}
		k := versionKey(st.pkg, st.ver)
		files[k], by[k] = f, st
	}
	e, names := &BrokenError{}, []string{}
	now := m.brokenMods()
	res := m.lookInside(files)
	for _, k := range sortedKeys(res) {
		if n := by[k].pkg.FullName; len(res[k].Missing) > 0 && now[n] == nil {
			e.Mods = append(e.Mods, BrokenMod{Name: n, Missing: res[k].Missing})
			names = append(names, by[k].pkg.Name+" "+by[k].ver.VersionNumber)
		}
	}
	if len(e.Mods) == 0 {
		return nil
	}
	e.text = m.L("brokenInstall", strings.Join(names, ", "))
	return e
}
