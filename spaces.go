package main

import (
	"crypto/rand"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A profile can keep its own save files, its own mod settings, or both. The game only ever sees one set: the one
// in its folder. The others wait in Loomfly's data folder. Settings are swapped when the profile changes; saves
// only while that profile is being played (ownplay.go), so the usual ones are always there otherwise:
//
//	spaces/<game>/common/{saves,config}   what everything without its own set shares
//	spaces/<game>/<profile id>/{saves,config}
//	spaces/<game>/now.json                whose files are in the game's folder right now
//
// Rules that keep the player's progress safe:
//   - nothing moves while the game is running;
//   - the files in the game's folder are stored, read back and compared before anything there is touched;
//   - now.json says when a swap is half done, so an interrupted one is finished from the stored files and the
//     half-written folder is never stored as anybody's saves;
//   - a set that can't be found stops the swap: an empty folder is never taken for an empty set.

const (
	spaceSaves  = "saves"
	spaceConfig = "config"
	spaceCommon = "common"
)

type spaceSlot struct {
	At      string `json:"at"`                // whose files are in the game's folder
	Loading bool   `json:"loading,omitempty"` // they were being written: write them again
}

type spaceState map[string]*spaceSlot

func (m *Manager) spacesDir() string { return filepath.Join(m.dataDir, "spaces", m.activeGameID()) }
func (m *Manager) spaceFile() string { return filepath.Join(m.spacesDir(), "now.json") }
func (m *Manager) spaceStore(id, kind string) string {
	return filepath.Join(m.spacesDir(), id, kind)
}

func (m *Manager) readSpaces() spaceState {
	st := spaceState{}
	readJSON(m.spaceFile(), &st)
	for _, k := range []string{spaceSaves, spaceConfig} {
		if st[k] == nil || st[k].At == "" {
			st[k] = &spaceSlot{At: spaceCommon}
		}
	}
	return st
}

// spaceLive returns the game's folder for a kind and the files in it that belong to the set.
func (m *Manager) spaceLive(kind string) (string, []string) {
	if kind == spaceSaves {
		d := m.savesDir()
		return d, saveFiles(d)
	}
	d := m.configDir()
	return d, m.settingsFiles(d)
}

func (m *Manager) settingsFiles(dir string) []string {
	out := []string{}
	if dir == "" {
		return out
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if m.isHK() && p != dir { // the settings are at the top; below there are the saves and the analytics
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if rel = filepath.ToSlash(rel); d.Type().IsRegular() && m.isModSettings(rel) {
			out = append(out, rel)
		}
		return nil
	})
	return out
}

func listFiles(dir string) []string {
	out := []string{}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

// spaceProfile is the profile whose things are in use: the active one, or the one a search for a faulty mod
// has set aside for a moment.
func (m *Manager) spaceProfile() *Profile {
	name := m.settings.ActiveProfile
	if b := m.Bisect(); b != nil && name == "" {
		name = b.Profile
	}
	if i := m.profileIndex(name); i >= 0 {
		return &m.profiles[i]
	}
	return nil
}

func (m *Manager) spaceWanted(kind string) string {
	if kind == spaceSaves {
		if m.sessionOf != "" {
			return m.sessionOf
		}
		return spaceCommon
	}
	p := m.spaceProfile()
	if p == nil || p.ID == "" {
		return spaceCommon
	}
	if p.OwnConfig {
		return p.ID
	}
	return spaceCommon
}

func (m *Manager) usesSpaces() bool {
	if fileExists(m.spaceFile()) {
		return true
	}
	p := m.spaceProfile()
	return m.sessionOf != "" || p != nil && p.OwnConfig
}

func (m *Manager) spacesPending() bool {
	if !m.usesSpaces() {
		return false
	}
	st := m.readSpaces()
	for _, k := range []string{spaceSaves, spaceConfig} {
		if st[k].Loading || st[k].At != m.spaceWanted(k) {
			return true
		}
	}
	return false
}

// settleSpaces puts the right saves and settings in the game's folder. With the game running it does nothing:
// it is called again when the game closes and before the next launch.
func (m *Manager) settleSpaces() error {
	if !m.spacesPending() || !IsGameDirFor(m.activeGameID(), m.settings.GamePath) || m.isRunning() {
		return nil
	}
	m.savesMu.Lock()
	defer m.savesMu.Unlock()
	st := m.readSpaces()
	for _, k := range []string{spaceSaves, spaceConfig} {
		want := m.spaceWanted(k)
		if !st[k].Loading && st[k].At == want {
			continue
		}
		if err := m.swapSpace(st, k, want); err != nil {
			return m.Lerr(err, map[string]string{spaceSaves: "spaceSavesFailed", spaceConfig: "spaceConfigFailed"}[k])
		}
	}
	return nil
}

// SettleNow is settleSpaces for when no operation is under way.
func (m *Manager) SettleNow() error {
	if !m.op.TryLock() {
		return m.Lerr(nil, "busy")
	}
	defer m.op.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.settleSpaces()
}

// isRunning also covers the moments before and after a profile's game, while its helper moves the saves.
func (m *Manager) isRunning() bool {
	return m.gameOpen() || !m.helper && m.ownSessionNow() != nil
}

func (m *Manager) gameOpen() bool {
	if m.running != nil { // tests
		return m.running()
	}
	return gameRunning(m.activeGameID(), m.settings.GamePath)
}

func (m *Manager) swapSpace(st spaceState, kind, want string) error {
	live, files := m.spaceLive(kind)
	if live == "" {
		return os.ErrNotExist
	}
	if st[kind].Loading { // finish what was interrupted, from the stored files
		if err := m.loadSpace(st, kind, st[kind].At); err != nil {
			return err
		}
		if st[kind].At == want {
			return nil
		}
		_, files = m.spaceLive(kind)
	}
	if want != spaceCommon && !dirExists(m.spaceStore(want, kind)) {
		return &os.PathError{Op: "open", Path: m.spaceStore(want, kind), Err: os.ErrNotExist}
	}
	if kind == spaceSaves {
		if _, err := m.backupSaves(backupAuto); err != nil {
			return err
		}
	}
	if err := storeFiles(live, files, m.spaceStore(st[kind].At, kind)); err != nil {
		return err
	}
	return m.loadSpace(st, kind, want)
}

// storeFiles replaces a stored set with the given files. The previous one stays until the new one is complete.
func storeFiles(src string, files []string, dest string) error {
	tmp, old := dest+".new", dest+".old"
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(f)))
		if err != nil {
			return err
		}
		if err := writeChecked(filepath.Join(tmp, filepath.FromSlash(f)), b, modTime(filepath.Join(src, filepath.FromSlash(f)))); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if dirExists(dest) {
		if err := renameRetry(dest, old); err != nil {
			return err
		}
	}
	if err := renameRetry(tmp, dest); err != nil {
		_ = renameRetry(old, dest)
		return err
	}
	_ = os.RemoveAll(old)
	return nil
}

