package main

import (
	"context"
	"encoding/xml"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestNewModFiles(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		m := testManager(t, game)
		m.running = func() bool { return false }
		g := m.settings.GamePath
		for _, k := range m.ModKinds() {
			dir := t.TempDir()
			p, err := m.NewMod(newMod{Kind: k, Name: `Más vida "2" & <b>`, Author: "Ana Ruiz", Text: "Más & <mejor>", Folder: dir})
			if err != nil {
				t.Fatal(game, k, err)
			}
			at := filepath.Join(dir, "MasVida2B")
			if p != filepath.Join(at, "MasVida2B.csproj") {
				t.Error(p)
			}
			for _, f := range []string{"MasVida2B.csproj", "MasVida2B.cs", "Game.props", ".gitignore", "README.md"} {
				b := get(filepath.Join(at, f))
				if b == "" || regexp.MustCompile(`__[A-Z]+__`).MatchString(b) {
					t.Errorf("%s %s %s: %.200s", game, k, f, b)
				}
			}
			for _, f := range []string{"MasVida2B.csproj", "Game.props"} {
				if err := xml.Unmarshal([]byte(get(filepath.Join(at, f))), new(struct{})); err != nil {
					t.Error(f, err)
				}
			}
			code := get(filepath.Join(at, "MasVida2B.cs"))
			if !strings.Contains(code, `"Más vida \"2\" & <b>"`) || game == GameSilksong && !strings.Contains(code, `"anaruiz.masvida2b"`) {
				t.Error(code)
			}
			if !strings.Contains(get(filepath.Join(at, "Game.props")), filepath.Base(g)) {
				t.Error("it doesn't say where the game is")
			}
			// it is followed from the start, before there is a build
			if d := m.DevMods(); len(d) != 1 || d[0].ID != "MasVida2B" || d[0].DLL != "" || d[0].Installed || !d[0].Project {
				t.Errorf("%+v", d)
			}
			if _, err := m.NewMod(newMod{Kind: k, Name: "Mas vida 2 b", Folder: dir}); err == nil {
				t.Error("over another project")
			}
			must(t, m.DevUnlink("MasVida2B"))
			if !fileExists(p) {
				t.Error("unlinking took the project")
			}
		}
	}
}

func TestNewModRefuses(t *testing.T) {
	m := testManager(t, GameSilksong)
	m.running = func() bool { return false }
	dir := t.TempDir()
	for _, n := range []newMod{
		{Kind: "blank", Name: "  ", Folder: dir}, {Kind: "blank", Name: "模组", Folder: dir}, {Kind: "../x", Name: "A mod", Folder: dir},
		{Kind: "blank", Name: "A mod", Folder: ""}, {Kind: "blank", Name: "A mod", Folder: "relative"}, {Kind: "blank", Name: "A mod", Folder: m.settings.GamePath},
	} {
		if p, err := m.NewMod(n); err == nil {
			t.Errorf("%+v made %s", n, p)
		}
	}
}

func TestIdentifiers(t *testing.T) {
	for in, want := range map[string]string{"my first mod": "MyFirstMod", "Más vida": "MasVida", "3 lamps": "Mod3Lamps", "HP-bar_2": "HPBar2", "string": "StringMod", "Mod": "ModMod", "ñandú": "Nandu", "模组": ""} {
		if got := modIdentifier(in); got != want {
			t.Errorf("%q: %q, not %q", in, got, want)
		}
	}
}

func TestBuildErrors(t *testing.T) {
	out := "  Determining projects to restore...\r\n/home/ana/M/Plugin.cs(12,9): error CS0103: The name 'x' does not exist [/home/ana/M/M.csproj]\r\n/home/ana/M/Plugin.cs(12,9): error CS0103: The name 'x' does not exist [/home/ana/M/M.csproj]\r\n" +
		`C:\M\Other.cs(3,1): warning CS0168: never used [C:\M\M.csproj]` + "\r\n/usr/share/x.targets(5,5): error NETSDK1045: too old [/home/ana/M/M.csproj]\r\nMSBUILD : error MSB1009: Project file does not exist.\r\n"
	l := buildErrors(out)
	if len(l) != 3 || l[0].File != "Plugin.cs" || l[0].Line != 12 || l[0].Code != "CS0103" || l[0].Text != "The name 'x' does not exist" || l[1].Code != "NETSDK1045" || l[2].Code != "MSB1009" {
		t.Errorf("%+v", l)
	}
}

