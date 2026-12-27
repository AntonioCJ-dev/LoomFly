package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func put(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(p string) string { b, _ := os.ReadFile(p); return string(b) }

// testManager builds a manager over fake games in a temporary folder (with its own home, so save files too).
func testManager(t *testing.T, game string, pkgs ...*TSPackage) *Manager {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("USERPROFILE", filepath.Join(root, "home"))
	t.Setenv("XDG_CONFIG_HOME", "")
	hk, ss := filepath.Join(root, "Hollow Knight"), filepath.Join(root, "Hollow Knight Silksong")
	ext := ".x86_64" // a native build, so the save folder is known on every system
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	put(t, filepath.Join(hk, "hollow_knight"+ext), "x")
	put(t, filepath.Join(hk, "hollow_knight_Data", "Managed", "Assembly-CSharp.dll"), "\x00HeroController\x00ModHooks")
	put(t, filepath.Join(hk, "hollow_knight_Data", "Managed", "MMHOOK_Assembly-CSharp.dll"), "x")
	put(t, filepath.Join(ss, "Hollow Knight Silksong"+ext), "x")
	put(t, filepath.Join(ss, "Hollow Knight Silksong_Data", "Managed", "Assembly-CSharp.dll"), "\x00HeroController\x00")
	put(t, filepath.Join(ss, "winhttp.dll"), "x")
	put(t, filepath.Join(ss, "doorstop_config.ini"), "[General]\nenabled = true\n")
	put(t, filepath.Join(ss, "BepInEx", "core", "BepInEx.dll"), "x")
	d := filepath.Join(root, "data")
	_ = os.MkdirAll(d, 0o755)
	_ = writeJSON(filepath.Join(d, "settings.json"), map[string]any{"activeGame": game, "language": "en",
		"gamePaths": map[string]string{GameHollowKnight: hk, GameSilksong: ss}, "activeProfiles": map[string]string{}})
	m := NewManager(d)
	m.cat.mu.Lock()
	m.cat.packages = pkgs
	m.cat.byName = map[string]*TSPackage{}
	for _, p := range pkgs {
		m.cat.byName[p.FullName] = p
	}
	m.cat.mu.Unlock()
	return m
}

func pkg(full, id string, deps []string, versions ...string) *TSPackage {
	o, n, _ := strings.Cut(full, "-")
	p := &TSPackage{FullName: full, Owner: o, Name: n, InternalID: id}
	for _, v := range versions {
		p.Versions = append(p.Versions, TSVersion{Name: n, VersionNumber: v, Dependencies: deps, Description: n + " mod"})
	}
	return p
}

func TestSaves(t *testing.T) {
	m := testManager(t, GameHollowKnight)
	dir := m.savesDir()
	if dir == "" {
		t.Skip("no save folder on this system")
	}
	if n, err := m.BackupSaves(backupAuto); n != "" || err != nil {
		t.Fatalf("nothing to copy: %q %v", n, err)
	}
	if _, err := m.BackupSaves(backupManual); err == nil {
		t.Fatal("a manual copy without saves should say so")
	}
	put(t, filepath.Join(dir, "user1.dat"), "slot one")
	put(t, filepath.Join(dir, "user1.modded.json"), "{}")
	put(t, filepath.Join(dir, "user1_1.5.78.11833.dat"), "old build")
	put(t, filepath.Join(dir, "user3.dat"), "slot three")
	put(t, filepath.Join(dir, "7656119", "Restore_Points1", "restoreData1.dat"), "point")
	put(t, filepath.Join(dir, "Player.log"), "log")
	put(t, filepath.Join(dir, "ModLog.txt"), "log")
	put(t, filepath.Join(dir, "SomeMod.GlobalSettings.json"), "{}")
	if f := saveFiles(dir); len(f) != 5 {
		t.Fatalf("save files: %v", f)
	}
	first, err := m.BackupSaves(backupAuto)
	if err != nil || first == "" {
		t.Fatal(first, err)
	}
	if again, err := m.BackupSaves(backupAuto); again != "" || err != nil {
		t.Fatalf("unchanged saves copied again: %q %v", again, err)
	}
	bs := m.SaveBackups()
	if len(bs) != 1 || !reflect.DeepEqual(bs[0].Slots, []string{"1", "3"}) || bs[0].Files != 5 {
		t.Fatalf("%+v", bs)
	}
	put(t, filepath.Join(dir, "user1.dat"), "ruined")
	put(t, filepath.Join(dir, "user2.dat"), "new slot")
	if err := m.RestoreSaves(first); err != nil {
		t.Fatal(err)
	}
	if get(filepath.Join(dir, "user1.dat")) != "slot one" || get(filepath.Join(dir, "user2.dat")) != "new slot" {
		t.Fatal("restore: wrong contents")
	}
	var undo string
	for _, b := range m.SaveBackups() {
		if b.Kind == backupRestore {
			undo = b.ID
		}
	}
	if undo == "" {
		t.Fatal("no safety copy before restoring")
	}
	if err := m.RestoreSaves(undo); err != nil || get(filepath.Join(dir, "user1.dat")) != "ruined" {
		t.Fatal("couldn't undo the restore", err)
	}
	for _, bad := range []string{"", "../settings.json", "20200101-000000-auto.zip", `..\x.zip`} {
		if m.RestoreSaves(bad) == nil || m.DeleteBackup(bad) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	// a damaged copy must not touch the current saves
	zr, err := zip.OpenReader(filepath.Join(m.backupsDir(), first))
	if err != nil {
		t.Fatal(err)
	}
	off, _ := zr.File[len(zr.File)-1].DataOffset()
	zr.Close()
	b, _ := os.ReadFile(filepath.Join(m.backupsDir(), first))
	b[off+2] ^= 0xff
	_ = os.WriteFile(filepath.Join(m.backupsDir(), first), b, 0o644)
	if m.RestoreSaves(first) == nil {
		t.Error("restored a damaged copy")
	}
	if get(filepath.Join(dir, "user1.dat")) != "ruined" {
		t.Error("a failed restore changed the saves")
	}
	// automatic copies are limited, manual ones never go away
	if _, err := m.BackupSaves(backupManual); err != nil {
		t.Fatal(err)
	}
	good := m.SaveBackups()[0]
	src, _ := os.ReadFile(filepath.Join(m.backupsDir(), good.ID))
	for i := 0; i < keepAuto+8; i++ {
		stamp := time.Now().Add(-time.Duration(i+1) * time.Hour).Format(backupStamp)
		_ = os.WriteFile(filepath.Join(m.backupsDir(), stamp+"-auto.zip"), src, 0o644)
	}
	m.pruneBackups()
	n := map[string]int{}
	for _, b := range m.SaveBackups() {
		n[b.Kind]++
	}
	if n[backupAuto] != keepAuto || n[backupManual] != 1 {
		t.Errorf("after pruning: %v", n)
	}
}

func utf16le(s string) string {
	var b bytes.Buffer
	for _, u := range utf16.Encode([]rune(s)) {
		b.WriteByte(byte(u))
		b.WriteByte(byte(u >> 8))
	}
	return b.String()
}

func fakeDLL(version string, names ...string) string {
	return "MZ" + "\x00" + strings.Join(names, "\x00") + "\x00" + utf16le("Assembly Version") + "\x00\x00\x00\x00" + utf16le(version) + "\x00\x00"
}

func TestAdoptHollowKnight(t *testing.T) {
	m := testManager(t, GameHollowKnight,
		pkg("dev-Arcade_Knight", "ArcadeKnight", []string{"dev-SFCore-1.0"}, "1.3.0.0"),
		pkg("dev-SFCore", "SFCore", nil, "1.5.0.0"), pkg("dev-Vasi", "Vasi", nil, "2.0.0.0"))
	mods := hkModsDir(m.settings.GamePath)
	put(t, filepath.Join(mods, "Arcade Knight", "ArcadeKnight.dll"), fakeDLL("1.2.0.0"))
	put(t, filepath.Join(mods, "Arcade Knight", "assets", "a.png"), "x")
	put(t, filepath.Join(mods, "SFCore", "SFCore.dll"), fakeDLL("1.5.0.0"))
	put(t, filepath.Join(mods, "My Own Mod", "Own.dll"), fakeDLL("0.0.0.0"))
	put(t, filepath.Join(mods, "Readme", "notes.txt"), "x")
	put(t, filepath.Join(mods, "Disabled", "Vasi", "Vasi.dll"), "MZ")
	if n := len(m.Adoptables()); n != 4 {
		t.Fatalf("found %d: %+v", n, m.Adoptables())
	}
	if _, err := m.CreateProfile("P", false); err != nil {
		t.Fatal(err)
	}
	if n, err := m.Adopt(nil); err != nil || n != 4 {
		t.Fatal(n, err)
	}
	a := m.state.Mods["dev-Arcade_Knight"]
	if a == nil || a.Version != "1.2.0.0" || len(a.Files) != 2 || !a.Enabled || a.Local || len(a.Dependencies) != 1 {
		t.Fatalf("%+v", a)
	}
	if r := m.state.Mods["dev-Vasi"]; r == nil || r.Enabled || r.Version != "0" {
		t.Fatalf("disabled mod: %+v", r)
	}
	if r := m.state.Mods["Local-My_Own_Mod"]; r == nil || !r.Local || r.Version != "local" {
		t.Fatalf("local mod: %+v", r)
	}
	if u := m.Unmanaged(); !reflect.DeepEqual(u, []string{"Readme"}) {
		t.Errorf("still outside: %v", u)
	}
	ups := m.updates()
	if len(ups) != 2 { // Arcade Knight (older) and Vasi (unknown); SFCore is current
		t.Errorf("updates: %+v", ups)
	}
	// and they can be switched off and on like any other
	if err := m.SetEnabled("dev-Arcade_Knight", false, false); err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(mods, "Arcade Knight", "ArcadeKnight.dll")) || !fileExists(filepath.Join(mods, "Disabled", "Arcade Knight", "assets", "a.png")) {
		t.Error("disabling an adopted mod didn't move its files")
	}
	if err := m.SetEnabled("dev-Vasi", true, false); err != nil || !fileExists(filepath.Join(mods, "Vasi", "Vasi.dll")) {
		t.Error("enabling an adopted mod", err)
	}
	if _, err := m.Adopt(nil); err == nil {
		t.Error("nothing left to adopt, but no error")
	}
	m2 := NewManager(m.dataDir)
	if len(m2.state.Mods) != 4 {
		t.Errorf("after a restart: %d mods", len(m2.state.Mods))
	}
}

func TestAdoptSilksong(t *testing.T) {
	m := testManager(t, GameSilksong, pkg("ann-Map", "", nil, "2.0.0", "1.4.0"), pkg("bob-Dup", "", nil, "1.0.0"), pkg("cat-Dup", "", nil, "1.0.0"))
	pl := filepath.Join(m.settings.GamePath, "BepInEx", "plugins")
	put(t, filepath.Join(pl, "ann-Map", "Map.dll"), "MZ")
	put(t, filepath.Join(pl, "ann-Map", "manifest.json"), "\ufeff"+`{"name":"Map","version_number":"1.4.0"}`)
	put(t, filepath.Join(m.settings.GamePath, "BepInEx", "patchers", "ann-Map", "P.dll"), "MZ")
	put(t, filepath.Join(pl, "Dup.dll"), "MZ")
	if _, err := m.Adopt([]string{"ann-Map"}); err != nil {
		t.Fatal(err)
	}
	r := m.state.Mods["ann-Map"]
	if r == nil || r.Version != "1.4.0" || len(r.Files) != 3 || len(m.state.Mods) != 1 {
		t.Fatalf("%+v", r)
	}
	if a := m.Adoptables(); len(a) != 1 || a[0].FullName != "" { // two packages are called Dup
		t.Fatalf("%+v", a)
	}
	if err := m.SetEnabled("ann-Map", false, false); err != nil {
		t.Fatal(err)
	}
	if dirExists(filepath.Join(pl, "ann-Map")) || dirExists(filepath.Join(m.settings.GamePath, "BepInEx", "patchers", "ann-Map")) {
		t.Error("files left behind")
	}
}

func TestRollbackAndPin(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		full := "ann-Map"
		p := pkg(full, "Map", nil, "2.0.0", "1.0.0")
		m := testManager(t, game, p)
		zips := map[string][]byte{"1.0.0": mustZip(t, map[string]string{"Map.dll": "one", "old.txt": "gone in two"}), "2.0.0": mustZip(t, map[string]string{"Map.dll": "two"})}
		broken := false
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b := zips[strings.TrimSuffix(filepath.Base(r.URL.Path), ".zip")]
			if broken {
				b = append(append([]byte{}, b[:20]...), bytes.Repeat([]byte{7}, 60)...)
			}
			_, _ = w.Write(b)
		}))
		for i := range p.Versions {
			p.Versions[i].DownloadURL = srv.URL + "/" + p.Versions[i].VersionNumber + ".zip"
		}
		if err := m.Install(full, "1.0.0"); err != nil {
			t.Fatal(game, err)
		}
		live := func(n string) string {
			for _, f := range m.state.Mods[full].Files {
				if strings.HasSuffix(f, "/"+n) {
					return get(m.modFilePath(m.state.Mods[full], f))
				}
			}
			return ""
		}
		if len(m.updates()) != 1 || len(m.previousVersions()) != 0 {
			t.Fatal(game, "before updating", m.previousVersions())
		}
		// a failed update leaves the old version working
		broken = true
		if err := m.UpdateAll(); err == nil || live("Map.dll") != "one" || m.state.Mods[full].Version != "1.0.0" {
			t.Fatal(game, "failed update", err, live("Map.dll"))
		}
		broken = false
		_ = os.RemoveAll(filepath.Join(m.dataDir, "cache"))
		if err := m.UpdateAll(); err != nil || live("Map.dll") != "two" {
			t.Fatal(game, "update", err, live("Map.dll"))
		}
		if v := m.previousVersions()[full]; v != "1.0.0" {
			t.Fatal(game, "previous", v)
		}
		srv.Close() // going back needs no network
		if err := m.Rollback(full); err != nil || live("Map.dll") != "one" || live("old.txt") == "" {
			t.Fatal(game, "rollback", err, live("Map.dll"))
		}
		r := m.state.Mods[full]
		if r.Version != "1.0.0" || !r.Pinned || len(m.updates()) != 0 {
			t.Fatalf("%s %+v updates %v", game, r, m.updates())
		}
		if err := m.SetPinned(full, false); err != nil || len(m.updates()) != 1 {
			t.Fatal(game, "unpin", err)
		}
		if err := m.SetEnabled(full, false, false); err != nil {
			t.Fatal(err)
		}
		if err := m.Rollback(full); err != nil || m.state.Mods[full].Version != "2.0.0" || m.state.Mods[full].Enabled || m.state.Mods[full].Pinned {
			t.Fatalf("%s forward again: %v %+v", game, err, m.state.Mods[full])
		}
		if live("Map.dll") != "two" {
			t.Fatal(game, "disabled files lost")
		}
		if err := m.Uninstall(full, false); err != nil || dirExists(m.previousRoot()) {
			t.Fatal(game, "previous files kept after uninstalling", err)
		}
	}
}

