package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Going back: when a mod is updated its previous files are moved aside (same disk, so it is instant)
// and can be put back later, even offline.

type previousVersion struct {
	Record *ModRecord `json:"record"`
	At     time.Time  `json:"at"`
}

func (m *Manager) previousRoot() string {
	if m.isHK() {
		return filepath.Join(hkManagedDir(m.settings.GamePath), "loomfly_previous")
	}
	return filepath.Join(m.settings.GamePath, "BepInEx", "loomfly_previous")
}

func (m *Manager) previousDir(fullName string) string {
	return filepath.Join(m.previousRoot(), fullName)
}

func (m *Manager) readPrevious(fullName string) *ModRecord {
	var p previousVersion
	if !readJSON(filepath.Join(m.previousDir(fullName), "record.json"), &p) || p.Record == nil {
		return nil
	}
	return p.Record
}

// stashFiles moves a mod's current files into dir. Settings files stay where they are.
func (m *Manager) stashFiles(r *ModRecord, dir string) error {
	_ = os.RemoveAll(dir)
	for _, f := range r.Files {
		src := m.modFilePath(r, f)
		if isConfigFile(f) || !fileExists(src) {
			continue
		}
		dst := filepath.Join(dir, "files", filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.Rename(src, dst); err != nil {
			m.unstashFiles(r, dir) // e.g. the game is running: leave everything as it was
			return err
		}
	}
	c := *r
	return writeJSON(filepath.Join(dir, "record.json"), previousVersion{Record: &c, At: time.Now()})
}

// unstashFiles puts the files in dir back where r (with its current enabled state) keeps them.
func (m *Manager) unstashFiles(r *ModRecord, dir string) {
	for _, f := range r.Files {
		src := filepath.Join(dir, "files", filepath.FromSlash(f))
		if !fileExists(src) {
			continue
		}
		dst := m.modFilePath(r, f)
		_ = os.MkdirAll(filepath.Dir(dst), 0o755)
		_ = os.Remove(dst)
		_ = os.Rename(src, dst)
	}
}

// keepPrevious is called right before a mod's files are replaced by another version.
func (m *Manager) keepPrevious(old *ModRecord, newVersion string) error {
	if old == nil || old.Version == newVersion {
		return nil
	}
	if err := m.stashFiles(old, m.previousDir(old.FullName)); err != nil {
		return m.Lerr(err, "moveFailed", old.Name)
	}
	return nil
}

// undoUpdate goes back to the files keepPrevious put aside, after a failed update.
func (m *Manager) undoUpdate(old *ModRecord) {
	if old == nil {
		return
	}
	if p := m.readPrevious(old.FullName); p != nil && p.Version == old.Version {
		if cur := m.state.Mods[old.FullName]; cur != nil && cur != old {
			m.removeFiles(cur, false)
		}
		m.unstashFiles(old, m.previousDir(old.FullName))
		_ = os.RemoveAll(m.previousDir(old.FullName))
		m.state.Mods[old.FullName] = old
	}
}

func (m *Manager) dropPrevious(fullName string) {
	_ = os.RemoveAll(m.previousDir(fullName))
	_ = os.Remove(m.previousRoot()) // only if it is empty now
}

// previousVersions lists what each installed mod can go back to.
func (m *Manager) previousVersions() map[string]string {
	out := map[string]string{}
	entries, _ := os.ReadDir(m.previousRoot())
	for _, e := range entries {
		if r := m.state.Mods[e.Name()]; r != nil {
			if p := m.readPrevious(e.Name()); p != nil && p.Version != r.Version {
				out[e.Name()] = p.Version
			}
		}
	}
	return out
}

// Rollback swaps a mod with its previous version and pins it, so the next "Update all" doesn't undo it.
func (m *Manager) Rollback(fullName string) error {
	return m.run(m.L("taskRollback", displayName(fullName)), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		cur := m.findInstalled(fullName)
		if cur == nil {
			return m.Lerr(nil, "noPrevious")
		}
		prev := m.readPrevious(cur.FullName)
		if prev == nil {
			return m.Lerr(nil, "noPrevious")
		}
		if err := m.swapPrevious(cur, prev); err != nil {
			return err
		}
		m.taskLog("%s", m.L("updatedLog", prev.Name, cur.Version, prev.Version))
		return nil
	})
}

// swapPrevious exchanges a mod with the version put aside.
func (m *Manager) swapPrevious(cur, prev *ModRecord) error {
	dir := m.previousDir(cur.FullName)
	hold := dir + ".new"
	if err := m.stashFiles(cur, hold); err != nil {
		return m.Lerr(err, "moveFailed", cur.Name)
	}
	m.removeFiles(cur, false)
	prev.Enabled, prev.Dependency, prev.Pinned = cur.Enabled, cur.Dependency, true
	if CompareVersions(prev.Version, cur.Version) > 0 {
		prev.Pinned = false // coming back to the newer one
	}
	m.unstashFiles(prev, dir)
	m.state.Mods[cur.FullName] = prev
	_ = os.RemoveAll(dir)
	if err := os.Rename(hold, dir); err != nil {
		_ = os.RemoveAll(hold)
	}
	return nil
}

// SetPinned keeps a mod at its version: "Update all" and dependencies skip it.
func (m *Manager) SetPinned(fullName string, on bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.findInstalled(fullName)
	if r == nil {
		return m.Lerr(nil, "pkgNotFoundShort")
	}
	r.Pinned = on
	m.saveState()
	return nil
}

// SetFavorite adds or removes a mod from the active game's favourites.
func (m *Manager) SetFavorite(fullName string, on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g := m.activeGameID()
	next := []string{}
	for _, f := range m.settings.Favorites[g] {
		if !strings.EqualFold(f, fullName) {
			next = append(next, f)
		}
	}
	if on {
		next = append(next, fullName)
	}
	fav := map[string][]string{} // a new map: the old one may be being sent to the page
	for k, v := range m.settings.Favorites {
		fav[k] = v
	}
	fav[g] = next
	m.settings.Favorites = fav
	m.saveSettings()
}
