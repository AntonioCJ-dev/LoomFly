package main

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// What has changed in the mods, and going back to how they were before any of those changes.

const maxHistory = 80

type Change struct {
	Name string `json:"name"`
	What string `json:"what"` // installed, removed, updated, enabled, disabled
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

type modThen struct {
	Version    string   `json:"v"`
	Enabled    bool     `json:"on"`
	Dependency bool     `json:"dep,omitempty"`
	Pinned     bool     `json:"pin,omitempty"`
	Local      bool     `json:"local,omitempty"`
	Needs      []string `json:"needs,omitempty"`
}

type modSet struct {
	Profile string             `json:"profile,omitempty"`
	Mods    map[string]modThen `json:"mods"`
}

type HistoryEntry struct {
	ID      string    `json:"id"`
	When    time.Time `json:"when"`
	Changes []Change  `json:"changes"`
	Back    bool      `json:"back,omitempty"`    // it was going back to an earlier moment
	Profile string    `json:"profile,omitempty"` // the profile it left in use
	Before  *modSet   `json:"before,omitempty"`
}

type historyFile struct {
	Entries []HistoryEntry `json:"entries"`       // the newest first
	Set     *modSet        `json:"set,omitempty"` // as it was before a search for a faulty mod
}

func (m *Manager) historyPath() string {
	return filepath.Join(m.dataDir, "history", m.activeGameID()+".json")
}

func (m *Manager) readHistory() historyFile {
	h := historyFile{}
	readJSON(m.historyPath(), &h)
	return h
}

// History lists the changes, the newest first.
func (m *Manager) History() []HistoryEntry { return m.readHistory().Entries }

func sortedKeys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (m *Manager) modSetNow() *modSet {
	s := &modSet{Profile: m.settings.ActiveProfile, Mods: map[string]modThen{}}
	for k, r := range m.state.Mods {
		s.Mods[k] = modThen{Version: r.Version, Enabled: r.Enabled, Dependency: r.Dependency, Pinned: r.Pinned, Local: r.Local, Needs: r.Dependencies}
	}
	return s
}

func changesBetween(a, b *modSet) []Change {
	out := []Change{}
	for _, k := range sortedKeys(b.Mods) {
		was, had := a.Mods[k]
		now := b.Mods[k]
		switch {
		case !had:
			out = append(out, Change{Name: k, What: "installed", To: now.Version})
		case was.Version != now.Version:
			out = append(out, Change{Name: k, What: "updated", From: was.Version, To: now.Version})
		case was.Enabled != now.Enabled:
			out = append(out, Change{Name: k, What: map[bool]string{true: "enabled", false: "disabled"}[now.Enabled]})
		}
	}
	for _, k := range sortedKeys(a.Mods) {
		if _, ok := b.Mods[k]; !ok {
			out = append(out, Change{Name: k, What: "removed", From: a.Mods[k].Version})
		}
	}
	return out
}

// noteChanges is called around every operation. A search for a faulty mod turns mods on and off many times: only
// what is left at the end counts.
func (m *Manager) noteChanges(game string, before *modSet, searching, back bool) {
	if game != m.activeGameID() {
		return
	}
	h := m.readHistory()
	if m.Bisect() != nil {
		if !searching {
			h.Set = before
			_ = m.writeHistory(h)
		}
		return
	}
	if searching && h.Set != nil {
		before = h.Set
	}
	now := m.modSetNow()
	c := changesBetween(before, now)
	if len(c) == 0 {
		if h.Set != nil {
			h.Set = nil
			_ = m.writeHistory(h)
		}
		return
	}
	at := time.Now()
	e := HistoryEntry{ID: strconv.FormatInt(at.UnixNano(), 36), When: at, Changes: c, Back: back, Profile: now.Profile, Before: before}
	h.Set = nil
	h.Entries = append([]HistoryEntry{e}, h.Entries...)
	if len(h.Entries) > maxHistory {
		h.Entries = h.Entries[:maxHistory]
	}
	_ = m.writeHistory(h)
}

func (m *Manager) writeHistory(h historyFile) error {
	if err := os.MkdirAll(filepath.Dir(m.historyPath()), 0o755); err != nil {
		return err
	}
	return writeJSON(m.historyPath(), h)
}

// BackPlan is what going back would do.
type BackPlan struct {
	Changes []Change `json:"changes"`
	Missing []string `json:"missing"` // can't be had any more: they stay as they are
	Profile string   `json:"profile,omitempty"`
}

func (m *Manager) historyEntry(id string) *HistoryEntry {
	for _, e := range m.History() {
		if e.ID == id && e.Before != nil {
			return &e
		}
	}
	return nil
}

// backTo is how the mods were then. Those that were already in the game's folder before Loomfly had them stay.
func (m *Manager) backTo(e *HistoryEntry) *modSet {
	now := m.modSetNow()
	s := &modSet{Profile: e.Before.Profile, Mods: map[string]modThen{}}
	for k, v := range e.Before.Mods {
		s.Mods[k] = v
	}
	for k, r := range m.state.Mods {
		if _, ok := s.Mods[k]; !ok && r.ByHand {
			v := now.Mods[k]
			v.Enabled = true
			s.Mods[k] = v
		}
	}
	return s
}

func (m *Manager) PlanBack(id string) BackPlan {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p := BackPlan{Changes: []Change{}, Missing: []string{}}
	e := m.historyEntry(id)
	if e == nil {
		return p
	}
	if m.profileIndex(e.Before.Profile) >= 0 && !strings.EqualFold(e.Before.Profile, m.settings.ActiveProfile) {
		p.Profile = e.Before.Profile
	}
	now := m.modSetNow()
	then := m.backTo(e)
	for _, c := range changesBetween(now, then) {
		if (c.What == "installed" || c.What == "updated") && !m.canHave(c.Name, then.Mods[c.Name]) {
			p.Missing = append(p.Missing, c.Name)
			continue
		}
		if c.What == "removed" && now.Mods[c.Name].Local { // it can't be downloaded again
			if !now.Mods[c.Name].Enabled {
				continue
			}
			c = Change{Name: c.Name, What: "disabled"}
		}
		p.Changes = append(p.Changes, c)
	}
	return p
}

// canHave: this version is put aside, in the catalog or already downloaded.
func (m *Manager) canHave(name string, t modThen) bool {
	if t.Local {
		return false
	}
	if p := m.readPrevious(name); p != nil && p.Version == t.Version && m.state.Mods[name] != nil {
		return true
	}
	p := m.cat.Get(name)
	return p != nil && (p.Version(t.Version) != nil || m.cachedVersion(p, t) != nil)
}

// cachedVersion is a version that the catalog doesn't list any more, but that was downloaded.
func (m *Manager) cachedVersion(p *TSPackage, t modThen) *TSVersion {
	if p.Latest() == nil {
		return nil
	}
	v := *p.Latest()
	v.VersionNumber, v.Dependencies, v.OSLinks, v.SHA256 = t.Version, t.Needs, nil, ""
	if !m.isHK() {
		v.DownloadURL = "x.zip"
		if fileExists(m.cachePath(p.FullName, t.Version)) {
			return &v
		}
		return nil
	}
	for _, ext := range []string{".zip", ".dll"} {
		if fileExists(filepath.Join(m.dataDir, "cache", p.FullName+"-"+t.Version+"-"+gameBuild(GameHollowKnight, m.settings.GamePath)+ext)) {
			v.DownloadURL = "x" + ext
			return &v
		}
	}
	return nil
}

// GoBack leaves the mods, and the profile in use, as they were before a change.
func (m *Manager) GoBack(id string) error {
	return m.runAs(m.L("taskBack"), true, func() error {
		e := m.historyEntry(id)
		if e == nil {
			return m.Lerr(nil, "historyGone")
		}
		if err := m.requireGame(); err != nil {
			return err
		}
		_ = os.Remove(m.bisectFile(m.activeGameID()))
		m.setActiveProfileField(m.activeGameID(), "") // no profile learns the steps in between
		then := m.backTo(e)
		if len(then.Mods) > 0 {
			if err := m.installLoader(false); err != nil {
				return err
			}
		}
		for _, k := range sortedKeys(m.state.Mods) {
			if _, ok := then.Mods[k]; ok {
				continue
			}
			if r := m.state.Mods[k]; r.Local {
				if err := m.onlyThis(r, false); err != nil {
					return err
				}
			} else if err := m.uninstall(k, false); err != nil {
				return err
			}
		}
		names := sortedKeys(then.Mods)
		for i, k := range names {
			m.taskStep("("+strconv.Itoa(i+1)+"/"+strconv.Itoa(len(names))+") "+displayName(k), float64(i)/float64(len(names)+1))
			if err := m.bringBack(k, then.Mods[k]); err != nil {
				return err
			}
		}
		if i := m.profileIndex(then.Profile); i >= 0 {
			m.setActiveProfileField(m.activeGameID(), m.profiles[i].Name)
		}
		m.saveSettings()
		return nil
	})
}

// onlyThis turns a mod on or off without what it needs or what needs it.
func (m *Manager) onlyThis(r *ModRecord, on bool) error {
	if r.Enabled == on {
		return nil
	}
	if err := m.moveFiles(r, on); err != nil {
		return err
	}
	r.Enabled = on
	return nil
}

func (m *Manager) bringBack(name string, t modThen) error {
	r := m.state.Mods[name]
	if r == nil || r.Version != t.Version && !t.Local {
		older := r != nil && CompareVersions(t.Version, r.Version) < 0
		p := m.cat.Get(name)
		if prev := m.readPrevious(name); r != nil && prev != nil && prev.Version == t.Version {
			if err := m.swapPrevious(r, prev); err != nil {
				return err
			}
		} else if v := m.versionFor(p, t); v != nil {
			if err := m.installVersion(p, v, t.Dependency); err != nil {
				return err
			}
		} else {
			m.taskWarn("backMissing", displayName(name), t.Version)
			if r == nil {
				return nil
			}
		}
		r = m.state.Mods[name]
		r.Pinned = t.Pinned || older && r.Version == t.Version // or the next "Update all" would undo it
	}
	r.Dependency = t.Dependency
	return m.onlyThis(r, t.Enabled)
}

func (m *Manager) versionFor(p *TSPackage, t modThen) *TSVersion {
	if p == nil || t.Local {
		return nil
	}
	if v := p.Version(t.Version); v != nil {
		return v
	}
	return m.cachedVersion(p, t)
}
