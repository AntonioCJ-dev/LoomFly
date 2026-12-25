package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Having the same mods as a friend: what their code has that yours doesn't, before changing anything.

type Comparison struct {
	Name    string   `json:"name"`    // of the friend's profile
	Profile string   `json:"profile"` // yours, the one that would change
	Same    []string `json:"same"`
	Changes []Change `json:"changes"` // what matching would do: installed, updated (to theirs), enabled, disabled
	Cannot  []Cannot `json:"cannot"`
	ByHand  []string `json:"byHand"` // yours, not from the catalog: a code doesn't have them
}

// Cannot is a mod of theirs that can't be had, or not in their version.
type Cannot struct {
	Name string `json:"name"`
	Have string `json:"have,omitempty"`
	Want string `json:"want"`
}

func (v r2xVersion) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }

// theirVersion finds a version by the three numbers that a code has; Hollow Knight's mods have four.
func theirVersion(p *TSPackage, v r2xVersion) *TSVersion {
	if x := p.Version(v.String()); x != nil {
		return x
	}
	for i := range p.Versions {
		if parseVer(p.Versions[i].VersionNumber) == v {
			return &p.Versions[i]
		}
	}
	return nil
}

// friend downloads and reads a code. Codes never change, so the last one is kept.
func (m *Manager) friend(code string) (*r2xProfile, error) {
	m.codeMu.Lock()
	defer m.codeMu.Unlock()
	key := strings.ToLower(codeRe.FindString(code))
	if key == "" || key != m.lastCode {
		b, err := m.fetchProfileCode(code)
		if err != nil {
			return nil, err
		}
		m.lastCode, m.lastCodeData = key, b
	}
	_, prof, err := m.readProfileZip(m.lastCodeData)
	return prof, err
}

func (m *Manager) CompareCode(code string) (*Comparison, error) {
	prof, err := m.friend(code)
	if err != nil {
		return nil, err
	}
	if len(m.cat.All()) == 0 {
		if err := m.cat.Refresh(); err != nil {
			return nil, err
		}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, _, _ := m.compare(prof)
	return c, nil
}

func (m *Manager) compare(prof *r2xProfile) (c *Comparison, wanted []string, versions map[string]string) {
	c = &Comparison{Name: prof.ProfileName, Profile: m.settings.ActiveProfile, Same: []string{}, Changes: []Change{}, Cannot: []Cannot{}, ByHand: []string{}}
	versions = map[string]string{}
	keep := map[string]bool{}
	var mark func(string)
	mark = func(n string) { // with what each one needs, whether the code lists it or not
		var deps []string
		if r := m.findInstalled(n); r != nil {
			n, deps = r.FullName, r.Dependencies
		} else if p := m.cat.Find(n); p != nil && p.Latest() != nil {
			n, deps = p.FullName, p.Latest().Dependencies
		}
		if keep[n] {
			return
		}
		keep[n] = true
		for _, d := range deps {
			dn, _ := ParseDep(d)
			mark(dn)
		}
	}
	for _, md := range prof.Mods {
		if !md.Enabled || IsLoaderPackage(md.Name) || hiddenPackages[md.Name] {
			continue
		}
		p, r := m.cat.Find(md.Name), m.findInstalled(md.Name)
		if p == nil && r == nil {
			c.Cannot = append(c.Cannot, Cannot{Name: md.Name, Want: md.Version.String()})
			continue
		}
		var v *TSVersion
		if p != nil {
			v = theirVersion(p, md.Version)
		}
		if r == nil {
			if v == nil {
				if v = p.Latest(); v == nil {
					continue
				}
				c.Cannot = append(c.Cannot, Cannot{Name: p.FullName, Have: v.VersionNumber, Want: md.Version.String()})
			}
			c.Changes = append(c.Changes, Change{Name: p.FullName, What: "installed", To: v.VersionNumber})
			wanted, versions[p.FullName] = append(wanted, p.FullName), v.VersionNumber
			mark(p.FullName)
			continue
		}
		n := r.FullName
		wanted = append(wanted, n)
		mark(n)
		switch {
		case parseVer(r.Version) == md.Version || r.Local:
			if r.Enabled {
				c.Same = append(c.Same, n)
			} else {
				c.Changes = append(c.Changes, Change{Name: n, What: "enabled"})
			}
		case v == nil:
			c.Cannot = append(c.Cannot, Cannot{Name: n, Have: r.Version, Want: md.Version.String()})
			if !r.Enabled {
				c.Changes = append(c.Changes, Change{Name: n, What: "enabled"})
			}
		default:
			c.Changes = append(c.Changes, Change{Name: n, What: "updated", From: r.Version, To: v.VersionNumber})
			versions[n] = v.VersionNumber
		}
	}
	for _, k := range sortedKeys(m.state.Mods) {
		if r := m.state.Mods[k]; r.Enabled && !keep[k] {
			if r.Local {
				c.ByHand = append(c.ByHand, k)
			} else {
				c.Changes = append(c.Changes, Change{Name: k, What: "disabled"})
			}
		}
	}
	order := map[string]int{"installed": 0, "updated": 1, "enabled": 2, "disabled": 3}
	sort.SliceStable(c.Changes, func(i, j int) bool { return order[c.Changes[i].What] < order[c.Changes[j].What] })
	return c, wanted, versions
}

// MatchCode leaves the mods as the friend has them. The settings of the mods aren't touched, and the active
// profile stays active with its new mods.
func (m *Manager) MatchCode(code string) error {
	prof, err := m.friend(code)
	if err != nil {
		return err
	}
	return m.run(m.L("taskMatch", prof.ProfileName), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		if err := m.installLoader(false); err != nil {
			return err
		}
		_ = os.Remove(m.bisectFile(m.activeGameID()))
		_, wanted, versions := m.compare(prof)
		mine := m.settings.ActiveProfile
		err := m.applyModSet(wanted, versions, nil)
		m.setActiveProfileField(m.activeGameID(), mine) // also if it stopped halfway: that is what there is now
		m.saveSettings()
		if err != nil {
			return err
		}
		for n, v := range versions { // or the newest one would be offered at once
			if r, p := m.findInstalled(n), m.cat.Find(n); r != nil && r.Version == v && p != nil && p.Latest() != nil {
				r.Pinned = CompareVersions(p.Latest().VersionNumber, v) > 0
			}
		}
		return nil
	})
}

// readProfileZip opens a shared profile and reads its list of mods.
func (m *Manager) readProfileZip(data []byte) (*zip.Reader, *r2xProfile, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, m.Lerr(nil, "profileFileInvalid")
	}
	prof, err := m.profileIn(zr)
	return zr, prof, err
}
