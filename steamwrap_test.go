//go:build linux

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// steamCommand is what Steam puts in place of %command%, with a shell script as the game.
func steamCommand(t *testing.T, app, script string) []string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "game.sh")
	touch(t, p, "#!/bin/sh\n"+script, 0o755)
	return []string{p, "--", "reaper", "SteamLaunch", "AppId=" + app, "--", "the game"}
}

func ownBoss(t *testing.T, game string) (m *Manager, save string) {
	t.Helper()
	m, _, play := spaceTest(t, game)
	play("user1.dat", "main")
	_, _ = m.CreateProfile("Boss", false)
	own(t, m, "Boss", spaceSaves, true, true)
	if err := m.ApplyProfile("Boss"); err != nil {
		t.Fatal(err)
	}
	files := saveFiles(m.savesDir())
	return m, filepath.Join(m.savesDir(), filepath.FromSlash(files[0]))
}

// protonHK moves the game to a Steam library where it runs through Proton, with its own saves for "Boss".
func protonHK(t *testing.T) (m *Manager, save string) {
	t.Helper()
	m, _, _ = spaceTest(t, GameHollowKnight)
	home, _ := os.UserHomeDir()
	apps := filepath.Join(home, ".local", "share", "Steam", "steamapps")
	game := filepath.Join(apps, "common", "Hollow Knight")
	_ = os.MkdirAll(filepath.Dir(game), 0o755)
	if err := os.Rename(m.settings.GamePath, game); err != nil {
		t.Fatal(err)
	}
	_ = os.Rename(filepath.Join(game, "hollow_knight.x86_64"), filepath.Join(game, "hollow_knight.exe"))
	pfx := filepath.Join(apps, "compatdata", "367520")
	save = filepath.Join(pfx, "pfx", "drive_c", "users", "steamuser", "AppData", "LocalLow", "Team Cherry", "Hollow Knight", "user1.dat")
	put(t, save, "main")
	put(t, filepath.Join(filepath.Dir(save), "Mod.GlobalSettings.json"), "{\"v\":1}")
	put(t, filepath.Join(pfx, "pfx", "user.reg"), "registry")
	put(t, filepath.Join(pfx, "version"), "11.0")
	if err := os.Symlink("/usr/lib", filepath.Join(pfx, "pfx", "dosdevices")); err != nil {
		t.Fatal(err)
	}
	if err := m.SetGamePathFor(GameHollowKnight, game); err != nil {
		t.Fatal(err)
	}
	_, _ = m.CreateProfile("Boss", false)
	own(t, m, "Boss", spaceSaves, true, true)
	if err := m.ApplyProfile("Boss"); err != nil {
		t.Fatal(err)
	}
	return m, save
}

const (
	nativeSaves = `d="${XDG_CONFIG_HOME:-$HOME/.config}/unity3d/Team Cherry/Hollow Knight Silksong/7656"; mkdir -p "$d"; `
	protonSaves = `d="$STEAM_COMPAT_DATA_PATH/pfx/drive_c/users/steamuser/AppData/LocalLow/Team Cherry/Hollow Knight"; mkdir -p "$d"; `
)

