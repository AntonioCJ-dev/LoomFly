package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func spaceTest(t *testing.T, game string) (*Manager, func(string) string, func(string, string)) {
	m := testManager(t, game)
	m.running = func() bool { return false }
	if game == GameHollowKnight { // the game's own file, kept by the Modding API's installer
		put(t, filepath.Join(hkManagedDir(m.settings.GamePath), "Assembly-CSharp.dll.v"), "\x00HeroController\x00")
	}
	d := m.savesDir()
	slot := "user1.dat"
	if game == GameSilksong {
		slot = "7656/user1.dat"
	}
	path := func(f string) string {
		return filepath.Join(d, filepath.FromSlash(strings.Replace(slot, "user1.dat", f, 1)))
	}
	return m, func(f string) string { return get(path(f)) }, func(f, s string) { put(t, path(f), s) }
}

func own(t *testing.T, m *Manager, name, kind string, on, empty bool) {
	t.Helper()
	if err := m.SetProfileOwn(name, kind, on, empty); err != nil {
		t.Fatal(err)
	}
}

// playing puts the active profile's saves in place, as the helper does for as long as the game is open.
func playing(t *testing.T, m *Manager, on bool) {
	t.Helper()
	m.sessionOf = ""
	if p := m.ownProfile(); on && p != nil {
		m.sessionOf = p.ID
	}
	if err := m.SettleNow(); err != nil {
		t.Fatal(err)
	}
}

func use(t *testing.T, m *Manager, name string) {
	t.Helper()
	playing(t, m, false)
	defer playing(t, m, true)
	if name == "" {
		m.mu.Lock()
		m.setActiveProfileField(m.activeGameID(), "")
		m.mu.Unlock()
		if err := m.SettleNow(); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := m.ApplyProfile(name); err != nil {
		t.Fatal(err)
	}
}

func TestProfileSaves(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		t.Run(game, func(t *testing.T) {
			m, save, play := spaceTest(t, game)
			play("user1.dat", "main")
			play("user2.dat", "main two")
			put(t, filepath.Join(m.savesDir(), "Player.log"), "log")
			_, _ = m.CreateProfile("Boss", false)
			_, _ = m.CreateProfile("Fresh", false)
			_, _ = m.CreateProfile("Plain", false)
			own(t, m, "Boss", spaceSaves, true, false)
			own(t, m, "Fresh", spaceSaves, true, true)
			if save("user1.dat") != "main" {
				t.Fatal("turning it on for an idle profile touched the saves")
			}
			use(t, m, "Boss")
			if save("user1.dat") != "main" || save("user2.dat") != "main two" {
				t.Fatal("the copy isn't there")
			}
			play("user1.dat", "boss")
			use(t, m, "Fresh")
			if save("user1.dat") != "" || save("user2.dat") != "" {
				t.Fatalf("fresh has %q", save("user1.dat"))
			}
			play("user3.dat", "fresh three")
			use(t, m, "Plain")
			if save("user1.dat") != "main" || save("user2.dat") != "main two" || save("user3.dat") != "" {
				t.Fatal("the usual saves didn't come back")
			}
			play("user1.dat", "main+")
			use(t, m, "Boss")
			if save("user1.dat") != "boss" {
				t.Fatal("boss lost")
			}
			use(t, m, "")
			if save("user1.dat") != "main+" {
				t.Fatal("no profile uses the usual saves")
			}
			use(t, m, "Fresh")
			if save("user3.dat") != "fresh three" || save("user1.dat") != "" {
				t.Fatal("fresh lost")
			}
			// renaming keeps them
			if err := m.RenameProfile("Fresh", "New name"); err != nil {
				t.Fatal(err)
			}
			if err := m.SettleNow(); err != nil || save("user3.dat") != "fresh three" {
				t.Fatal("renamed", err)
			}
			// vanilla plays the usual ones, and coming back finds the profile's
			playing(t, m, false)
			if err := m.SetModsActive(false); err != nil {
				t.Fatal(err)
			}
			playing(t, m, true)
			if save("user1.dat") != "main+" || save("user3.dat") != "" {
				t.Fatal("vanilla")
			}
			if err := m.SetModsActive(true); err != nil {
				t.Fatal(err)
			}
			playing(t, m, true)
			if save("user3.dat") != "fresh three" {
				t.Fatal("mods again")
			}
			playing(t, m, false)
			// deleting the profile in use: the usual saves return and its own become a copy
			if err := m.DeleteProfile("New name"); err != nil {
				t.Fatal(err)
			}
			if save("user1.dat") != "main+" || save("user3.dat") != "" {
				t.Fatal("delete")
			}
			var kept *SaveBackup
			for _, b := range m.SaveBackups() {
				if b.Of == "New name" && b.Kind == backupManual {
					kept = &b
				}
			}
			if kept == nil {
				t.Fatalf("no copy of the deleted profile's saves: %+v", m.SaveBackups())
			}
			if err := m.RestoreSaves(kept.ID); err != nil || save("user3.dat") != "fresh three" {
				t.Fatal("copy unusable", err)
			}
			_ = os.Remove(filepath.Join(m.savesDir(), "user3.dat"))
			// giving them up
			use(t, m, "Boss")
			playing(t, m, false)
			own(t, m, "Boss", spaceSaves, false, false)
			if save("user1.dat") != "main+" {
				t.Fatal("own saves off")
			}
			if get(filepath.Join(m.savesDir(), "Player.log")) != "log" {
				t.Error("something else was touched")
			}
			if l := listFiles(m.spacesDir()); strings.Contains(strings.Join(l, " "), "p") && len(l) > 6 {
				t.Errorf("leftovers: %v", l)
			}
		})
	}
}

