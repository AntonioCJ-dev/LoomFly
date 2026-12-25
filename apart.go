package main

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Linux: a game that keeps its saves somewhere else.
//
// Steam sends to the cloud whatever is in the game's folder the moment the game ends, and its Stop button ends
// everything at once, Loomfly included. So when Steam opens the game, the usual saves are never moved: the game is
// told that the user's folders are elsewhere, and there it finds the same things as always except for its own
// folder, which is the profile's. Whatever happens, Steam only ever sees the usual saves.

// playApart prepares those folders. The game needs env, and done has to be called when it has closed.
func (m *Manager) playApart(id string) (env []string, done func(), err error) {
	store := m.spaceStore(id, spaceSaves)
	usual := m.savesDir()
	if usual == "" || !dirExists(store) {
		return nil, nil, &os.PathError{Op: "open", Path: store, Err: os.ErrNotExist}
	}
	if runtime.GOOS != "linux" {
		return nil, nil, os.ErrInvalid
	}
	if runsThroughWine(m.activeGameID(), m.settings.GamePath) {
		env, err = m.apartPrefix(store)
	} else {
		env, err = m.apartConfig(filepath.Join(m.spacesDir(), id, "home"), usual, store)
	}
	if err != nil {
		return nil, nil, err
	}
	m.shareRest(usual, store)
	return env, func() {
		m.shareRest(store, usual)
		for _, f := range []string{"Player.log", "ModLog.txt"} { // for the page of logs
			if b, err := os.ReadFile(filepath.Join(store, f)); err == nil && len(b) <= 4<<20 {
				_ = os.WriteFile(filepath.Join(usual, f), b, 0o644)
			}
		}
		for _, f := range restFiles(store) { // next time, the usual ones again
			_ = os.Remove(filepath.Join(store, filepath.FromSlash(f)))
		}
	}, nil
}

// restFiles are the files that the game keeps next to the saves: its options, and Hollow Knight's mod settings.
func restFiles(dir string) []string {
	saves := map[string]bool{}
	for _, f := range saveFiles(dir) {
		saves[f] = true
	}
	out := []string{}
	for _, f := range listFiles(dir) {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f)))
		low := strings.ToLower(f)
		if err != nil || saves[f] || info.Size() > 4<<20 || isSaveFile(f) || strings.HasSuffix(low, ".log") || strings.Contains(low, "modlog") || strings.HasSuffix(low, ".vdf") || strings.HasSuffix(low, ".loomfly") {
			continue
		}
		out = append(out, f)
	}
	return out
}

// shareRest copies those files, unless the ones there are newer: a game that was cut short.
func (m *Manager) shareRest(from, to string) {
	for _, f := range restFiles(from) {
		src, dest := filepath.Join(from, filepath.FromSlash(f)), filepath.Join(to, filepath.FromSlash(f))
		when := modTime(src)
		if info, err := os.Stat(dest); err == nil && !info.ModTime().Before(when) {
			continue
		}
		if b, err := os.ReadFile(src); err == nil {
			_ = writeChecked(dest, b, when)
		}
	}
}

// apartConfig makes a stand-in for ~/.config, for the native build.
func (m *Manager) apartConfig(root, usual, store string) ([]string, error) {
	company := filepath.Dir(usual)
	unity := filepath.Dir(company)
	at := root
	for _, d := range []string{filepath.Dir(unity), unity, company} {
		if err := mirror(d, at, filepath.Base(nextIn(d, usual))); err != nil {
			return nil, err
		}
		at = filepath.Join(at, filepath.Base(nextIn(d, usual)))
	}
	if err := relink(store, at); err != nil {
		return nil, err
	}
	return []string{"XDG_CONFIG_HOME=" + root}, nil
}

// nextIn is the folder inside dir on the way to p.
func nextIn(dir, p string) string {
	rel, _ := filepath.Rel(dir, p)
	first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
	return filepath.Join(dir, first)
}

// mirror fills dir with links to everything in src but one entry.
func mirror(src, dir, except string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	have, _ := os.ReadDir(dir)
	for _, e := range have {
		if e.Type()&fs.ModeSymlink != 0 {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	entries, _ := os.ReadDir(src)
	for _, e := range entries {
		if e.Name() != except {
			_ = os.Symlink(filepath.Join(src, e.Name()), filepath.Join(dir, e.Name())) // not if it left one of its own
		}
	}
	return nil
}

func relink(target, p string) error {
	if info, err := os.Lstat(p); err == nil {
		if info.Mode()&fs.ModeSymlink == 0 {
			return &os.PathError{Op: "symlink", Path: p, Err: os.ErrExist}
		}
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.Symlink(target, p)
}

// apartPrefix makes a copy of the game's Proton folder, once, for the Windows build.
func (m *Manager) apartPrefix(store string) ([]string, error) {
	g := m.activeGame()
	low := protonLocalLow(m.settings.GamePath, g.SteamAppID)
	if low == "" {
		return nil, os.ErrNotExist
	}
	usual := filepath.Join(low, "Team Cherry", g.TeamCherryDir)
	real, copied := low, filepath.Join(m.spacesDir(), "proton")
	for filepath.Base(real) != g.SteamAppID { // compatdata/<number>/pfx/drive_c/…
		real = filepath.Dir(real)
	}
	rel, _ := filepath.Rel(real, usual)
	if !dirExists(copied) {
		tmp := copied + ".new"
		_ = os.RemoveAll(tmp)
		if err := copyTree(real, tmp, usual); err != nil {
			_ = os.RemoveAll(tmp)
			return nil, err
		}
		if err := os.Rename(tmp, copied); err != nil {
			return nil, err
		}
	}
	if err := relink(store, filepath.Join(copied, rel)); err != nil {
		return nil, err
	}
	return []string{"STEAM_COMPAT_DATA_PATH=" + copied}, nil
}

// copyTree copies a folder with its links as they are, and without one of its folders.
func copyTree(src, dest, except string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == except {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dest, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(to, info.Mode().Perm()|0o700)
		case d.Type()&fs.ModeSymlink != 0:
			t, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(t, to)
		case d.Type().IsRegular():
			return copyFile(p, to, info)
		}
		return nil // sockets and the like
	})
}

func copyFile(src, dest string, info fs.FileInfo) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm()|0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chtimes(dest, info.ModTime(), info.ModTime())
}
