package main

import (
	"os"
	"path/filepath"
	"sort"
)

// Finding the mod that breaks the game by halves: enable half of the suspects, let the user try, and keep
// the half that fails. Twenty mods take about five tries.

type Bisect struct {
	Game     string   `json:"game"`
	Original []string `json:"original"` // everything that was enabled, to put back at the end
	Profile  string   `json:"profile"`
	Suspects []string `json:"suspects"`
	Testing  []string `json:"testing"` // the half that is on now
	Step     int      `json:"step"`
	Culprit  string   `json:"culprit"` // set when only one is left
}

func (m *Manager) bisectFile(game string) string {
	return filepath.Join(m.dataDir, "bisect-"+game+".json")
}

func (m *Manager) Bisect() *Bisect {
	var b Bisect
	if !readJSON(m.bisectFile(m.activeGameID()), &b) || b.Game != m.activeGameID() {
		return nil
	}
	return &b
}

// roots are the enabled mods no other enabled mod needs: libraries are tried along with who uses them.
func (m *Manager) roots() []string {
	out := []string{}
	for k, r := range m.state.Mods {
		if r.Enabled && len(m.dependents(k, true)) == 0 {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func (m *Manager) StartBisect() error {
	return m.run(m.L("taskBisect"), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		b := &Bisect{Game: m.activeGameID(), Profile: m.settings.ActiveProfile, Suspects: m.roots()}
		if len(b.Suspects) < 2 {
			return m.Lerr(nil, "bisectFew")
		}
		for k, r := range m.state.Mods {
			if r.Enabled {
				b.Original = append(b.Original, k)
			}
		}
		sort.Strings(b.Original)
		m.setActiveProfileField(m.activeGameID(), "") // the profile must not learn these temporary sets
		m.saveSettings()
		return m.bisectStep(b)
	})
}

func (m *Manager) bisectStep(b *Bisect) error {
	b.Step++
	b.Testing = append([]string{}, b.Suspects[:(len(b.Suspects)+1)/2]...)
	if err := writeJSON(m.bisectFile(b.Game), b); err != nil {
		return err
	}
	return m.onlyEnable(b.Testing)
}

// onlyEnable turns on these mods with what they need, and everything else off (local mods too).
func (m *Manager) onlyEnable(names []string) error {
	keep := map[string]bool{}
	var mark func(string)
	mark = func(n string) {
		r := m.findInstalled(n)
		if r == nil || keep[r.FullName] {
			return
		}
		keep[r.FullName] = true
		for _, d := range r.Dependencies {
			dn, _ := ParseDep(d)
			mark(dn)
		}
	}
	for _, n := range names {
		mark(n)
	}
	for k, r := range m.state.Mods {
		if r.Enabled != keep[k] {
			if err := m.moveFiles(r, keep[k]); err != nil {
				return err
			}
			r.Enabled = keep[k]
		}
	}
	return nil
}

// AnswerBisect takes whether the problem was still there with the half that is on.
func (m *Manager) AnswerBisect(fails bool) error {
	return m.run(m.L("taskBisect"), func() error {
		b := m.Bisect()
		if b == nil || b.Culprit != "" {
			return nil
		}
		next := []string{}
		on := map[string]bool{}
		for _, n := range b.Testing {
			on[n] = true
		}
		for _, n := range b.Suspects {
			if on[n] == fails && m.findInstalled(n) != nil {
				next = append(next, n)
			}
		}
		if len(next) == 0 {
			_ = m.finishBisect(b)
			return m.Lerr(nil, "bisectLost")
		}
		b.Suspects = next
		if len(next) > 1 {
			return m.bisectStep(b)
		}
		b.Culprit, b.Testing = next[0], []string{}
		if err := writeJSON(m.bisectFile(b.Game), b); err != nil {
			return err
		}
		return m.restoreSet(b)
	})
}

// StopBisect puts everything back as it was, with or without a culprit; off names a mod to leave disabled.
func (m *Manager) StopBisect(off string) error {
	return m.run(m.L("taskBisect"), func() error {
		b := m.Bisect()
		if b == nil {
			return nil
		}
		if err := m.finishBisect(b); err != nil {
			return err
		}
		if off != "" {
			return m.setEnabled(off, false)
		}
		return nil
	})
}

func (m *Manager) restoreSet(b *Bisect) error {
	on := map[string]bool{}
	for _, n := range b.Original {
		on[n] = true
	}
	for k, r := range m.state.Mods {
		if on[k] && !r.Enabled || !on[k] && r.Enabled && contains(b.Suspects, k) {
			if err := m.moveFiles(r, on[k]); err != nil {
				return err
			}
			r.Enabled = on[k]
		}
	}
	return nil
}

func (m *Manager) finishBisect(b *Bisect) error {
	if err := m.restoreSet(b); err != nil {
		return err
	}
	if b.Profile != "" && m.profileIndex(b.Profile) >= 0 {
		m.setActiveProfileField(m.activeGameID(), b.Profile)
		m.saveSettings()
	}
	return os.Remove(m.bisectFile(b.Game))
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