func TestUnderSteamUsesTheProfilesSaves(t *testing.T) {
	for name, c := range map[string]struct {
		game, dir, rel string
		setup          func(*testing.T) (*Manager, string)
	}{
		"native": {GameSilksong, nativeSaves, "7656/user1.dat", func(t *testing.T) (*Manager, string) { return ownBoss(t, GameSilksong) }},
		"proton": {GameHollowKnight, protonSaves, "user1.dat", protonHK},
	} {
		t.Run(name, func(t *testing.T) {
			m, save := c.setup(t)
			t.Setenv("STEAM_COMPAT_DATA_PATH", filepath.Join(filepath.Dir(filepath.Dir(m.settings.GamePath)), "..", "compatdata", "367520"))
			date := time.Now().Add(-50 * time.Hour).Truncate(time.Second)
			_ = os.Chtimes(save, date, date)
			out := filepath.Join(t.TempDir(), "out")
			// what the game finds, and what Steam would find if it looked at any moment
			play := func(wrote string) int {
				return runUnderSteam(m.dataDir, steamCommand(t, GetGameConfig(c.game).SteamAppID,
					c.dir+`echo "$(cat "$d/user1.dat" 2>/dev/null)|$(cat '`+save+`')" >> '`+out+`'; echo `+wrote+` > "$d/user1.dat"; echo "$(cat '`+save+`')" >> '`+out+`'; exit 7`))
			}
			if code := play("one"); code != 7 {
				t.Errorf("exit code %d", code)
			}
			play("two")
			if got := get(out); got != "|main\nmain\none|main\nmain\n" {
				t.Errorf("%q", got)
			}
			if info, _ := os.Stat(save); get(save) != "main" || !info.ModTime().Equal(date) {
				t.Error("the usual saves were touched")
			}
			if got := get(filepath.Join(m.spaceStore(m.ownProfile().ID, spaceSaves), filepath.FromSlash(c.rel))); got != "two\n" {
				t.Errorf("the profile's progress is lost: %q", got)
			}
			if m.ownSessionNow() != nil {
				t.Error("the session goes on")
			}
		})
	}
}

// Everything else stays as the game and the desktop had it.
func TestUnderSteamKeepsTheRestOfTheFolders(t *testing.T) {
	m, save := ownBoss(t, GameSilksong)
	home, _ := os.UserHomeDir()
	put(t, filepath.Join(home, ".config", "pulse", "cookie"), "biscuit")
	put(t, filepath.Join(home, ".config", "unity3d", "Other", "x"), "other")
	put(t, filepath.Join(m.savesDir(), "prefs"), "volume")
	out := filepath.Join(t.TempDir(), "out")
	runUnderSteam(m.dataDir, steamCommand(t, "1030300", `c="$XDG_CONFIG_HOME"; cat "$c/pulse/cookie" "$c/unity3d/Other/x" "$c/unity3d/Team Cherry/Hollow Knight Silksong/prefs" > '`+out+`'`))
	if get(out) != "biscuitothervolume" || get(save) != "main" {
		t.Errorf("%q", get(out))
	}
}

func TestUnderProtonKeepsTheModSettings(t *testing.T) {
	m, save := protonHK(t)
	usual := filepath.Join(filepath.Dir(save), "Mod.GlobalSettings.json")
	t.Setenv("STEAM_COMPAT_DATA_PATH", "/nowhere")
	out := filepath.Join(t.TempDir(), "out")
	cmd := steamCommand(t, "367520", protonSaves+`cat "$d/Mod.GlobalSettings.json" "$STEAM_COMPAT_DATA_PATH/pfx/user.reg" "$STEAM_COMPAT_DATA_PATH/version" >> '`+out+`'; readlink "$STEAM_COMPAT_DATA_PATH/pfx/dosdevices" >> '`+out+`'; echo '{"v":2}' > "$d/Mod.GlobalSettings.json"`)
	runUnderSteam(m.dataDir, cmd)
	if got := get(out); got != "{\"v\":1}registry11.0/usr/lib\n" {
		t.Errorf("%q", got)
	}
	if get(usual) != "{\"v\":2}\n" {
		t.Errorf("a setting changed in the game is lost: %q", get(usual))
	}
	// changed in Loomfly afterwards
	put(t, usual, "{\"v\":3}")
	_ = os.Remove(out)
	runUnderSteam(m.dataDir, cmd)
	if got := get(out); !strings.HasPrefix(got, "{\"v\":3}") {
		t.Errorf("%q", got)
	}
}

