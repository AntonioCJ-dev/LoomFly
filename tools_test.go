package main

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const cfgSample = `## Settings file was created by plugin Free Compass v1.0.0
## Plugin GUID: ann.compass

[General]

## Opens the compass
# Setting type: KeyboardShortcut
# Default value: F5
Open = F5 + LeftControl

# Setting type: KeyCode
# Default value: F6
# Acceptable values: None, Backspace, Tab, F6
Hide = F6

# Setting type: String
# Default value:
Name = F7

[Other]

# Setting type: KeyCode
# Default value: None
Hide = None

# Setting type: KeyChord
# Default value: None
Own = Ctrl+Shift+4
`

func TestKeys(t *testing.T) {
	m := testManager(t, GameSilksong)
	g := m.settings.GamePath
	mod := func(full, name string, on bool) {
		rel := "BepInEx/plugins/" + full + "/" + name + ".dll"
		r := &ModRecord{FullName: full, Name: name, Files: []string{rel}, Enabled: on}
		put(t, m.modFilePath(r, rel), fakeDLL("1.0.0", name))
		m.state.Mods[full] = r
	}
	mod("ann-FreeCompass", "FreeCompass", true)
	mod("bob-Bars", "Bars", true)
	mod("cat-Off", "Off", false)
	conf := filepath.Join(g, "BepInEx", "config")
	put(t, filepath.Join(conf, "ann.compass.cfg"), strings.ReplaceAll(cfgSample, "\n", "\r\n"))
	other := func(name string) string {
		return "## Settings file was created by plugin " + name + " v2.0\n## Plugin GUID: x." + strings.ToLower(name) + "\n\n[K]\n\n# Setting type: KeyboardShortcut\nToggle = F6\n\n# Setting type: KeyboardShortcut\nOpen = F5\n"
	}
	put(t, filepath.Join(conf, "x.bars.cfg"), other("Bars"))
	put(t, filepath.Join(conf, "x.off.cfg"), other("Off"))
	put(t, filepath.Join(conf, "x.gone.cfg"), other("Uninstalled"))
	list := func() (out []string) {
		for _, k := range m.Keys() {
			out = append(out, k.FullName+" "+k.Section+"/"+k.Name+" "+strings.Join(k.Keys, "+")+" "+strings.Join(k.Clash, ","))
		}
		return
	}
	want := []string{"ann-FreeCompass General/Open F5+LeftControl ", "ann-FreeCompass General/Hide F6 Bars", "ann-FreeCompass Other/Hide  ", "ann-FreeCompass Other/Own Alpha4+LeftControl+LeftShift ", "bob-Bars K/Toggle F6 FreeCompass", "bob-Bars K/Open F5 "}
	if got := list(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
	if err := m.SetKey("ann.compass.cfg", "Other", "Hide", "F9 + LeftShift"); err != nil {
		t.Fatal(err)
	}
	if err := m.SetKey("ann.compass.cfg", "General", "Open", ""); err != nil {
		t.Fatal(err)
	}
	exp := strings.Replace(strings.Replace(cfgSample, "Hide = None", "Hide = F9", 1), "Open = F5 + LeftControl", "Open = ", 1)
	if got := get(filepath.Join(conf, "ann.compass.cfg")); got != strings.ReplaceAll(exp, "\n", "\r\n") {
		t.Errorf("the rest of the file changed: %q", got)
	}
	for _, bad := range [][3]string{{"ann.compass.cfg", "General", "Name=\nEvil"}, {"../../x.cfg", "K", "F1"}, {"ann.compass.cfg", "Nope", "F1"}} {
		if m.SetKey(bad[0], bad[1], "Open", bad[2]) == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestKeysHollowKnight(t *testing.T) {
	got := []string{}
	for _, k := range jsonKeys([]byte("\ufeff" + `{"monkey":"business","Speed":282,"Keybinds":{"Open":"F1","Label":"hello"},"binds":{"Toggle All UI":282,"Off":0},"DashKey":"LeftShift","KeyCount":97}`)) {
		got = append(got, k.Section+"/"+k.Name+" "+strings.Join(k.Keys, "+"))
	}
	if want := []string{"/DashKey LeftShift", "Keybinds/Open F1", "binds/Toggle All UI F1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestReport(t *testing.T) {
	a, b := pkg("ann-Old", "", nil, "1.0"), pkg("bob-New", "", nil, "2.0", "1.0")
	a.Versions[0].DateCreated = "2026-10-01T00:00:00Z"
	b.Versions[0].DateCreated = "2026-12-11T09:00:00.123Z"
	b.Versions[1].DateCreated = "2026-01-01T00:00:00Z"
	m := testManager(t, GameSilksong, a, b)
	if err := m.cat.loadPackages([]*TSPackage{a, b}, time.Now()); err != nil {
		t.Fatal(err)
	}
	g := m.settings.GamePath
	for n, v := range map[string]string{"ann-Old": "1.0", "bob-New": b.Versions[0].VersionNumber} {
		rel := "BepInEx/plugins/" + n + "/" + n[4:] + ".dll"
		put(t, filepath.Join(g, filepath.FromSlash(rel)), fakeDLL("1.0.0", n[4:]))
		m.state.Mods[n] = &ModRecord{FullName: n, Name: n[4:], Version: v, Files: []string{rel}, Enabled: true}
	}
	if got := m.BeforeMilestone(); !reflect.DeepEqual(got, []string{"ann-Old"}) {
		t.Fatalf("before: %q", got)
	}
	put(t, filepath.Join(filepath.Dir(hkManagedDir(g)), "globalgamemanagers"), "\x00\x05\x00\x001.1.33502\x002020.3.14f1\x00")
	put(t, filepath.Join(g, "BepInEx", "LogOutput.log"), "[Message:   BepInEx] BepInEx 5.4.23.4 - Hollow Knight Silksong (1/2/2026)\r\n[Error  :       Old] IOException: C:\\Users\\Jane Doe\\AppData\\x\r\nOld.Main.Go () (at /home/jane/src/Old.cs:3)\r\n")
	m.state.Loader = &LoaderRecord{External: true, Version: "instalado externamente"}
	r := m.Report()
	for _, s := range []string{"1.1.33502", "BepInEx: 5.4.23.4 (installed outside Loomfly)", "ann-Old 1.0 *", "bob-New", "ann-Old 1.0: threw an exception", `C:\Users\…\AppData`, "/home/…/src", "Sea of Sorrow"} {
		if !strings.Contains(r, s) {
			t.Errorf("missing %q in\n%s", s, r)
		}
	}
	if strings.Contains(strings.ToLower(r), "jane") {
		t.Errorf("says who it is:\n%s", r)
	}
}

func TestGameVersionHollowKnight(t *testing.T) {
	m := testManager(t, GameHollowKnight)
	put(t, filepath.Join(hkManagedDir(m.settings.GamePath), "Assembly-CSharp.dll"), "MZ\x00"+utf16le("v1.2 1.5.78.11833")+"\x00\x00")
	if v := gameVersion(GameHollowKnight, m.settings.GamePath); v != "1.5.78.11833" {
		t.Errorf("%q", v)
	}
}

func TestArgs(t *testing.T) {
	if got := splitArgs(`  -a "two words" -b="x y" "" `); !reflect.DeepEqual(got, []string{"-a", "two words", "-b=x y", ""}) {
		t.Fatalf("%q", got)
	}
	m := testManager(t, GameSilksong)
	n, _ := m.CreateProfile("A", true)
	if m.SetProfileArgs(n, `-a "b`) == nil || m.SetProfileArgs(n, "-popupwindow\n -x") != nil {
		t.Fatal("args")
	}
	if len(m.launchArgs()) != 0 {
		t.Error("options of a profile that is not in use")
	}
	m.setActiveProfileField(GameSilksong, n)
	if got := m.launchArgs(); !reflect.DeepEqual(got, []string{"-popupwindow", "-x"}) {
		t.Errorf("%q", got)
	}
}

func TestDuplicateProfile(t *testing.T) {
	m, save, play := spaceTest(t, GameSilksong)
	play("user1.dat", "main")
	cfg := filepath.Join(m.configDir(), "a.cfg")
	put(t, cfg, "usual")
	_, _ = m.CreateProfile("Boss", false)
	_, _ = m.CreateProfile("Last", false)
	_ = m.SetProfileArgs("Boss", "-x")
	own(t, m, "Boss", spaceSaves, true, false)
	own(t, m, "Boss", spaceConfig, true, false)
	use(t, m, "Boss")
	play("user1.dat", "boss")
	put(t, cfg, "boss")
	playing(t, m, false)
	n, err := m.DuplicateProfile("Boss", "Boss")
	if err != nil || n != "Boss (2)" {
		t.Fatal(n, err)
	}
	if p := m.Profiles()[1]; p.Name != n || p.ID == m.Profiles()[0].ID || !p.OwnSaves || !p.OwnConfig || p.Args != "-x" {
		t.Fatalf("%+v", p)
	}
	put(t, cfg, "boss changed")
	use(t, m, n)
	if save("user1.dat") != "boss" || get(cfg) != "boss" {
		t.Errorf("copy: %q %q", save("user1.dat"), get(cfg))
	}
	play("user1.dat", "copy")
	use(t, m, "Boss")
	if save("user1.dat") != "boss" || get(cfg) != "boss changed" {
		t.Errorf("original: %q %q", save("user1.dat"), get(cfg))
	}
	use(t, m, "")
	if save("user1.dat") != "main" || get(cfg) != "usual" {
		t.Error("the usual ones changed")
	}
	m.running = func() bool { return true }
	if _, err := m.DuplicateProfile("Boss", "x"); err == nil {
		t.Error("copied with the game open")
	}
	if len(m.Profiles()) != 3 {
		t.Error("left a half copy")
	}
}

func TestScreenPrefs(t *testing.T) {
	r, w := readScreenPrefs, writeScreenPrefs
	defer func() { readScreenPrefs, writeScreenPrefs = r, w }()
	now := map[string]uint32{"Screenmanager Fullscreen mode": 1}
	readScreenPrefs = func(string) map[string]uint32 {
		c := map[string]uint32{}
		for k, v := range now {
			c[k] = v
		}
		return c
	}
	writeScreenPrefs = func(_ string, v map[string]uint32) error { now = v; return nil }
	mode := func() uint32 { return now["Screenmanager Fullscreen mode"] }
	window := func() { now = map[string]uint32{"Screenmanager Fullscreen mode": 3} }
	m := testManager(t, GameSilksong)
	open := false
	watch := func() { watchScreen(m.dataDir, func(string) bool { return open }) }
	m.keepScreen([]string{"-screen-fullscreen", "0"})
	watch() // the game takes a while to open
	open = true
	watch()
	window()
	open = false
	watch()
	if mode() != 1 {
		t.Fatal("the window stayed")
	}
	window() // chosen by the user in the game
	watch()
	if mode() != 3 {
		t.Fatal("changed what the user chose")
	}
	now = map[string]uint32{"Screenmanager Fullscreen mode": 1}
	m.keepScreen([]string{"-popupwindow"})
	window() // Loomfly was closed meanwhile
	m.keepScreen([]string{"-force-vulkan"})
	if mode() != 1 || fileExists(screenPrefsFile(m.dataDir, GameSilksong)) {
		t.Fatal("not put back before the next game")
	}
}