func TestPlaytime(t *testing.T) {
	m := testManager(t, GameSilksong)
	m.profiles = []Profile{{Name: "Story", Game: GameSilksong}, {Name: "Run", Game: GameSilksong}}
	m.setActiveProfileField(GameSilksong, "Story")
	on := false
	run := func(g, d string) bool { return on && g == GameSilksong }
	now := time.Now()
	m.playStep(now, run)
	on = true
	for i := 0; i < 7; i++ {
		now = now.Add(playTick)
		m.playStep(now, run)
	}
	m.setActiveProfileField(GameSilksong, "Run") // switching mid-game doesn't change whose time it is
	now = now.Add(5 * time.Hour)                 // the computer slept
	m.playStep(now, run)
	on = false
	now = now.Add(playTick)
	m.playStep(now, run)
	st, playing := m.Playtime()
	if playing || st["Story"].Seconds != 80 || st["Story"].Sessions != 1 || st["Run"].Seconds != 0 {
		t.Fatalf("%+v %v", st, playing)
	}
	if err := m.RenameProfile("Story", "Tale"); err != nil {
		t.Fatal(err)
	}
	// Loomfly is closed while playing: the game's log says when it ended
	on = true
	m.setActiveProfileField(GameSilksong, "Tale")
	start := time.Now().Add(-3 * time.Hour)
	m.playStep(start, run)
	logf := unityPlayerLog(GameSilksong, m.settings.GamePath)
	if logf == "" {
		return
	}
	put(t, logf, "bye")
	end := start.Add(90 * time.Minute)
	_ = os.Chtimes(logf, end, end)
	m2 := NewManager(m.dataDir)
	on = false
	m2.playStep(time.Now(), run)
	st, _ = m2.Playtime()
	if s := st["Tale"].Seconds; s < 80+5390 || s > 80+5410 || st["Tale"].Sessions != 2 {
		t.Fatalf("after reopening: %+v", st["Tale"])
	}
	if fileExists(m2.sessionFile()) {
		t.Error("session left open")
	}
}