func TestUnderSteamWithoutOwnSavesLeavesThemAlone(t *testing.T) {
	m, save := ownBoss(t, GameSilksong)
	m.mu.Lock()
	m.setActiveProfileField(GameSilksong, "")
	m.saveSettings()
	m.mu.Unlock()
	seen := filepath.Join(t.TempDir(), "seen")
	if code := runUnderSteam(m.dataDir, steamCommand(t, "1030300", `cp "`+save+`" "`+seen+`"`)); code != 0 || get(seen) != "main" {
		t.Errorf("code %d, saw %q", code, get(seen))
	}
}

func TestUnderSteamWithoutTheProfilesSavesDoesNotPlay(t *testing.T) {
	m, save := ownBoss(t, GameSilksong)
	_ = os.RemoveAll(m.spaceStore(m.ownProfile().ID, spaceSaves))
	played := filepath.Join(t.TempDir(), "played")
	if code := runUnderSteam(m.dataDir, steamCommand(t, "1030300", `touch "`+played+`"`)); code == 0 || fileExists(played) {
		t.Error("it played with other saves than the profile's")
	}
	if get(save) != "main" {
		t.Error("the usual saves were touched")
	}
}

func TestUnderSteamPlaysOtherGamesAsTheyCome(t *testing.T) {
	m, save := ownBoss(t, GameSilksong)
	played := filepath.Join(t.TempDir(), "played")
	if code := runUnderSteam(m.dataDir, steamCommand(t, "440", `cp "`+save+`" "`+played+`"`)); code != 0 || get(played) != "main" {
		t.Errorf("code %d, %q", code, get(played))
	}
}

func TestUnderSteamLoadsBepInEx(t *testing.T) {
	m, _ := ownBoss(t, GameSilksong)
	dir, out := m.settings.GamePath, filepath.Join(t.TempDir(), "out")
	_ = m.SetProfileArgs("Boss", `-popupwindow "two words"`)
	touch(t, filepath.Join(dir, runScript), "#!/bin/sh\necho script > '"+out+"'\nexec \"$@\"\n", 0o644)
	cmd := steamCommand(t, "1030300", `echo "$WINEDLLOVERRIDES|$#|$7|$8" >> '`+out+`'`)
	if code := runUnderSteam(m.dataDir, cmd); code != 0 || get(out) != "script\n|8|-popupwindow|two words\n" {
		t.Errorf("native: code %d, %q", code, get(out))
	}
	// the Windows build, through Proton
	_ = os.Remove(filepath.Join(dir, runScript))
	_ = os.Remove(filepath.Join(dir, "Hollow Knight Silksong.x86_64"))
	put(t, filepath.Join(dir, "Hollow Knight Silksong.exe"), "MZ")
	put(t, filepath.Join(dir, "drive_c"), "")
	for before, want := range map[string]string{"": "winhttp=n,b", "d3d9=n": "d3d9=n;winhttp=n,b", "winhttp=n": "winhttp=n"} {
		t.Setenv("WINEDLLOVERRIDES", before)
		if got := steamCommandFor(m, cmd); !strings.Contains("\n"+strings.Join(got.Env, "\n")+"\n", "\nWINEDLLOVERRIDES="+want+"\n") {
			t.Errorf("Proton with %q: %v", before, got.Env)
		}
	}
}

// Steam's Stop button kills everything and sends the saves to the cloud in that same second.
func TestUnderSteamIsSafeWhenKilled(t *testing.T) {
	if len(os.Args) > 1 && os.Getenv("LOOMFLY_TEST_WRAP") != "" {
		os.Exit(runUnderSteam(os.Getenv("LOOMFLY_TEST_WRAP"), []string{"/bin/sh", os.Getenv("LOOMFLY_TEST_GAME"), "AppId=1030300"}))
	}
	m, save := ownBoss(t, GameSilksong)
	d := t.TempDir()
	touch(t, filepath.Join(d, "game.sh"), nativeSaves+`echo boss > "$d/user1.dat"; touch '`+d+`/ready'; sleep 0.8`, 0o755)
	c := exec.Command(os.Args[0], "-test.run=^TestUnderSteamIsSafeWhenKilled$")
	c.Env = append(os.Environ(), "LOOMFLY_TEST_WRAP="+m.dataDir, "LOOMFLY_TEST_GAME="+filepath.Join(d, "game.sh"))
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && !fileExists(filepath.Join(d, "ready")); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	_ = c.Process.Kill()
	_ = c.Wait()
	if get(save) != "main" {
		t.Errorf("Steam would upload %q", get(save))
	}
	time.Sleep(time.Second)
	recoverSaves(m.dataDir)
	if get(save) != "main" || get(filepath.Join(m.spaceStore(m.ownProfile().ID, spaceSaves), "7656", "user1.dat")) != "boss\n" {
		t.Error("something is lost afterwards")
	}
}

