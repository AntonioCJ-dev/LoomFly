//go:build !windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Builds fake installs in a temporary home folder: every launcher and layout Loomfly must handle on
// Linux and macOS (the logic for macOS bundles is the same code, so it is tested here too).

func touch(t *testing.T, p string, data string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

func mkdirs(t *testing.T, ps ...string) {
	for _, p := range ps {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func silksongLinux(t *testing.T, dir string) {
	touch(t, filepath.Join(dir, "Hollow Knight Silksong.x86_64"), "#!/bin/sh\n", 0o755)
	mkdirs(t, filepath.Join(dir, "Hollow Knight Silksong_Data", "Managed"))
}
func silksongWindows(t *testing.T, dir string) {
	touch(t, filepath.Join(dir, "Hollow Knight Silksong.exe"), "MZ", 0o644)
	mkdirs(t, filepath.Join(dir, "Hollow Knight Silksong_Data", "Managed"))
}
func hkLinux(t *testing.T, dir string) {
	touch(t, filepath.Join(dir, "hollow_knight.x86_64"), "#!/bin/sh\n", 0o755)
	mkdirs(t, filepath.Join(dir, "hollow_knight_Data", "Managed"))
}
func hkWindows(t *testing.T, dir string) {
	touch(t, filepath.Join(dir, "hollow_knight.exe"), "MZ", 0o644)
	mkdirs(t, filepath.Join(dir, "hollow_knight_Data", "Managed"))
}
func hkMac(t *testing.T, dir string) {
	mkdirs(t, filepath.Join(dir, "hollow_knight.app", "Contents", "Resources", "Data", "Managed"))
	touch(t, filepath.Join(dir, "hollow_knight.app", "Contents", "MacOS", "Hollow Knight"), "", 0o755)
}
func silksongMac(t *testing.T, dir string) {
	mkdirs(t, filepath.Join(dir, "Hollow Knight Silksong.app", "Contents", "Resources", "Data", "Managed"))
}

func TestDetectEveryLauncher(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	native := filepath.Join(home, ".local/share/Steam/steamapps/common")
	flatpak := filepath.Join(home, ".var/app/com.valvesoftware.Steam/.local/share/Steam/steamapps/common")
	snapLib := filepath.Join(home, "snap/steam/common/.local/share/Steam")
	extraLib := filepath.Join(home, "SSD", "SteamLibrary")
	touch(t, filepath.Join(home, ".local/share/Steam/steamapps/libraryfolders.vdf"),
		`"libraryfolders" { "0" { "path" "`+filepath.Join(home, ".local/share/Steam")+`" } "1" { "path" "`+extraLib+`" } }`, 0o644)
	mkdirs(t, filepath.Join(snapLib, "steamapps", "common"))

	want := map[string]string{ // path -> game
		filepath.Join(native, "Hollow Knight Silksong"):                                                 GameSilksong,
		filepath.Join(flatpak, "Hollow Knight"):                                                         GameHollowKnight,
		filepath.Join(extraLib, "steamapps", "common", "Hollow Knight Silksong"):                        GameSilksong, // second library, Proton
		filepath.Join(home, "Games", "Heroic", "Hollow Knight"):                                         GameHollowKnight,
		filepath.Join(home, "Games", "hollow-knight", "drive_c", "GOG Games", "Hollow Knight Silksong"): GameSilksong,     // Lutris
		filepath.Join(home, "Games", "Hollow Knight"):                                                   GameHollowKnight, // macOS-style bundle folder
	}
	silksongLinux(t, filepath.Join(native, "Hollow Knight Silksong"))
	hkLinux(t, filepath.Join(flatpak, "Hollow Knight"))
	silksongWindows(t, filepath.Join(extraLib, "steamapps", "common", "Hollow Knight Silksong"))
	hkWindows(t, filepath.Join(home, "Games", "Heroic", "Hollow Knight"))
	touch(t, filepath.Join(home, ".config/heroic/gog_store/installed.json"),
		`{"installed":[{"install_path":"`+filepath.Join(home, "Games", "Heroic", "Hollow Knight")+`","appName":"1"}]}`, 0o644)
	lut := filepath.Join(home, "Games", "hollow-knight", "drive_c", "GOG Games", "Hollow Knight Silksong")
	silksongWindows(t, lut)
	touch(t, filepath.Join(home, ".config/lutris/games/silksong-123.yml"), "game:\n  exe: "+filepath.Join(lut, "Hollow Knight Silksong.exe")+"\n", 0o644)
	hkMac(t, filepath.Join(home, "Games", "Hollow Knight"))

	found := map[string]string{}
	for _, g := range []string{GameSilksong, GameHollowKnight} {
		for _, p := range DetectGamePathsFor(g) {
			found[p] = g
		}
	}
	for p, g := range want {
		if found[p] != g {
			t.Errorf("not detected as %s: %s (found %v)", g, p, found)
		}
	}
	// Silksong must never be offered as Hollow Knight and vice versa
	for p, g := range found {
		if want[p] != "" && want[p] != g {
			t.Errorf("%s detected as the wrong game %s", p, g)
		}
	}
}

func TestBuildsAndPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	lib := filepath.Join(home, "lib", "steamapps")

	nat := filepath.Join(lib, "common", "Hollow Knight")
	hkLinux(t, nat)
	if b := gameBuild(GameHollowKnight, nat); b != BuildLinux || runsThroughWine(GameHollowKnight, nat) {
		t.Errorf("native Linux HK seen as %s", b)
	}
	if d := unityDataDir(GameHollowKnight, nat); d != filepath.Join(home, ".config/unity3d/Team Cherry/Hollow Knight") {
		t.Errorf("native saves: %s", d)
	}

	pro := filepath.Join(lib, "common", "Hollow Knight Silksong")
	silksongWindows(t, pro)
	mkdirs(t, filepath.Join(lib, "compatdata", "1030300", "pfx", "drive_c", "users", "steamuser"))
	if !runsThroughWine(GameSilksong, pro) {
		t.Error("Proton install not recognised")
	}
	if d := unityDataDir(GameSilksong, pro); d != filepath.Join(lib, "compatdata/1030300/pfx/drive_c/users/steamuser/AppData/LocalLow/Team Cherry/Hollow Knight Silksong") {
		t.Errorf("Proton saves: %s", d)
	}
	if DetectStore(pro) != "steam" {
		t.Error("Proton store")
	}

	lut := filepath.Join(home, "Games", "hk", "drive_c", "GOG Games", "Hollow Knight")
	hkWindows(t, lut)
	mkdirs(t, filepath.Join(home, "Games", "hk", "drive_c", "users", "me", "AppData", "LocalLow", "Team Cherry", "Hollow Knight"))
	if d := unityDataDir(GameHollowKnight, lut); d != filepath.Join(home, "Games/hk/drive_c/users/me/AppData/LocalLow/Team Cherry/Hollow Knight") {
		t.Errorf("Lutris prefix saves: %s", d)
	}

	her := filepath.Join(home, "Games", "Heroic", "Hollow Knight")
	hkWindows(t, her)
	mkdirs(t, filepath.Join(home, "Games/Heroic/Prefixes/default/Hollow Knight/drive_c/users/me/AppData/LocalLow"))
	if d := unityDataDir(GameHollowKnight, her); d != filepath.Join(home, "Games/Heroic/Prefixes/default/Hollow Knight/drive_c/users/me/AppData/LocalLow/Team Cherry/Hollow Knight") {
		t.Errorf("Heroic prefix saves: %s", d)
	}

	mac := filepath.Join(home, "Mac", "Hollow Knight")
	hkMac(t, mac)
	if gameBuild(GameHollowKnight, mac) != BuildMac {
		t.Error("mac build")
	}
	if got := hkManagedDir(mac); got != filepath.Join(mac, "hollow_knight.app/Contents/Resources/Data/Managed") {
		t.Errorf("mac Managed: %s", got)
	}
	for _, in := range []string{mac, filepath.Join(mac, "hollow_knight.app"), filepath.Join(mac, "hollow_knight.app", "Contents", "MacOS", "Hollow Knight")} {
		if np, err := NormalizeGamePathFor(GameHollowKnight, in); err != nil || np != mac {
			t.Errorf("choosing %s gave %q %v", in, np, err)
		}
	}
	smac := filepath.Join(home, "Mac", "Hollow Knight Silksong")
	silksongMac(t, smac)
	if _, err := NormalizeGamePathFor(GameSilksong, smac); err != nil {
		t.Error("mac Silksong not accepted")
	}
	if _, err := NormalizeGamePathFor(GameHollowKnight, smac); err == nil {
		t.Error("Silksong accepted as Hollow Knight")
	}
}

func TestOSLinksFollowTheGameBuild(t *testing.T) {
	links := map[string]OSLink{BuildWindows: {URL: "win.zip"}, BuildLinux: {URL: "linux.zip"}, BuildMac: {URL: "mac.zip"}}
	for build, want := range map[string]string{BuildWindows: "win.zip", BuildLinux: "linux.zip", BuildMac: "mac.zip"} {
		if u, _ := linkFor(links, build, "default.zip", ""); u != want {
			t.Errorf("%s -> %s", build, u)
		}
	}
	if u, _ := linkFor(nil, BuildLinux, "default.zip", ""); u != "default.zip" {
		t.Error("fallback")
	}
	pkgs, err := modLinksToPackages([]byte(`<ModLinks><Manifest><Name>A</Name><Version>1.0</Version>
		<Links><Windows SHA256="aa">https://x/w.zip</Windows><Linux SHA256="bb">https://x/l.zip</Linux><Mac SHA256="cc">https://x/m.zip</Mac></Links></Manifest></ModLinks>`))
	if err != nil || len(pkgs) != 1 || pkgs[0].Versions[0].OSLinks[BuildLinux].URL != "https://x/l.zip" || pkgs[0].Versions[0].OSLinks[BuildWindows].SHA256 != "AA" {
		t.Fatalf("modlinks per-OS links: %+v %v", pkgs, err)
	}
}

const sampleScript = "#!/bin/sh\nenabled=\"1\"\necho \"$(basename \"$1\") $enabled\" > launched.txt\n"

func TestRunScriptAndNativeLaunch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Hollow Knight Silksong")
	silksongLinux(t, dir)
	touch(t, filepath.Join(dir, runScript), sampleScript, 0o644) // as extracted without exec bits
	touch(t, filepath.Join(dir, "doorstop_config.ini"), "[General]\nenabled = true\n", 0o644)

	if err := prepareRunScript(GameSilksong, dir, true); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(filepath.Join(dir, runScript))
	b, _ := os.ReadFile(filepath.Join(dir, runScript))
	if st.Mode()&0o111 == 0 || !strings.Contains(string(b), `enabled="1"`) {
		t.Fatalf("script not prepared: %v\n%s", st.Mode(), b)
	}
	// Modded + "auto": Loomfly starts the game through the script
	if err := LaunchGameFor(GameSilksong, dir, "auto", nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, filepath.Join(dir, "launched.txt"), "Hollow Knight Silksong.x86_64 1")

	// Vanilla: the script is switched off too (for Steam launch options), "direct" runs the game itself
	_ = prepareRunScript(GameSilksong, dir, false)
	b, _ = os.ReadFile(filepath.Join(dir, runScript))
	if !strings.Contains(string(b), `enabled="0"`) {
		t.Error("vanilla not mirrored into run_bepinex.sh")
	}
	touch(t, filepath.Join(dir, "doorstop_config.ini"), "[General]\nenabled = false\n", 0o644)
	touch(t, filepath.Join(dir, "Hollow Knight Silksong.x86_64"), "#!/bin/sh\necho game $# $2 > game.txt\n", 0o755)
	if err := LaunchGameFor(GameSilksong, dir, "direct", []string{"-popupwindow", "two words"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, filepath.Join(dir, "game.txt"), "game 2 two words")

	// Windows build from Heroic/Lutris: must be started from that launcher
	w := filepath.Join(t.TempDir(), "Hollow Knight")
	hkWindows(t, w)
	if err := LaunchGameFor(GameHollowKnight, w, "auto", nil); !errors.Is(err, errUseLauncher) {
		t.Errorf("wine launch: %v", err)
	}
}

func waitFor(t *testing.T, p, want string) {
	t.Helper()
	for i := 0; i < 50; i++ {
		if b, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(b)) == want {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	b, _ := os.ReadFile(p)
	t.Fatalf("%s: got %q, want %q", p, b, want)
}

func TestFolderBrowser(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	game := filepath.Join(home, "Games", "Hollow Knight")
	hkLinux(t, game)
	mkdirs(t, filepath.Join(home, "Games", "Other"), filepath.Join(home, ".cache"), filepath.Join(home, ".steam"))
	l := browseDir(GameHollowKnight, filepath.Join(home, "Games"), false)
	if len(l.Dirs) != 2 || !l.Dirs[0].Game || l.Dirs[0].Name != "Hollow Knight" || l.IsGame {
		t.Errorf("listing: %+v", l)
	}
	if !browseDir(GameHollowKnight, game, false).IsGame {
		t.Error("game folder not marked")
	}
	root := browseDir(GameHollowKnight, "", false)
	names := []string{}
	for _, d := range root.Dirs {
		names = append(names, d.Name)
	}
	if strings.Contains(strings.Join(names, ","), ".cache") || !strings.Contains(strings.Join(names, ","), ".steam") {
		t.Errorf("hidden folders: %v", names)
	}
}

func TestSteamLaunchOptions(t *testing.T) {
	d := t.TempDir()
	vdf := func(user, opts string, age time.Duration) {
		p := filepath.Join(d, user, "config", "localconfig.vdf")
		touch(t, p, "\"UserLocalConfigStore\"\n{\n\t\"x\"\t\t\"1030300\"\n\t\"Software\" { \"apps\"\n{\n\"10303001\" { \"LaunchOptions\" \"no\" }\n\"1030300\"\n\t{\n\"cloud\" { \"a\" \"b\" }\n\t\t\"LaunchOptions\"\t\t\""+opts+"\"\n\t}\n\"9\" { \"LaunchOptions\" \"other\" } } } }", 0o644)
		when := time.Now().Add(-age)
		_ = os.Chtimes(p, when, when)
	}
	vdf("1", "old", time.Hour)
	vdf("2", "A=\\\"b\\\" ./run_bepinex.sh %command%", 0)
	if got := steamLaunchOptions([]string{d, "/nowhere"}, "1030300"); !strings.Contains(got, "./run_bepinex.sh %command%") {
		t.Errorf("%q", got)
	}
	if got := steamLaunchOptions([]string{d}, "367520"); got != "" {
		t.Errorf("%q", got)
	}
}

// Steam looks at the process to know when the game ends: a zombie would look like a game that is still open.
func TestClosedGameLeavesNoZombie(t *testing.T) {
	if _, err := os.Stat("/proc/self/stat"); err != nil {
		t.Skip("no /proc")
	}
	dir := filepath.Join(t.TempDir(), "Hollow Knight Silksong")
	silksongLinux(t, dir)
	touch(t, filepath.Join(dir, "Hollow Knight Silksong.x86_64"), "#!/bin/sh\necho $$ > pid.tmp && mv pid.tmp pid.txt\n", 0o755)
	if err := LaunchGameFor(GameSilksong, dir, "direct", nil); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 60; i++ {
		time.Sleep(50 * time.Millisecond)
		if b, err := os.ReadFile(filepath.Join(dir, "pid.txt")); err == nil {
			if _, err := os.Stat("/proc/" + strings.TrimSpace(string(b))); err != nil {
				return
			}
		}
	}
	t.Error("the closed game is still in the list of processes")
}

func TestFindsAGameInstalledLater(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses Linux folders")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	common := filepath.Join(home, ".local", "share", "Steam", "steamapps", "common")
	hkLinux(t, filepath.Join(common, "Hollow Knight"))
	m := NewManager(filepath.Join(home, "data"))
	if got := m.FindMissing(); len(got) != 0 {
		t.Fatalf("%v", got)
	}
	silksongLinux(t, filepath.Join(common, "Hollow Knight Silksong"))
	if got := m.FindMissing(); len(got) != 1 || got[0] != GameSilksong || m.settings.GamePath != filepath.Join(common, "Hollow Knight Silksong") {
		t.Errorf("not found: %v %q", got, m.settings.GamePath)
	}
	if got := m.FindMissing(); len(got) != 0 {
		t.Error("said twice")
	}
	// moved to another folder by Steam
	other := filepath.Join(home, "disk", "steamapps", "common")
	mkdirs(t, other)
	touch(t, filepath.Join(home, ".local", "share", "Steam", "steamapps", "libraryfolders.vdf"), `"path" "`+filepath.Join(home, "disk")+`"`, 0o644)
	if err := os.Rename(filepath.Join(common, "Hollow Knight Silksong"), filepath.Join(other, "Hollow Knight Silksong")); err != nil {
		t.Fatal(err)
	}
	if got := m.FindMissing(); len(got) != 1 || !strings.HasPrefix(m.settings.GamePath, other) {
		t.Errorf("moved: %v %q", got, m.settings.GamePath)
	}
	if NewManager(filepath.Join(home, "data")).gamePathFor(GameSilksong) != m.settings.GamePath {
		t.Error("not saved")
	}
}