func TestDiagnoseSilksong(t *testing.T) {
	m := testManager(t, GameSilksong, pkg("zed-FsmUtil", "", nil, "1.0"))
	g := m.settings.GamePath
	mod := func(full, dll, body string) {
		rel := "BepInEx/plugins/" + full + "/" + dll
		put(t, filepath.Join(g, filepath.FromSlash(rel)), body)
		_, n, _ := strings.Cut(full, "-")
		m.state.Mods[full] = &ModRecord{FullName: full, Name: n, Files: []string{rel}, Enabled: true, InstalledAt: time.Now().Add(-time.Hour)}
	}
	mod("ann-Compass", "FreeCompass.dll", fakeDLL("1.0.0", "Ann.Compass", "CompassUI"))
	mod("bob-Bars", "x.dll", fakeDLL("1.0.0", "HealthThings", "BarDrawer")+"Shiny Bars")
	mod("cat-Lost", "Lost.dll", fakeDLL("1.0.0", "Lost"))
	mod("dan-Quiet", "Quiet.dll", fakeDLL("1.0.0", "Quiet"))
	mod("eve-NoNs", "NoNs.dll", fakeDLL("1.0.0", "Floaty"))
	put(t, filepath.Join(g, "BepInEx", "LogOutput.log"), strings.ReplaceAll(`[Message:   BepInEx] BepInEx 5.4.23 - Hollow Knight Silksong
[Info   :   BepInEx] Loading [Shiny Bars 1.0.0]
[Error  :   BepInEx] Could not load [Lost 2.1.0] because it has missing dependencies: org.need.this (v1.2.0 or newer)
[Error  :   BepInEx] Error loading [Shiny Bars 1.0.0] : Could not load file or assembly 'FsmUtil, Version=1.0.0.0' or one of its dependencies.
[Warning:     Quiet] this is only a warning
[Error  : Unity Log] NullReferenceException: Object reference not set to an instance of an object
Stack trace:
UnityEngine.Object.Instantiate (UnityEngine.Object o) (at <abc>:0)
Ann.Compass.CompassUI+<Tick>d__4.MoveNext () (at <def>:0)
UnityEngine.SetupCoroutine.InvokeMoveNext (System.Collections.IEnumerator e) (at <abc>:0)

[Error  : Unity Log] NullReferenceException: Object reference not set to an instance of an object
Stack trace:
Ann.Compass.CompassUI.Update () (at <def>:0)
[Error  : Unity Log] NullReferenceException: the game's own
Stack trace:
HeroController.Update () (at <def>:0)
[Error  : Unity Log] ArgumentException: no namespace
Stack trace:
Floaty.Update () (at <def>:0)
`, "\n", "\r\n"))
	d := m.Diagnose()
	got := []string{}
	for _, i := range d.Issues {
		got = append(got, fmt.Sprintf("%s %s %s %d", i.Kind, i.FullName, i.Needs, i.Count))
	}
	if d.Issues[1].NeedsMod != "zed-FsmUtil" || d.Issues[0].NeedsMod != "" {
		t.Errorf("providers: %q %q", d.Issues[0].NeedsMod, d.Issues[1].NeedsMod)
	}
	want := []string{"missing cat-Lost org.need.this 1", "missing bob-Bars FsmUtil 1", "exception ann-Compass  2", "exception eve-NoNs  1"}
	if !reflect.DeepEqual(got, want) || d.Empty || d.Stale {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestDiagnoseHollowKnight(t *testing.T) {
	m := testManager(t, GameHollowKnight)
	d := unityDataDir(GameHollowKnight, m.settings.GamePath)
	if d == "" {
		t.Skip()
	}
	for _, n := range []string{"PaleCourt", "Satchel", "Benchwarp"} {
		rel := "Mods/" + n + "/" + n + ".dll"
		put(t, filepath.Join(hkManagedDir(m.settings.GamePath), rel), fakeDLL("1.0.0", n))
		m.state.Mods["x-"+n] = &ModRecord{FullName: "x-" + n, Name: n, Files: []string{rel}, Enabled: true}
	}
	put(t, filepath.Join(d, "ModLog.txt"), `[INFO]:[API] - Trying to construct mod
[ERROR]:[API] - Failed to load mod PaleCourt : System.IO.FileNotFoundException: Could not load file or assembly 'SFCore, Version=1.0'
  at PaleCourt.Main..ctor () [0x0] in <1>:0
[INFO]:[Satchel] - fine
[ERROR]:[Benchwarp] - Something odd
[ERROR]:[Benchwarp] - Something odd
`)
	put(t, unityPlayerLog(GameHollowKnight, m.settings.GamePath), `NullReferenceException: Object reference not set to an instance of an object
  at Satchel.Core.Run () [0x00000] in <abc>:0
  at HeroController.Update () [0x00000] in <abc>:0

`)
	got := []string{}
	for _, i := range m.Diagnose().Issues {
		got = append(got, fmt.Sprintf("%s %s %s %d", i.Kind, i.FullName, i.Needs, i.Count))
	}
	want := []string{"missing x-PaleCourt SFCore 1", "exception x-Satchel  1", "error x-Benchwarp  2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestBisect(t *testing.T) {
	for bad := 0; bad < 9; bad++ {
		m := testManager(t, GameSilksong)
		m.profiles = []Profile{{Name: "Story", Game: GameSilksong}}
		add := func(n string, on, local bool, deps ...string) {
			rel := "BepInEx/plugins/" + n + "/m.dll"
			r := &ModRecord{FullName: n, Name: n, Files: []string{rel}, Enabled: on, Local: local, Dependencies: deps}
			put(t, m.modFilePath(r, rel), n)
			m.state.Mods[n] = r
		}
		add("lib-Core", true, false)
		for i := 0; i < 9; i++ {
			add(fmt.Sprintf("a-M%d", i), true, i == 4, "lib-Core-1.0.0")
		}
		add("z-Off", false, false)
		m.setActiveProfileField(GameSilksong, "Story")
		m.syncActiveProfile()
		before := append([]string{}, m.profiles[0].Mods...)
		culprit := fmt.Sprintf("a-M%d", bad)
		if err := m.StartBisect(); err != nil {
			t.Fatal(err)
		}
		steps := 0
		for m.Bisect().Culprit == "" {
			if steps++; steps > 5 {
				t.Fatal("too many steps")
			}
			if !m.state.Mods["lib-Core"].Enabled || m.state.Mods["z-Off"].Enabled {
				t.Fatal("wrong set while testing")
			}
			m = NewManager(m.dataDir) // it survives closing Loomfly
			if err := m.AnswerBisect(m.state.Mods[culprit].Enabled); err != nil {
				t.Fatal(err)
			}
		}
		if m.Bisect().Culprit != culprit {
			t.Fatalf("blamed %s instead of %s", m.Bisect().Culprit, culprit)
		}
		if err := m.StopBisect(culprit); err != nil {
			t.Fatal(err)
		}
		on := []string{}
		for k, r := range m.state.Mods {
			if r.Enabled {
				on = append(on, k)
			}
		}
		sort.Strings(on)
		if len(on) != 9 || contains(on, culprit) || contains(on, "z-Off") || m.Bisect() != nil {
			t.Fatalf("after: %v", on)
		}
		if m.settings.ActiveProfile != "Story" || len(m.profiles[0].Mods) != len(before)-1 && bad != 4 {
			t.Fatalf("profile: %q %v", m.settings.ActiveProfile, m.profiles[0].Mods)
		}
	}
}

func TestAppUpdate(t *testing.T) {
	m := testManager(t, GameSilksong)
	tag, calls := "v9.1.0", 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprintf(w, `{"tag_name":%q,"html_url":"https://evil.example/x","body":"notes"}`, tag)
	}))
	defer srv.Close()
	t.Setenv("LOOMFLY_RELEASES", srv.URL)
	defer func(v string) { appVersion = v }(appVersion)
	appVersion = "2.3.0"
	r, err := m.AppUpdate(false)
	if err != nil || !r.Available || r.Version != "9.1.0" || r.URL != releasesPage {
		t.Fatalf("%+v %v", r, err)
	}
	_, _ = m.AppUpdate(false)
	if calls != 1 {
		t.Error("asked again too soon")
	}
	for v, want := range map[string]bool{"v2.3.0": false, "v2.2.9": false, "v2.10.0": true} {
		tag = v
		if r, _ := m.AppUpdate(true); r.Available != want {
			t.Errorf("%s: %v", v, r.Available)
		}
	}
	appVersion = "dev"
	if r, _ := m.AppUpdate(true); r.Available {
		t.Error("development builds don't announce updates")
	}
}