func TestUnderSteamBringsTheLogsBack(t *testing.T) {
	m, save := protonHK(t)
	usual := filepath.Dir(save)
	old := time.Now().Add(-time.Hour)
	for _, f := range []string{"ModLog.txt", "Player.log", "Old ModLogs/ModLog 1.txt"} {
		put(t, filepath.Join(usual, f), "old")
		_ = os.Chtimes(filepath.Join(usual, f), old, old)
	}
	seen := filepath.Join(t.TempDir(), "seen")
	runUnderSteam(m.dataDir, steamCommand(t, "367520", protonSaves+`ls "$d" > '`+seen+`'; echo new > "$d/ModLog.txt"; echo new > "$d/Player.log"`))
	if get(filepath.Join(usual, "ModLog.txt")) != "new\n" || get(filepath.Join(usual, "Player.log")) != "new\n" {
		t.Error("the logs page would show an old game")
	}
	if strings.Contains(get(seen), "Log") {
		t.Errorf("old logs copied for nothing: %q", get(seen))
	}
}

func TestSteamScript(t *testing.T) {
	d := filepath.Join(t.TempDir(), "a folder with 'quotes'")
	fake := filepath.Join(d, "loomfly")
	touch(t, fake, "#!/bin/sh\necho \"loomfly $*\"\n", 0o755)
	if err := writeSteamScript(d, fake); err != nil {
		t.Fatal(err)
	}
	run := func() string {
		out, err := exec.Command(steamScript(d), "echo", "the game").CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	if got := run(); got != "loomfly --steam echo the game" {
		t.Errorf("%q", got)
	}
	_ = os.Remove(fake)
	if got := run(); got != "the game" {
		t.Errorf("without Loomfly the game has to open all the same: %q", got)
	}
}

func TestSteamLine(t *testing.T) {
	m, _, _ := spaceTest(t, GameSilksong)
	home, _ := os.UserHomeDir()
	steam := filepath.Join(home, ".local", "share", "Steam")
	game := filepath.Join(steam, "steamapps", "common", "Hollow Knight Silksong")
	silksongLinux(t, game)
	m.settings.GamePath = game
	if m.steamLine() == "" || !m.ownSavesPossible() {
		t.Fatal("not offered for a game from Steam")
	}
	if m.steamLineSet() {
		t.Error("nobody has set it yet")
	}
	touch(t, filepath.Join(steam, "userdata", "1", "config", "localconfig.vdf"),
		`"apps" { "1030300" { "LaunchOptions" "`+strings.ReplaceAll(m.steamLine(), `"`, `\"`)+`" } }`, 0o644)
	if !m.steamLineSet() {
		t.Error("not seen")
	}
	// Steam in a sandbox can't run Loomfly
	flat := filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam", "steamapps", "common", "Hollow Knight Silksong")
	silksongLinux(t, flat)
	m.settings.GamePath = flat
	if m.steamLine() != "" || m.ownSavesPossible() {
		t.Error("offered inside a sandbox")
	}
}

// fakeOpen stands in for the desktop's "open this link".
func fakeOpen(t *testing.T, script string) (opened string) {
	t.Helper()
	d := t.TempDir()
	opened = filepath.Join(d, "opened")
	touch(t, filepath.Join(d, "xdg-open"), "#!/bin/sh\necho \"$1\" > '"+opened+"'\n"+script, 0o755)
	t.Setenv("PATH", d+":"+os.Getenv("PATH"))
	return opened
}

func steamInstall(t *testing.T, set bool) *Manager {
	t.Helper()
	m, _ := ownBoss(t, GameSilksong)
	home, _ := os.UserHomeDir()
	steam := filepath.Join(home, ".local", "share", "Steam")
	game := filepath.Join(steam, "steamapps", "common", "Hollow Knight Silksong")
	_ = os.MkdirAll(filepath.Dir(game), 0o755)
	if err := os.Rename(m.settings.GamePath, game); err != nil {
		t.Fatal(err)
	}
	if err := m.SetGamePathFor(GameSilksong, game); err != nil {
		t.Fatal(err)
	}
	if set {
		touch(t, filepath.Join(steam, "userdata", "1", "config", "localconfig.vdf"),
			`"apps" { "1030300" { "LaunchOptions" "`+strings.ReplaceAll(m.steamLine(), `"`, `\"`)+`" } }`, 0o644)
	}
	return m
}

func TestPlayOwnThroughSteam(t *testing.T) {
	m := steamInstall(t, true)
	opened := fakeOpen(t, `sleep 0.3; echo '{"profile":"x","state":"playing"}' > '`+m.ownFile()+"'\n")
	if err := m.PlayOwn(m.ownProfile()); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(get(opened)); got != "steam://rungameid/1030300" {
		t.Errorf("%q", got)
	}
}

func TestPlayOwnThroughSteamSaysWhatFailed(t *testing.T) {
	m := steamInstall(t, true)
	fakeOpen(t, `echo '{"state":"failed","error":"spaceSavesFailed"}' > '`+m.ownFile()+"'\n")
	if err := m.PlayOwn(m.ownProfile()); err == nil || err.Error() != m.L("spaceSavesFailed") {
		t.Errorf("%v", err)
	}
}

func TestPlayOwnNeedsTheLine(t *testing.T) {
	m := steamInstall(t, false)
	opened := fakeOpen(t, "")
	if err := m.PlayOwn(m.ownProfile()); err == nil || err.Error() != m.L("steamLineNeeded") || fileExists(opened) {
		t.Errorf("%v", err)
	}
}

func TestPlayOwnNoticesAnotherWayIn(t *testing.T) {
	m := steamInstall(t, true)
	fakeOpen(t, "")
	m.running = func() bool { return fileExists(m.ownFile() + ".x") }
	go func() { time.Sleep(300 * time.Millisecond); put(t, m.ownFile()+".x", "") }()
	ownStray = 500 * time.Millisecond
	defer func() { ownStray = 6 * time.Second }()
	if err := m.PlayOwn(m.ownProfile()); err == nil || err.Error() != m.L("steamLineNeeded") {
		t.Errorf("%v", err)
	}
}

func TestLaunchThroughSteamLeavesTheOptionsToTheScript(t *testing.T) {
	m := steamInstall(t, true)
	_ = m.SetProfileArgs("Boss", "-popupwindow")
	opened := fakeOpen(t, "")
	if err := m.launchGame(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, opened, "steam://rungameid/1030300") // with the options here, they would be there twice
}

func TestPlayOwnNoticesAGameThatOpenedAndClosed(t *testing.T) {
	m := steamInstall(t, true)
	fakeOpen(t, "")
	from := time.Now()
	m.running = func() bool { d := time.Since(from); return d > 200*time.Millisecond && d < 900*time.Millisecond }
	ownStray = time.Second
	defer func() { ownStray = 6 * time.Second }()
	done := make(chan error, 1)
	go func() { done <- m.PlayOwn(m.ownProfile()) }()
	select {
	case err := <-done:
		if err == nil || err.Error() != m.L("steamLineNeeded") {
			t.Errorf("%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("still waiting")
	}
}
