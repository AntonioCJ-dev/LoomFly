package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", filepath.FromSlash(p)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAboutDLL(t *testing.T) {
	a := aboutDLL([]byte(fixture(t, "dev/LanternTools.dll")), false)
	if a.Name != "Lantern Tools" || a.GUID != "org.example.lantern" || a.Version != "1.4.0" || !a.Loads || len(a.Needs) != 1 || a.Needs[0] != "org.other.lib" {
		t.Errorf("%+v", a)
	}
	if !a.spaces["Lantern"] || a.spaces["Microsoft"] {
		t.Errorf("%v", a.spaces)
	}
	a = aboutDLL([]byte(fixture(t, "dev/MothKnight.dll")), true)
	if a.Name != "MothKnight" || a.Version != "2.3.0.0" || !a.Loads {
		t.Errorf("%+v", a)
	}
	if a = aboutDLL([]byte(fixture(t, "dev/MothKnight.dll")), false); a.Loads {
		t.Error("it isn't a plugin of BepInEx")
	}
	if a = aboutDLL([]byte("MZ half written"), false); a.Loads || !a.Bad {
		t.Errorf("%+v", a)
	}
}

// project is a C# project whose build has left what they usually leave.
func project(t *testing.T) (dir, dll string) {
	dir = t.TempDir()
	put(t, filepath.Join(dir, "Lantern.csproj"), "<Project><PropertyGroup><AssemblyName>LanternTools</AssemblyName></PropertyGroup></Project>")
	out := filepath.Join(dir, "bin", "Debug", "netstandard2.1")
	dll = filepath.Join(out, "LanternTools.dll")
	put(t, dll, fixture(t, "dev/LanternTools.dll"))
	put(t, filepath.Join(out, "LanternTools.pdb"), "symbols")
	put(t, filepath.Join(out, "LanternTools.deps.json"), "x")
	put(t, filepath.Join(out, "Assembly-CSharp.dll"), "the game's")
	put(t, filepath.Join(out, "BepInEx.dll"), "the loader's")
	put(t, filepath.Join(out, "OtherLib.dll"), "of another mod")
	put(t, filepath.Join(out, "MyHelper.dll"), "mine")
	put(t, filepath.Join(out, "assets", "lamp.png"), "picture")
	return
}

func TestFindBuild(t *testing.T) {
	dir, dll := project(t)
	for _, p := range []string{dir, filepath.Join(dir, "Lantern.csproj"), dll, `"` + dll + `"`} {
		if got, err := findBuild(p); err != nil || got != dll {
			t.Errorf("%s: %s %v", p, got, err)
		}
	}
	release := filepath.Join(dir, "bin", "Release", "LanternTools.dll") // the last one built is the one being tried
	put(t, release, "x")
	later := time.Now().Add(time.Hour)
	_ = os.Chtimes(release, later, later)
	if got, _ := findBuild(dir); got != release {
		t.Error(got)
	}
	empty := t.TempDir()
	put(t, filepath.Join(empty, "A.csproj"), "<Project/>")
	for _, p := range []string{empty, "", filepath.Join(empty, "no.dll"), filepath.Join(dll, "..", "LanternTools.pdb")} {
		if got, err := findBuild(p); err == nil {
			t.Errorf("%q gave %s", p, got)
		}
	}
}

func devGame(t *testing.T) (m *Manager, dir, dll, there string) {
	m = testManager(t, GameSilksong)
	m.settings.DevTools = true
	open := false
	m.running = func() bool { return open }
	g := m.settings.GamePath
	put(t, filepath.Join(managedDir(GameSilksong, g), "Assembly-CSharp.dll"), "the game's")
	put(t, filepath.Join(g, "BepInEx", "core", "BepInEx.dll"), "the loader's")
	put(t, filepath.Join(g, "BepInEx", "plugins", "o-Other", "OtherLib.dll"), "lib")
	m.state.Mods["o-Other"] = &ModRecord{FullName: "o-Other", Name: "Other", Owner: "o", Version: "1.0.0", Enabled: true, Files: []string{"BepInEx/plugins/o-Other/OtherLib.dll"}}
	dir, dll = project(t)
	return m, dir, dll, filepath.Join(g, "BepInEx", "plugins", "Local-LanternTools")
}