// The whole game, as the helper sees it: what Steam finds in the folder before and after must be the usual saves,
// with their dates.
func TestLookAfter(t *testing.T) {
	m, save, play := spaceTest(t, GameSilksong)
	play("user1.dat", "main")
	play("user2.dat", "main two")
	one := filepath.Join(m.savesDir(), "7656", "user1.dat")
	date := time.Now().Add(-100 * time.Hour).Truncate(time.Second)
	_ = os.Chtimes(one, date, date)
	_, _ = m.CreateProfile("Boss", false)
	own(t, m, "Boss", spaceSaves, true, true)
	if err := m.ApplyProfile("Boss"); err != nil {
		t.Fatal(err)
	}
	if save("user1.dat") != "main" {
		t.Fatal("choosing the profile moved the saves: Steam would see it")
	}
	id := m.ownProfile().ID
	other := NewManager(m.dataDir) // Loomfly's window, at the same time
	other.running = func() bool { return false }
	open := false
	m.running = func() bool { return open }
	atRelease := ""
	hooks := func(wrote string) ownHooks {
		return ownHooks{pause: time.Millisecond,
			hold: func() (func(), bool) {
				if save("user1.dat") != "main" {
					t.Error("moved before Steam was held")
				}
				return func() { atRelease = save("user1.dat") + "," + save("user2.dat") }, true
			},
			start: func([]string) (func(), error) {
				if save("user1.dat") == "main" || save("user2.dat") != "" {
					t.Error("the game sees the usual saves")
				}
				open = true
				if !other.isRunning() || other.SettleNow() != nil || save("user2.dat") != "" {
					t.Error("the window doesn't leave the saves alone")
				}
				if other.SetProfileOwn("Boss", spaceSaves, false, false) == nil || other.DeleteProfile("Boss") == nil {
					t.Error("allowed while playing")
				}
				return func() { play("user1.dat", wrote); open = false }, nil
			}}
	}
	m.lookAfter(id, hooks("boss"))
	if atRelease != "main,main two" || save("user1.dat") != "main" {
		t.Fatalf("Steam finds %q", atRelease)
	}
	if info, _ := os.Stat(one); !info.ModTime().Equal(date) {
		t.Error("the date changed: Steam would upload it again")
	}
	if other.isRunning() || fileExists(m.ownFile()) {
		t.Error("the session goes on")
	}
	if get(filepath.Join(m.spaceStore(id, spaceSaves), "7656", "user1.dat")) != "boss" {
		t.Fatal("the profile's progress is lost")
	}
	// its copies go back to the profile, not over the usual saves
	for _, b := range other.SaveBackups() {
		if b.Of == "Boss" {
			_ = os.RemoveAll(other.spaceStore(id, spaceSaves))
			if err := other.RestoreSaves(b.ID); err != nil {
				t.Fatal(err)
			}
			if get(filepath.Join(m.spaceStore(id, spaceSaves), "7656", "user1.dat")) != "boss" || save("user1.dat") != "main" {
				t.Error("restored in the wrong place")
			}
			break
		}
	}
	// Steam closed, or the game doesn't start: everything stays as it was, and it is said
	h := hooks("x")
	h.hold = func() (func(), bool) { return nil, false }
	m.lookAfter(id, h)
	var s ownSession
	if readJSON(m.ownFile(), &s); s.Error != "ownNeedsSteam" || save("user1.dat") != "main" || other.isRunning() {
		t.Errorf("no Steam: %+v", s)
	}
	h = hooks("x")
	h.start = func([]string) (func(), error) { return nil, os.ErrNotExist }
	m.lookAfter(id, h)
	if readJSON(m.ownFile(), &s); s.Error != "ownFailed" || save("user1.dat") != "main" {
		t.Errorf("no game: %+v", s)
	}
	// the helper is cut short: the next Loomfly puts things right
	_ = os.Remove(m.ownFile())
	m.sessionOf = id
	if err := m.SettleNow(); err != nil || save("user1.dat") != "boss" {
		t.Fatal(err)
	}
	play("user1.dat", "boss+")
	recoverSaves(m.dataDir)
	if save("user1.dat") != "main" || get(filepath.Join(m.spaceStore(id, spaceSaves), "7656", "user1.dat")) != "boss+" {
		t.Errorf("not recovered: %q", save("user1.dat"))
	}
}