func TestDevBuildGetsIntoTheGame(t *testing.T) {
	m := testManager(t, GameSilksong)
	m.settings.DevTools = true
	m.running = func() bool { return false }
	p, err := m.NewMod(newMod{Kind: "blank", Name: "Lantern Tools", Folder: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	m.compile = func(_ context.Context, dir string) (string, error) {
		if dir != filepath.Dir(p) {
			t.Error(dir)
		}
		put(t, filepath.Join(dir, "bin", "Debug", "netstandard2.1", "LanternTools.dll"), fixture(t, "dev/LanternTools.dll"))
		return "", nil
	}
	r, err := m.DevBuild("LanternTools")
	if err != nil || !r.OK || len(r.Errors) > 0 {
		t.Fatalf("%+v %v", r, err)
	}
	if d := m.DevMods()[0]; !d.Installed || !d.Enabled || d.DLL == "" {
		t.Errorf("%+v", d)
	}
	m.compile = func(context.Context, string) (string, error) {
		return "x.cs(1,2): error CS1002: ; expected [x.csproj]", os.ErrInvalid
	}
	if r, err := m.DevBuild("LanternTools"); err != nil || r.OK || len(r.Errors) != 1 {
		t.Errorf("%+v %v", r, err)
	}
	m.compile = func(context.Context, string) (string, error) { return "", errNoSDK }
	if _, err := m.DevBuild("LanternTools"); err == nil {
		t.Error("without the SDK")
	}
}

func TestDevRestart(t *testing.T) {
	m, dir, _, _ := devGame(t)
	must(t, m.DevLink(dir))
	open, asked := true, 0
	m.running = func() bool { return open }
	m.quit = func() error { asked++; open = false; return nil }
	if err := m.DevQuit(time.Second); err != nil || asked != 1 {
		t.Error(err, asked)
	}
	if err := m.DevQuit(time.Second); err != nil || asked != 1 { // it was closed already
		t.Error(err, asked)
	}
	open = true
	m.quit = func() error { return nil } // it asks something, or has hung: it isn't killed
	if err := m.DevQuit(50 * time.Millisecond); err == nil {
		t.Error("still open")
	}
}

// With the real compiler and game: LOOMFLY_GAMES is the folder where both are.
func TestTemplatesBuild(t *testing.T) {
	games := os.Getenv("LOOMFLY_GAMES")
	if _, err := exec.LookPath("dotnet"); err != nil || games == "" {
		t.Skip("needs dotnet and the games")
	}
	for game, folder := range map[string]string{GameSilksong: "common--Hollow Knight Silksong", GameHollowKnight: "common--Hollow Knight"} {
		m := testManager(t, game)
		m.running = func() bool { return false }
		for _, k := range m.ModKinds() {
			p, err := m.NewMod(newMod{Kind: k, Name: "Try " + k, Author: "me", Text: `"x" & y`, Folder: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			real := filepath.Join(games, folder)
			must(t, os.WriteFile(filepath.Join(filepath.Dir(p), "Game.props"), gameProps(real, managedDir(game, real)), 0o644))
			out, err := runDotnet(context.Background(), filepath.Dir(p), "en")
			dll, _ := findBuild(p)
			if err != nil || strings.Contains(out, ": warning ") || dll == "" {
				t.Fatalf("%s %s: %v\n%s", game, k, err, out)
			}
			b, _ := os.ReadFile(dll)
			if a := aboutDLL(b, m.isHK()); !a.Loads || a.Name == "" {
				t.Errorf("%s %s: %+v", game, k, a)
			}
			if fs, _ := m.buildFiles(devLink{ID: "x", Path: p}, dll); len(fs) != 2 { // the DLL and its symbols
				t.Error(game, k, fs)
			}
			must(t, m.DevUnlink(strings.TrimSuffix(filepath.Base(p), ".csproj")))
		}
	}
}

// The watcher may be copying the same build right when it is asked for.
func TestDevSyncWaitsItsTurn(t *testing.T) {
	m, dir, _, _ := devGame(t)
	must(t, m.DevLink(dir))
	m.op.Lock()
	go func() { time.Sleep(150 * time.Millisecond); m.op.Unlock() }()
	if err := m.DevSync("LanternTools"); err != nil {
		t.Error(err)
	}
	open := true
	m.running = func() bool { return open }
	m.quit = func() error {
		open = false
		m.op.Lock()
		go func() { time.Sleep(150 * time.Millisecond); m.op.Unlock() }()
		return nil
	}
	must(t, m.DevQuit(2*time.Second))
	if !m.op.TryLock() {
		t.Fatal("it says that it is ready, and something is still under way")
	}
	m.op.Unlock()
}