func TestDevLinkCopiesWhatIsYours(t *testing.T) {
	m, dir, _, there := devGame(t)
	if err := m.DevLink(dir); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string]string{"LanternTools.pdb": "symbols", "MyHelper.dll": "mine", "assets/lamp.png": "picture"} {
		if get(filepath.Join(there, filepath.FromSlash(f))) != want {
			t.Errorf("%s isn't there", f)
		}
	}
	for _, f := range []string{"Assembly-CSharp.dll", "BepInEx.dll", "OtherLib.dll", "LanternTools.deps.json"} {
		if fileExists(filepath.Join(there, f)) {
			t.Errorf("%s would be loaded twice", f)
		}
	}
	r := m.state.Mods["Local-LanternTools"]
	if r == nil || !r.Local || !r.Enabled || r.Version != "1.4.0" {
		t.Fatalf("%+v", r)
	}
	d := m.DevMods()
	if len(d) != 1 || d[0].Name != "Lantern Tools" || len(d[0].Missing) != 1 || d[0].Missing[0].ID != "org.other.lib" || d[0].Waiting {
		t.Errorf("%+v", d)
	}
	if err := m.DevLink(dir); err == nil {
		t.Error("linked twice")
	}
	if err := m.DevUnlink("LanternTools"); err != nil {
		t.Fatal(err)
	}
	if dirExists(there) || m.state.Mods["Local-LanternTools"] != nil || len(m.DevMods()) != 0 || !fileExists(filepath.Join(dir, "Lantern.csproj")) {
		t.Error("the copy stays, or the project was touched")
	}
}

func TestDevFollowsEachBuild(t *testing.T) {
	m, dir, dll, there := devGame(t)
	if err := m.DevLink(dir); err != nil {
		t.Fatal(err)
	}
	copied := filepath.Join(there, "LanternTools.dll")
	build := func(s string, at time.Duration) {
		put(t, dll, s)
		when := time.Now().Add(at)
		_ = os.Chtimes(dll, when, when)
	}
	good := fixture(t, "dev/LanternTools.dll")
	build(good+"2", time.Minute)
	m.devStep() // seen: it may still be being written
	if get(copied) != good {
		t.Error("copied before it was finished")
	}
	m.devStep()
	if get(copied) != good+"2" {
		t.Error("the new build isn't in the game")
	}
	// with the game open it waits
	open := true
	m.running = func() bool { return open }
	build(good+"3", 2*time.Minute)
	m.devStep()
	m.devStep()
	if get(copied) != good+"2" || !m.DevMods()[0].Waiting {
		t.Error("changed with the game open, or it isn't said")
	}
	open = false
	m.devStep()
	if get(copied) != good+"3" || m.DevMods()[0].Waiting {
		t.Error("not copied once closed")
	}
	// a file that was taken away from the build goes too
	_ = os.Remove(filepath.Join(filepath.Dir(dll), "MyHelper.dll"))
	build(good+"4", 3*time.Minute)
	m.devStep()
	m.devStep()
	if fileExists(filepath.Join(there, "MyHelper.dll")) || get(copied) != good+"4" || get(filepath.Join(there, "assets", "lamp.png")) == "" {
		t.Error("what isn't built any more is still in the game")
	}
	// a broken build doesn't replace the one that works
	build("half", 4*time.Minute)
	m.devStep()
	m.devStep()
	if get(copied) != good+"4" || !m.DevMods()[0].Bad {
		t.Error("a broken file was copied")
	}
}

func TestDevSaysWhatIsInTheWay(t *testing.T) {
	m, dir, _, _ := devGame(t)
	put(t, filepath.Join(m.settings.GamePath, "BepInEx", "plugins", "me-Lantern", "LanternTools.dll"), "published")
	m.state.Mods["me-Lantern"] = &ModRecord{FullName: "me-Lantern", Name: "Lantern", Owner: "me", Version: "1.3.0", Enabled: true, Files: []string{"BepInEx/plugins/me-Lantern/LanternTools.dll"}}
	if err := m.DevLink(dir); err != nil {
		t.Fatal(err)
	}
	if d := m.DevMods(); d[0].Clash != "me-Lantern" {
		t.Errorf("%+v", d[0])
	}
}

func TestDevLog(t *testing.T) {
	m, dir, _, _ := devGame(t)
	if err := m.DevLink(dir); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(m.settings.GamePath, "BepInEx", "LogOutput.log"), strings.ReplaceAll(`[Message:   BepInEx] BepInEx 5.4.23 - Game
[Info   :   BepInEx] Loading [Other 1.0.0]
[Info   :   BepInEx] Loading [Lantern Tools 1.4.0]
[Info   :Lantern Tools] lit
second line of the same
[Info   :     Other] not mine
[Error  : Unity Log] NullReferenceException: Object reference not set
Stack trace:
Lantern.Tools.Plugin.Update () (at x:0)
[Error  : Unity Log] NullReferenceException: Object reference not set
Stack trace:
Other.Thing.Update () (at x:0)
[Warning:Lantern Tools] low
`, "\n", "\r\n"))
	l := m.DevLog("LanternTools")
	got := []string{}
	for _, e := range l.Lines {
		got = append(got, e.Level+"|"+strings.ReplaceAll(e.Text, "\n", "/"))
	}
	want := "Info|Loading [Lantern Tools 1.4.0]\nInfo|lit/second line of the same\nError|NullReferenceException: Object reference not set/Stack trace:/Lantern.Tools.Plugin.Update () (at x:0)\nWarning|low"
	if strings.Join(got, "\n") != want {
		t.Errorf("%s", strings.Join(got, "\n"))
	}
}