// Whatever step a swap stops at, going on afterwards must find everybody's saves.
func TestProfileSavesInterrupted(t *testing.T) {
	m, save, play := spaceTest(t, GameSilksong)
	play("user1.dat", "main")
	play("user2.dat", "main two")
	_, _ = m.CreateProfile("Boss", false)
	own(t, m, "Boss", spaceSaves, true, true)
	use(t, m, "Boss")
	play("user1.dat", "boss")
	boss := m.profiles[0].ID

	// stopped while writing the usual saves back: the folder has a mixture
	if err := storeFiles(m.savesDir(), saveFiles(m.savesDir()), m.spaceStore(boss, spaceSaves)); err != nil {
		t.Fatal(err)
	}
	st := m.readSpaces()
	st[spaceSaves] = &spaceSlot{At: spaceCommon, Loading: true}
	_ = writeJSON(m.spaceFile(), st)
	play("user2.dat", "half")
	use(t, m, "")
	if save("user1.dat") != "main" || save("user2.dat") != "main two" {
		t.Fatalf("not finished: %q %q", save("user1.dat"), save("user2.dat"))
	}
	use(t, m, "Boss")
	if save("user1.dat") != "boss" || save("user2.dat") != "" {
		t.Fatalf("the mixture was stored as somebody's: %q %q", save("user1.dat"), save("user2.dat"))
	}
	// stopped between the renames of a stored set
	c := m.spaceStore(spaceCommon, spaceSaves)
	_ = os.Rename(c, c+".old")
	use(t, m, "")
	if save("user1.dat") != "main" {
		t.Fatal("old set not found")
	}
	// a stored set that isn't there: nothing is emptied
	_ = os.RemoveAll(m.spaceStore(boss, spaceSaves))
	if err := m.ApplyProfile("Boss"); err != nil {
		t.Fatal(err)
	}
	m.sessionOf = boss
	if m.SettleNow() == nil {
		t.Error("took a missing set for an empty one")
	}
	if save("user1.dat") != "main" || save("user2.dat") != "main two" {
		t.Error("saves lost")
	}
}