func TestPlayArg(t *testing.T) {
	m := testManager(t, GameSilksong)
	if a := parsePlayArg([]string{"--play", "hollowknight/Boss / rush"}); !m.requestPlay(a) {
		t.Fatal(a)
	}
	if r := m.takePlayRequest(); r == nil || r.Game != GameHollowKnight || r.Profile != "Boss / rush" || m.takePlayRequest() != nil {
		t.Fatalf("%+v", r)
	}
	if m.requestPlay("other/x") || m.requestPlay("") {
		t.Error("accepted an unknown game")
	}
	if runtime.GOOS == "linux" {
		_ = os.MkdirAll(filepath.Join(os.Getenv("HOME"), "Desktop"), 0o755)
		m.profiles = []Profile{{Name: `50% "x"/y`, Game: GameSilksong}}
		p, err := m.CreateShortcut(`50% "x"/y`)
		if err != nil || !strings.Contains(get(p), `--play "silksong/50%% \\"x\\"/y"`) {
			t.Errorf("%v %s\n%s", err, p, get(p))
		}
	}
}

func mustZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for n, s := range files {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(s))
	}
	_ = zw.Close()
	return b.Bytes()
}

// Silksong's loader often can't copy Unity's errors ("Unable to start Unity log writer"): they are only in Player.log,
// and one mod that says something in the loader's log can't hide them.
func TestDiagnoseReadsBothLogs(t *testing.T) {
	m := testManager(t, GameSilksong)
	g := m.settings.GamePath
	for full, spaces := range map[string][]string{"ann-Compass": {"Ann.Compass", "CompassUI"}, "bob-Bars": {"HealthThings", "BarDrawer"}} {
		_, n, _ := strings.Cut(full, "-")
		rel := "BepInEx/plugins/" + full + "/" + n + ".dll"
		put(t, filepath.Join(g, filepath.FromSlash(rel)), fakeDLL("1.0.0", spaces...))
		m.state.Mods[full] = &ModRecord{FullName: full, Name: n, Files: []string{rel}, Enabled: true, InstalledAt: time.Now().Add(-time.Hour)}
	}
	loader := "[Error  :   BepInEx] Unable to start Unity log writer\n[Error  :      Bars] can't draw\n"
	unity := "start\n[Error  :      Bars] can't draw\nNullReferenceException: gone\n  at Ann.Compass.CompassUI.Update () [0x0] in <a>:0 \n\nNullReferenceException: gone\n  at Ann.Compass.CompassUI.Update () [0x0] in <a>:0 \n\n"
	see := func() (out []string) {
		for _, i := range m.Diagnose().Issues {
			out = append(out, fmt.Sprintf("%s %s %d", i.Kind, i.FullName, i.Count))
		}
		return
	}
	put(t, filepath.Join(g, "BepInEx", "LogOutput.log"), loader)
	put(t, unityPlayerLog(GameSilksong, g), unity)
	if got := strings.Join(see(), ", "); got != "exception ann-Compass 2, error bob-Bars 1" {
		t.Error(got)
	}
	// when the loader does copy them, they aren't counted twice
	put(t, filepath.Join(g, "BepInEx", "LogOutput.log"), loader+"[Error  : Unity Log] NullReferenceException: gone\nStack trace:\nAnn.Compass.CompassUI.Update () (at <a>:0)\n")
	if got := strings.Join(see(), ", "); got != "exception ann-Compass 1, error bob-Bars 1" {
		t.Error(got)
	}
}
