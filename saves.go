package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Copies of the game's save files, kept in Loomfly's own data folder (never inside the game's).

const (
	backupAuto    = "auto"    // made before playing with mods
	backupManual  = "manual"  // asked for by the user
	backupRestore = "restore" // what was there before going back to another copy
	keepAuto      = 20
	keepRestore   = 5
	maxSaveFile   = 64 << 20
)

type SaveBackup struct {
	ID    string    `json:"id"`
	Kind  string    `json:"kind"`
	When  time.Time `json:"when"`
	Size  int64     `json:"size"`
	Files int       `json:"files"`
	Slots []string  `json:"slots"`
	Of    string    `json:"of,omitempty"` // the profile they belong to, "" for the usual saves
	hash  string
}

var (
	saveNameRe   = regexp.MustCompile(`(?i)^(user\d+(_[\d.]*\d)?\.(dat|(modded\.)?json)|shared\.dat)(\.bak\w*)?$`)
	saveSlotRe   = regexp.MustCompile(`(?i)^user(\d+)\.dat$`)
	accountRe    = regexp.MustCompile(`^(\d+|default)/`)
	restorePtRe  = regexp.MustCompile(`(?i)(^|/)restore_points\d*(/|$)`)
	backupNameRe = regexp.MustCompile(`^(\d{8}-\d{6})(?:-\d+)?-(auto|manual|restore)\.zip$`)
)

const backupStamp = "20060102-150405"

// isSaveFile reports whether a file (path relative to the game's data folder) belongs to the player's progress:
// the save slots with their own backups, modded data of each slot and Silksong's restore points.
func isSaveFile(rel string) bool {
	rel = filepath.ToSlash(rel)
	if low := strings.ToLower(rel); accountRe.MatchString(low) { // the folder of each Steam account, mods' data included
		return !strings.HasSuffix(low, ".vdf") && !strings.HasSuffix(low, ".log") && !strings.HasSuffix(low, ".loomfly")
	}
	return saveNameRe.MatchString(path.Base(rel)) || restorePtRe.MatchString(path.Dir(rel)+"/")
}

func (m *Manager) backupsDir() string { return filepath.Join(m.dataDir, "saves", m.activeGameID()) }

func (m *Manager) savesDir() string { return unityDataDir(m.activeGameID(), m.settings.GamePath) }

// saveFiles lists the save files, relative to dir with forward slashes.
func saveFiles(dir string) []string {
	out := []string{}
	if dir == "" {
		return out
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if strings.Count(rel, "/") >= 4 {
				return filepath.SkipDir
			}
			return nil
		}
		if info, err := d.Info(); err == nil && d.Type().IsRegular() && info.Size() <= maxSaveFile && isSaveFile(rel) {
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func (m *Manager) SaveBackups() []SaveBackup {
	dir := m.backupsDir()
	entries, _ := os.ReadDir(dir)
	out := []SaveBackup{}
	for _, e := range entries {
		mm := backupNameRe.FindStringSubmatch(e.Name())
		if mm == nil {
			continue
		}
		when, err := time.ParseInLocation(backupStamp, mm[1], time.Local)
		if err != nil {
			continue
		}
		b := SaveBackup{ID: e.Name(), Kind: mm[2], When: when, Slots: []string{}}
		if info, err := e.Info(); err == nil {
			b.Size = info.Size()
		}
		zr, err := zip.OpenReader(filepath.Join(dir, e.Name()))
		if err != nil {
			continue // unfinished or damaged: never offered
		}
		b.hash, b.Of, _ = strings.Cut(zr.Comment, "\n")
		b.Files = len(zr.File)
		seen := map[string]bool{}
		for _, f := range zr.File {
			if s := saveSlotRe.FindStringSubmatch(path.Base(f.Name)); s != nil && !seen[s[1]] && !restorePtRe.MatchString(path.Dir(f.Name)+"/") {
				seen[s[1]] = true
				b.Slots = append(b.Slots, s[1])
			}
		}
		zr.Close()
		sort.Strings(b.Slots)
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out
}

// BackupSaves copies the save files. An automatic copy is skipped when nothing changed since the last one.
// It returns the new copy's name, or "" if there was nothing (new) to copy.
func (m *Manager) BackupSaves(kind string) (string, error) {
	m.savesMu.Lock()
	defer m.savesMu.Unlock()
	return m.backupSaves(kind)
}

func (m *Manager) backupSaves(kind string) (string, error) {
	return m.backupFrom(m.savesDir(), kind, m.savesOwner())
}

// savesOwner names the profile whose saves are in the game's folder.
func (m *Manager) savesOwner() string {
	id := m.readSpaces()[spaceSaves].At
	for _, p := range m.profiles {
		if p.ID == id && id != "" {
			return p.Name
		}
	}
	return ""
}

func (m *Manager) backupFrom(src, kind, of string) (string, error) {
	files := saveFiles(src)
	if len(files) == 0 {
		if kind == backupManual && src == m.savesDir() {
			return "", m.Lerr(nil, "noSaves")
		}
		return "", nil
	}
	data := make([][]byte, len(files))
	h := sha256.New()
	for i, f := range files {
		b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(f)))
		if err != nil {
			return "", m.Lerr(err, "backupFailed")
		}
		data[i] = b
		_, _ = io.WriteString(h, f+"\x00")
		sum := sha256.Sum256(b)
		h.Write(sum[:])
	}
	hash := hex.EncodeToString(h.Sum(nil))
	if kind == backupAuto {
		for _, b := range m.SaveBackups() { // the last copy of these same saves
			if b.Of == of {
				if b.hash == hash {
					return "", nil
				}
				break
			}
		}
	}
	dir := m.backupsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", m.Lerr(err, "backupFailed")
	}
	stamp := time.Now().Format(backupStamp)
	name := stamp + "-" + kind + ".zip"
	for i := 2; fileExists(filepath.Join(dir, name)); i++ {
		name = stamp + "-" + string(rune('0'+i%10)) + "-" + kind + ".zip"
	}
	tmp := filepath.Join(dir, name+".tmp")
	err := func() error {
		f, err := os.Create(tmp)
		if err != nil {
			return err
		}
		defer f.Close()
		zw := zip.NewWriter(f)
		if of != "" {
			hash += "\n" + of
		}
		_ = zw.SetComment(hash)
		for i, n := range files {
			hd := &zip.FileHeader{Name: n, Method: zip.Deflate}
			if info, err := os.Stat(filepath.Join(src, filepath.FromSlash(n))); err == nil {
				hd.Modified = info.ModTime()
			}
			w, err := zw.CreateHeader(hd)
			if err != nil {
				return err
			}
			if _, err := w.Write(data[i]); err != nil {
				return err
			}
		}
		if err := zw.Close(); err != nil {
			return err
		}
		return f.Sync()
	}()
	if err == nil {
		err = os.Rename(tmp, filepath.Join(dir, name))
	}
	if err != nil {
		_ = os.Remove(tmp)
		return "", m.Lerr(err, "backupFailed")
	}
	m.pruneBackups()
	return name, nil
}

// pruneBackups keeps the newest automatic copies; the ones the user made are never deleted by Loomfly.
func (m *Manager) pruneBackups() {
	n := map[string]int{}
	for _, b := range m.SaveBackups() {
		n[b.Kind]++
		if b.Kind == backupAuto && n[b.Kind] > keepAuto || b.Kind == backupRestore && n[b.Kind] > keepRestore {
			_ = os.Remove(filepath.Join(m.backupsDir(), b.ID))
		}
	}
}

func (m *Manager) backupPath(id string) (string, error) {
	p := filepath.Join(m.backupsDir(), id)
	if !backupNameRe.MatchString(id) || !fileExists(p) {
		return "", m.Lerr(nil, "backupGone")
	}
	return p, nil
}

// RestoreSaves puts a copy's files back. What was there is copied first, so it can always be undone, and
// save files the copy doesn't contain are left alone.
func (m *Manager) RestoreSaves(id string) error {
	m.savesMu.Lock()
	defer m.savesMu.Unlock()
	p, err := m.backupPath(id)
	if err != nil {
		return err
	}
	if m.isRunning() {
		return m.Lerr(nil, "closeGameFirst")
	}
	dir := m.savesDir()
	if dir == "" {
		return m.Lerr(nil, "noSaves")
	}
	of := ""
	zr, err := zip.OpenReader(p)
	if err != nil {
		return m.Lerr(err, "backupGone")
	}
	defer zr.Close()
	// A copy of a profile's own saves goes back to that profile, if it still has them.
	if _, name, _ := strings.Cut(zr.Comment, "\n"); name != "" {
		if i := m.profileIndex(name); i >= 0 && m.profiles[i].OwnSaves {
			of, dir = name, m.spaceStore(m.profiles[i].ID, spaceSaves)
		}
	}
	// read everything (this also checks each file's CRC) before touching the current saves
	type item struct {
		rel  string
		mod  time.Time
		data []byte
	}
	var items []item
	for _, f := range zr.File {
		rel := cleanZipPath(f.Name)
		if rel == "" || !isSaveFile(rel) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return m.Lerr(err, "restoreFailed")
		}
		b, err := io.ReadAll(io.LimitReader(rc, maxSaveFile+1))
		rc.Close()
		if err != nil {
			return m.Lerr(err, "restoreFailed")
		}
		items = append(items, item{rel, f.Modified, b})
	}
	if len(items) == 0 {
		return m.Lerr(nil, "backupGone")
	}
	if len(saveFiles(dir)) > 0 {
		if _, err := m.backupFrom(dir, backupRestore, of); err != nil {
			return err
		}
	}
	for _, it := range items {
		dst := filepath.Join(dir, filepath.FromSlash(it.rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return m.Lerr(err, "restoreFailed")
		}
		tmp := dst + ".loomfly"
		if err := os.WriteFile(tmp, it.data, 0o644); err != nil {
			return m.Lerr(err, "restoreFailed")
		}
		if err := os.Rename(tmp, dst); err != nil {
			_ = os.Remove(tmp)
			return m.Lerr(err, "restoreFailed")
		}
	}
	return nil
}

func (m *Manager) DeleteBackup(id string) error {
	p, err := m.backupPath(id)
	if err != nil {
		return err
	}
	return os.Remove(p)
}