func TestProfileSettings(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		t.Run(game, func(t *testing.T) {
			m, save, play := spaceTest(t, game)
			play("user1.dat", "main")
			f := "a.b.cfg"
			if game == GameHollowKnight {
				f = "Mod.GlobalSettings.json"
			}
			p := filepath.Join(m.configDir(), f)
			put(t, p, "usual")
			_, _ = m.CreateProfile("Boss", false)
			own(t, m, "Boss", spaceConfig, true, false)
			use(t, m, "Boss")
			put(t, p, "boss")
			use(t, m, "")
			if get(p) != "usual" {
				t.Fatal("settings mixed")
			}
			if zb, err := m.buildProfileZip("Boss"); err != nil || !zipHas(t, zb, "BepInEx/config/"+f, "boss") {
				t.Error("sharing a waiting profile sends somebody else's settings", err)
			}
			use(t, m, "Boss")
			if get(p) != "boss" || save("user1.dat") != "main" {
				t.Fatal("settings lost")
			}
			// a search for a faulty mod keeps the profile's things in place
			_ = writeJSON(m.bisectFile(game), &Bisect{Game: game, Profile: "Boss"})
			use(t, m, "")
			if get(p) != "boss" {
				t.Error("the search changed the settings")
			}
			_ = os.Remove(m.bisectFile(game))
			// an imported profile brings its settings without changing the usual ones
			use(t, m, "")
			var buf bytes.Buffer
			zw := zip.NewWriter(&buf)
			for n, s := range map[string]string{"export.r2x": "profileName: Friend\nmods: []\n", "BepInEx/config/" + f: "friend", "BepInEx/config/user1.dat": "evil"} {
				w, _ := zw.Create(n)
				_, _ = w.Write([]byte(s))
			}
			_ = zw.Close()
			_ = m.cat.loadPackages([]*TSPackage{pkg("x-Y", "", nil, "1.0")}, time.Now())
			if _, err := m.ImportProfileZip(buf.Bytes(), ""); err != nil {
				t.Fatal(err)
			}
			if get(p) != "friend" {
				t.Errorf("imported settings: %q", get(p))
			}
			if game == GameHollowKnight && save("user1.dat") != "main" {
				t.Fatal("an imported profile wrote a save")
			}
			use(t, m, "")
			if get(p) != "usual" {
				t.Errorf("the import changed the usual settings: %q", get(p))
			}
		})
	}
}

func zipHas(t *testing.T, b []byte, name, body string) bool {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name == name {
			rc, _ := f.Open()
			var o bytes.Buffer
			_, _ = o.ReadFrom(rc)
			rc.Close()
			return o.String() == body
		}
	}
	return false
}

func TestPreflight(t *testing.T) {
	m := testManager(t, GameSilksong, pkg("a-Main", "", []string{"z-Lib-1.0.0", "z-Off-1.0.0", "z-Old-2.0.0", "z-Gone-1.0.0"}, "1.0.0"), pkg("z-Lib", "", nil, "1.0.0"), pkg("z-Off", "", nil, "1.0.0"), pkg("z-Old", "", nil, "2.1.0"))
	add := func(n, v string, on bool, deps ...string) {
		m.state.Mods[n] = &ModRecord{FullName: n, Name: n[2:], Version: v, Enabled: on, Dependencies: deps}
	}
	add("a-Main", "1.0.0", true, "z-Lib-1.0.0", "z-Off-1.0.0", "z-Old-2.0.0", "z-Gone-1.0.0")
	add("z-Off", "1.0.0", false)
	add("z-Old", "1.0.0", true)
	add("a-Asleep", "1.0.0", false, "z-Nothing-1.0.0")
	got := []string{}
	for _, n := range m.Preflight().Needs {
		got = append(got, n.key()+map[bool]string{true: "+", false: "-"}[n.CanFix])
	}
	if s := strings.Join(got, " "); s != "disabled:z-off:+ missing:z-gone:- missing:z-lib:+ old:z-old:2.0.0+" {
		t.Error(s)
	}
	m.IgnoreNeeds()
	if len(m.Preflight().Needs) != 0 {
		t.Error("still asked")
	}
	add("a-Other", "1.0.0", true, "z-More-1.0.0")
	if n := m.Preflight().Needs; len(n) != 1 || n[0].Name != "z-More" {
		t.Errorf("new needs must be said: %+v", n)
	}
}

