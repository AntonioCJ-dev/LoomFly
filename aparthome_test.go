//go:build linux

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// What Windows does, with folders like the ones there: the game is given another user's folder where everything is
// the same but its own folder. The usual saves stay where they are, so it doesn't matter when Steam looks.
func windowsHome(t *testing.T) (home, usual, store string) {
	home = t.TempDir()
	usual = filepath.Join(home, "AppData", "LocalLow", "Team Cherry", "Hollow Knight Silksong")
	put(t, filepath.Join(usual, "7656", "user1.dat"), "main")
	put(t, filepath.Join(home, "AppData", "LocalLow", "Other", "a.txt"), "other")
	put(t, filepath.Join(home, "AppData", "Roaming", "b.txt"), "roaming")
	put(t, filepath.Join(home, "Documents", "c.txt"), "doc")
	store = t.TempDir()
	put(t, filepath.Join(store, "7656", "user1.dat"), "boss")
	return
}

func TestApartTreeIsTheSameButForTheGame(t *testing.T) {
	home, usual, store := windowsHome(t)
	root := filepath.Join(t.TempDir(), "home")
	for i := 0; i < 2; i++ { // the second time over what a game cut short has left
		if err := apartTree(root, home, usual, store); err != nil {
			t.Fatal(err)
		}
		for f, want := range map[string]string{
			"AppData/LocalLow/Team Cherry/Hollow Knight Silksong/7656/user1.dat": "boss",
			"AppData/LocalLow/Other/a.txt":                                       "other", "AppData/Roaming/b.txt": "roaming", "Documents/c.txt": "doc",
		} {
			if got := get(filepath.Join(root, filepath.FromSlash(f))); got != want {
				t.Errorf("%s: %q", f, got)
			}
		}
	}
	put(t, filepath.Join(home, "Documents", "empty", "x"), "")
	_ = os.Remove(filepath.Join(home, "Documents", "empty", "x"))
	dropTree(root, home, usual)
	if dirExists(root) || !dirExists(filepath.Join(home, "Documents", "empty")) {
		t.Error("too much or too little")
	}
	if fileExists(filepath.Join(root, "Documents", "c.txt")) || get(filepath.Join(home, "Documents", "c.txt")) != "doc" ||
		get(filepath.Join(usual, "7656", "user1.dat")) != "main" || get(filepath.Join(store, "7656", "user1.dat")) != "boss" {
		t.Error("taking the links away touched what is behind them")
	}
}

func apartBoss(t *testing.T) (m *Manager, id, usual, store string, save func(string) string) {
	m, save, play := spaceTest(t, GameSilksong)
	play("user1.dat", "main")
	put(t, filepath.Join(m.savesDir(), "options.json"), "usual")
	_, _ = m.CreateProfile("Boss", false)
	own(t, m, "Boss", spaceSaves, true, true)
	if err := m.ApplyProfile("Boss"); err != nil {
		t.Fatal(err)
	}
	id = m.ownProfile().ID
	return m, id, m.savesDir(), m.spaceStore(id, spaceSaves), save
}

func TestLookAfterApartNeverMovesTheUsualSaves(t *testing.T) {
	m, id, _, store, save := apartBoss(t)
	h := ownHooks{pause: time.Millisecond, apart: m.playApart,
		hold: func() (func(), bool) {
			return func() {
				if m.ownSessionNow() != nil {
					t.Error("Steam let go before the end")
				}
			}, true
		},
		start: func(env []string) (func(), error) {
			if len(env) == 0 {
				t.Error("the game isn't told where to look")
			}
			if save("user1.dat") != "main" {
				t.Error("moved")
			}
			if get(filepath.Join(store, "options.json")) != "usual" {
				t.Error("the options aren't there")
			}
			put(t, filepath.Join(store, "7656", "user1.dat"), "boss")
			return func() {}, nil
		}}
	m.lookAfter(id, h)
	if save("user1.dat") != "main" || get(filepath.Join(store, "7656", "user1.dat")) != "boss" || m.ownSessionNow() != nil {
		t.Error("not as it should be at the end")
	}
	n := 0
	for _, b := range m.SaveBackups() {
		if b.Of == "Boss" {
			n++
		}
	}
	m.lookAfter(id, h)
	if len(m.SaveBackups()) == 0 || n > 1 {
		t.Error("copies", n)
	}
	// when the folders can't be prepared the game isn't opened
	h.apart = func(string) ([]string, func(), error) { return nil, nil, os.ErrInvalid }
	h.start = func([]string) (func(), error) { t.Error("played with the wrong saves"); return func() {}, nil }
	m.lookAfter(id, h)
	var s ownSession
	if readJSON(m.ownFile(), &s); s.State != ownFailed || save("user1.dat") != "main" {
		t.Errorf("%+v", s)
	}
}

// The helper is ended together with the game: what it had left to do is done later.
func TestApartIsFinishedAfterACut(t *testing.T) {
	m, id, usual, store, save := apartBoss(t)
	_, _, err := m.playApart(id)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(store, "7656", "user1.dat"), "boss")
	put(t, filepath.Join(store, "Player.log"), "new")
	later := time.Now().Add(time.Minute)
	put(t, filepath.Join(store, "options.json"), "changed")
	_ = os.Chtimes(filepath.Join(store, "options.json"), later, later)
	recoverSaves(m.dataDir)
	if get(filepath.Join(usual, "Player.log")) != "new" || get(filepath.Join(usual, "options.json")) != "changed" {
		t.Error("the log and the options stay behind")
	}
	if save("user1.dat") != "main" || get(filepath.Join(store, "7656", "user1.dat")) != "boss" || fileExists(filepath.Join(store, "options.json")) {
		t.Error("saves")
	}
	put(t, filepath.Join(usual, "Player.log"), "later")
	recoverSaves(m.dataDir)
	if get(filepath.Join(usual, "Player.log")) != "later" {
		t.Error("done twice")
	}
}

// Silksong's mods keep each slot's data next to the saves: it is progress, not options.
func TestWhatModsKeepForEachSlotIsProgress(t *testing.T) {
	for f, want := range map[string]bool{
		"7656/Modded/user1/OncePerSave/org.x.json.dat": true, "7656/Modded/Global/a.json.dat": true, "default/Modded/a.dat": true, "7656/user1.dat": true,
		"user1.json": true, "user1.modded.json.bak": true, "options.json": false, "Architect/a.json": false, "7656/steam_autocloud.vdf": false, "7656/a.log": false, "7656/a.dat.loomfly": false, "76x/a.dat": false,
	} {
		if isSaveFile(f) != want {
			t.Error(f)
		}
	}
	m, id, usual, store, _ := apartBoss(t)
	put(t, filepath.Join(usual, "7656", "Modded", "user1", "x.json.dat"), "mine")
	_, done, err := m.playApart(id)
	if err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(store, "7656", "Modded", "user1", "x.json.dat")) {
		t.Error("one profile's progress in another")
	}
	put(t, filepath.Join(store, "7656", "Modded", "user1", "x.json.dat"), "boss")
	done()
	if get(filepath.Join(usual, "7656", "Modded", "user1", "x.json.dat")) != "mine" || get(filepath.Join(store, "7656", "Modded", "user1", "x.json.dat")) != "boss" {
		t.Error("mixed")
	}
}