func modTime(p string) time.Time {
	if info, err := os.Stat(p); err == nil {
		return info.ModTime()
	}
	return time.Now()
}

// writeChecked writes a file through a temporary one and reads it back. The date is kept: for Steam Cloud, a save
// that comes back with another date is a save that changed.
func writeChecked(p string, b []byte, when time.Time) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".loomfly"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if got, err := os.ReadFile(tmp); err != nil || string(got) != string(b) {
		_ = os.Remove(tmp)
		return &os.PathError{Op: "write", Path: p, Err: os.ErrInvalid}
	}
	_ = os.Chtimes(tmp, when, when)
	if err := renameRetry(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (m *Manager) loadSpace(st spaceState, kind, id string) error {
	store := m.spaceStore(id, kind)
	if !dirExists(store) && dirExists(store+".old") { // stopped between the two renames of storeFiles
		_ = os.Rename(store+".old", store)
	}
	if !dirExists(store) {
		return &os.PathError{Op: "open", Path: store, Err: os.ErrNotExist}
	}
	files := listFiles(store)
	data := map[string][]byte{}
	for _, f := range files { // all of it is readable before anything changes
		b, err := os.ReadFile(filepath.Join(store, filepath.FromSlash(f)))
		if err != nil {
			return err
		}
		data[f] = b
	}
	st[kind] = &spaceSlot{At: id, Loading: true}
	if err := writeJSON(m.spaceFile(), st); err != nil {
		return err
	}
	live, there := m.spaceLive(kind)
	for _, f := range files {
		if err := writeChecked(filepath.Join(live, filepath.FromSlash(f)), data[f], modTime(filepath.Join(store, filepath.FromSlash(f)))); err != nil {
			return err
		}
	}
	for _, f := range there {
		if _, ok := data[f]; !ok && !hasFold(data, f) {
			if err := os.Remove(filepath.Join(live, filepath.FromSlash(f))); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	st[kind].Loading = false
	return writeJSON(m.spaceFile(), st)
}

// hasFold covers file systems that don't tell User1.dat from user1.dat.
func hasFold(data map[string][]byte, f string) bool {
	for k := range data {
		if strings.EqualFold(k, f) {
			return true
		}
	}
	return false
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "p" + hex.EncodeToString(b)
}

// copyCommon fills dest with the shared set, wherever it is now.
func (m *Manager) copyCommon(kind, dest string) error {
	src := m.spaceStore(spaceCommon, kind)
	files := listFiles(src)
	if m.readSpaces()[kind].At == spaceCommon {
		src, files = m.spaceLive(kind)
	}
	return storeFiles(src, files, dest)
}

// SetProfileOwn gives a profile its own saves or settings, or takes them away. empty starts with no saves
// instead of a copy of the usual ones. Saves taken away stay in the list of copies.
func (m *Manager) SetProfileOwn(name, kind string, on, empty bool) error {
	if kind != spaceSaves && kind != spaceConfig {
		return m.Lerr(nil, "invalidPath")
	}
	return m.run(m.L("taskSpaces"), func() error {
		i := m.profileIndex(name)
		if i < 0 {
			return m.Lerr(nil, "profileNotFound")
		}
		if err := m.requireGame(); err != nil {
			return err
		}
		if m.isRunning() {
			return m.Lerr(nil, "closeGameFirst")
		}
		if on && kind == spaceSaves && !m.ownSavesPossible() {
			return m.Lerr(nil, "ownNotHere")
		}
		p := &m.profiles[i]
		flag := map[string]*bool{spaceSaves: &p.OwnSaves, spaceConfig: &p.OwnConfig}[kind]
		if *flag == on {
			return nil
		}
		if err := m.settleSpaces(); err != nil {
			return err
		}
		if !on {
			*flag = false
			if err := m.settleSpaces(); err != nil {
				*flag = true
				return err
			}
			if err := m.dropSpace(p, kind); err != nil {
				return err
			}
			m.saveProfiles()
			return nil
		}
		if p.ID == "" {
			p.ID = newID()
		}
		dest := m.spaceStore(p.ID, kind)
		var err error
		if empty {
			err = storeFiles("", nil, dest)
		} else {
			err = m.copyCommon(kind, dest)
		}
		if err != nil {
			return m.Lerr(err, map[string]string{spaceSaves: "spaceSavesFailed", spaceConfig: "spaceConfigFailed"}[kind])
		}
		*flag = true
		m.saveProfiles()
		return m.settleSpaces()
	})
}

// dropSpace removes a profile's stored set; its saves are first added to the list of copies.
func (m *Manager) dropSpace(p *Profile, kind string) error {
	store := m.spaceStore(p.ID, kind)
	if kind == spaceSaves {
		m.savesMu.Lock()
		_, err := m.backupFrom(store, backupManual, p.Name)
		m.savesMu.Unlock()
		if err != nil {
			return err
		}
	}
	_ = os.RemoveAll(store)
	_ = os.Remove(filepath.Dir(store)) // only when nothing else is in it
	return nil
}