func TestGameChange(t *testing.T) {
	m := testManager(t, GameSilksong, pkg("a-Old", "", nil, "1.0.0"), pkg("a-New", "", nil, "1.0.0"))
	lib := filepath.Join(filepath.Dir(m.settings.GamePath), "steamapps")
	dir := filepath.Join(lib, "common", "Hollow Knight Silksong")
	_ = os.MkdirAll(filepath.Dir(dir), 0o755)
	if err := os.Rename(m.settings.GamePath, dir); err != nil {
		t.Fatal(err)
	}
	m.settings.GamePath = dir
	upd := time.Now().Add(-time.Hour)
	m.cat.Get("a-Old").DateUpdated = upd.Add(-48 * time.Hour).Format(time.RFC3339)
	m.cat.Get("a-New").DateUpdated = upd.Add(time.Minute).Format(time.RFC3339)
	for _, n := range []string{"a-Old", "a-New"} {
		m.state.Mods[n] = &ModRecord{FullName: n, Enabled: true}
	}
	acf := func(b string) {
		put(t, filepath.Join(lib, "appmanifest_1030300.acf"), "\"AppState\"\n{\n\t\"buildid\"\t\t\""+b+"\"\n\t\"LastUpdated\"\t\t\""+itoa(upd.Unix())+"\"\n}")
	}
	acf("100")
	if m.Preflight().Game != nil {
		t.Error("the first look says nothing")
	}
	acf("101")
	c := m.Preflight().Game
	if c == nil || len(c.Old) != 1 || c.Old[0] != "a-Old" || c.Of != 2 || c.When.Unix() != upd.Unix() {
		t.Fatalf("%+v", c)
	}
	m.GameChangeSeen()
	if m.Preflight().Game != nil {
		t.Error("said twice")
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestCatalogNews(t *testing.T) {
	m := testManager(t, GameSilksong, pkg("a-One", "", nil, "1.0.0"), pkg("a-Two", "", nil, "1.0.0"))
	m.settings.Favorites = map[string][]string{GameSilksong: {"a-Two"}}
	if n := m.CatalogNews(false); len(n.New) != 0 || !n.Since.IsZero() {
		t.Errorf("first visit: %+v", n)
	}
	_ = m.cat.loadPackages([]*TSPackage{pkg("a-One", "", nil, "1.1.0"), pkg("a-Two", "", nil, "1.2.0"), pkg("a-Three", "", nil, "1.0.0")}, time.Now())
	if n := m.CatalogNews(false); len(n.New) != 0 {
		t.Errorf("same visit: %+v", n)
	}
	// what the visit was compared with is its last look, so go back and wait
	var l visitLog
	readJSON(m.visitFile(GameSilksong), &l)
	l.Now = &visit{When: time.Now().Add(-48 * time.Hour), Mods: map[string]string{"a-One": "1.0.0", "a-Two": "1.0.0"}}
	_ = writeJSON(m.visitFile(GameSilksong), l)
	for i := 0; i < 2; i++ { // it stays during the whole visit
		n := m.CatalogNews(false)
		if len(n.New) != 1 || n.New[0] != "a-Three" || len(n.Favs) != 1 || n.Favs[0].To != "1.2.0" {
			t.Fatalf("%d: %+v", i, n)
		}
	}
	if n := m.CatalogNews(true); len(n.New)+len(n.Favs) != 0 {
		t.Error("dismissed")
	}
	if n := m.CatalogNews(false); len(n.New)+len(n.Favs) != 0 {
		t.Error("dismissed news came back")
	}
}

func TestOwnSavesOnlyWhereTheyWork(t *testing.T) {
	m, _, _ := spaceTest(t, GameSilksong)
	_, _ = m.CreateProfile("P", true)
	if !m.ownSavesPossible() {
		t.Fatal("a plain copy of the game should have them")
	}
	put(t, filepath.Join(m.settings.GamePath, "gamelaunchhelper.exe"), "")
	if DetectStore(m.settings.GamePath) == "xbox" && (m.ownSavesPossible() || m.SetProfileOwn("P", spaceSaves, true, true) == nil) {
		t.Error("offered with the Xbox app, which keeps the saves elsewhere")
	}
}