func TestDevLogHollowKnight(t *testing.T) {
	a := aboutDLL([]byte(fixture(t, "dev/MothKnight.dll")), true)
	l := ownLines("[INFO]:[API] - Loading\n[INFO]:[MothKnight] - fly\n[ERROR]:[Other] - no\n[ERROR]:[API] - System.Exception: x\n  at MothKnight.MothKnight.Go () [0x0]\n[INFO]:[API] - end", a, true)
	if len(l) != 2 || l[0].Text != "fly" || l[1].Level != "Error" {
		t.Errorf("%+v", l)
	}
}

// A DLL that is loose among other things: only it is copied.
func TestDevLooseDLL(t *testing.T) {
	m := testManager(t, GameHollowKnight)
	m.running = func() bool { return false }
	dir := t.TempDir()
	dll := filepath.Join(dir, "MothKnight.dll")
	put(t, dll, fixture(t, "dev/MothKnight.dll"))
	put(t, filepath.Join(dir, "MothKnight.pdb"), "symbols")
	put(t, filepath.Join(dir, "holidays.png"), "private")
	put(t, filepath.Join(dir, "Unrelated.dll"), "x")
	if err := m.DevLink(dll); err != nil {
		t.Fatal(err)
	}
	r := m.state.Mods["Local-MothKnight"]
	if strings.Join(r.Files, " ") != "Mods/MothKnight/MothKnight.dll Mods/MothKnight/MothKnight.pdb" {
		t.Error(r.Files)
	}
	d := m.DevMods()[0]
	if d.Name != "MothKnight" || !d.Loads || len(d.Missing) != 0 {
		t.Errorf("%+v", d)
	}
	// trying it turns it on
	if err := m.SetEnabled("Local-MothKnight", false, false); err != nil {
		t.Fatal(err)
	}
	put(t, dll, fixture(t, "dev/MothKnight.dll")+"2")
	if err := m.DevSync("MothKnight"); err != nil {
		t.Fatal(err)
	}
	if p := filepath.Join(hkModsDir(m.settings.GamePath), "MothKnight", "MothKnight.dll"); !strings.HasSuffix(get(p), "2") || !m.state.Mods["Local-MothKnight"].Enabled {
		t.Error("not there, or off")
	}
}

func TestDevNotFromTheGame(t *testing.T) {
	m, _, _, _ := devGame(t)
	p := filepath.Join(m.settings.GamePath, "BepInEx", "plugins", "mine", "LanternTools.dll")
	put(t, p, fixture(t, "dev/LanternTools.dll"))
	if err := m.DevLink(p); err == nil || !fileExists(p) {
		t.Error("a mod would be copied over itself")
	}
}

func TestDevExceptionOnlyInUnitysLog(t *testing.T) {
	a := aboutDLL([]byte(fixture(t, "dev/LanternTools.dll")), false)
	l := ownExceptions("start\nNullReferenceException: gone\n  at Lantern.Tools.Plugin.Update () [0x0] in <a>:0 \n\nNullReferenceException: gone\n  at Lantern.Tools.Plugin.Update () [0x0] in <a>:0 \n\nArgumentException: b\n  at HeroController.Start () [0x0]\n\n", a)
	if len(l) != 1 || l[0].Count != 2 || l[0].Level != "Error" {
		t.Errorf("%+v", l)
	}
}

// As the Modding API writes it: every line of an exception is marked.
const hkBroken = "[INFO]:[MothKnight] - Initializing\n[WARN]:[MothKnight] - dark\n[ERROR]:[API] - Failed to load Mod `Moth Knight`\n" +
	"[ERROR]:[API] - System.NullReferenceException: Object reference not set\n[ERROR]:[API] -   at MothKnight.MothKnight.Initialize () [0x0003a] in <a>:0 \n" +
	"[ERROR]:[API] -   at Modding.ModLoader.LoadMod () [0x00022] in <b>:0 \n[ERROR]:[API] - Failed to load Mod `Other`\n[INFO]:[API] - Finished\n"

func TestExceptionsOfTheModdingAPI(t *testing.T) {
	a := aboutDLL([]byte(fixture(t, "dev/MothKnight.dll")), true)
	l := ownLines(hkBroken, a, true)
	if len(l) != 3 || l[2].Level != "Error" || !strings.HasPrefix(l[2].Text, "Failed to load Mod `Moth Knight`\nSystem.Null") || !strings.HasSuffix(l[2].Text, "<b>:0") {
		t.Errorf("%+v", l)
	}
	m := testManager(t, GameHollowKnight)
	r := &ModRecord{FullName: "Lib", Name: "Lib", Enabled: true, Files: []string{"Mods/Lib/MothKnight.dll"}}
	put(t, m.modFilePath(r, r.Files[0]), fixture(t, "dev/MothKnight.dll"))
	m.state.Mods["Lib"] = r
	_, p := m.ReadLog("bepinex", 10)
	put(t, p, hkBroken)
	if d := m.Diagnose(); len(d.Issues) != 1 || d.Issues[0].FullName != "Lib" || !strings.Contains(d.Issues[0].Sample, "Initialize") {
		t.Errorf("%+v", d.Issues)
	}
}
