package main

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// Linux: letting Steam start the game through Loomfly.
//
// With Loomfly's line in the game's launch options, Steam downloads the saves from the cloud, runs Loomfly with
// the command that starts the game, and only looks at the saves again when Loomfly has ended. That is what a
// profile with its own saves needs, whether the game is a native one or runs through Proton, and it works from
// Steam's library and the Steam Deck too. The same line replaces the ones BepInEx asks for.

const (
	argSteam      = "--steam"
	steamFile     = "steam-launch.sh"
	overridesName = "WINEDLLOVERRIDES"
)

func steamScript(dataDir string) string { return filepath.Join(dataDir, steamFile) }

// writeSteamScript writes the file that the launch options point to. It isn't the program itself because that
// can be moved or deleted, and the game has to open all the same.
func writeSteamScript(dataDir, exe string) error {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	data := ""
	if d := os.Getenv("LOOMFLY_DATA"); d != "" {
		data = "export LOOMFLY_DATA=" + q(d) + "\n"
	}
	s := "#!/bin/sh\n# Written by Loomfly. Steam opens the game through this file, if it is in the game's launch options.\n" +
		data + "loomfly=" + q(exe) + "\n" +
		"if [ -x \"$loomfly\" ]; then exec \"$loomfly\" " + argSteam + " \"$@\"; fi\nexec \"$@\"\n"
	p := steamScript(dataDir)
	if b, err := os.ReadFile(p); err == nil && string(b) == s {
		return os.Chmod(p, 0o755)
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	tmp := p + ".new" // never half a script: Steam may be about to run it
	if err := os.WriteFile(tmp, []byte(s), 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// steamLine is what goes in the game's launch options, or "" where that isn't possible.
func (m *Manager) steamLine() string {
	g := m.settings.GamePath
	if runtime.GOOS != "linux" || DetectStore(g) != "steam" {
		return ""
	}
	if strings.Contains(g, "/com.valvesoftware.Steam/") || strings.Contains(g, "/snap/steam/") {
		return "" // Steam in a sandbox doesn't see Loomfly
	}
	return `"` + steamScript(m.dataDir) + `" %command%`
}

func (m *Manager) steamLineSet() bool {
	return m.steamLine() != "" && strings.Contains(steamOptionsNow(m.activeGame().SteamAppID), steamScript(m.dataDir))
}

// steamLoadsMods: the launch options already have one of the lines that BepInEx asks for.
func (m *Manager) steamLoadsMods() bool {
	id, g := m.activeGameID(), m.settings.GamePath
	o := steamOptionsNow(m.activeGame().SteamAppID)
	return nativeUnixBuild(id, g) && strings.Contains(o, runScript) || runsThroughWine(id, g) && strings.Contains(o, "winhttp")
}

// launchGame starts the game with the usual saves.
func (m *Manager) launchGame() error {
	id := m.activeGameID()
	mode := m.launchModeFor(id)
	if mode != "direct" && m.steamLineSet() {
		return launchSteam(m.activeGame().SteamAppID, nil) // the script adds the profile's options
	}
	return LaunchGameFor(id, m.settings.GamePath, mode, m.launchArgs())
}

// gameOfCommand tells which game Steam is starting.
func gameOfCommand(args []string) string {
	id := ""
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, "AppId="); ok {
			id = v
			break
		}
	}
	if id == "" {
		id = os.Getenv("SteamAppId")
	}
	for _, g := range builtinGames {
		if g.SteamAppID == id {
			return g.ID
		}
	}
	return ""
}

// steamCommandFor is the command Steam gave, with what the mods and the profile need.
func steamCommandFor(m *Manager, args []string) *exec.Cmd {
	id, g := m.activeGameID(), m.settings.GamePath
	env := os.Environ()
	if m.activeGame().Backend == BackendBepInEx && m.ModsActive() {
		if sp := filepath.Join(g, runScript); nativeUnixBuild(id, g) && fileExists(sp) {
			_ = prepareRunScript(id, g, true)
			args = append([]string{sp}, args...)
		} else if runsThroughWine(id, g) {
			v := os.Getenv(overridesName)
			if !strings.Contains(v, "winhttp") {
				v = strings.TrimPrefix(v+";winhttp=n,b", ";")
			}
			env = append(env, overridesName+"="+v)
		}
	}
	args = append(append([]string{}, args...), m.launchArgs()...)
	c := exec.Command(args[0], args[1:]...)
	c.Env = env
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c
}

func exitCode(err error) int {
	var e *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &e) && e.ExitCode() >= 0:
		return e.ExitCode()
	}
	return 1
}

// runUnderSteam starts the game with the command Steam gave and returns its exit code.
func runUnderSteam(dataDir string, args []string) int {
	if len(args) == 0 {
		return 2
	}
	// Steam's Stop button asks every program of the game to end. This one goes on until it has.
	stop := make(chan os.Signal, 8)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(stop)

	game := gameOfCommand(args)
	if game == "" {
		c := exec.Command(args[0], args[1:]...)
		c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
		return exitCode(c.Run())
	}
	recoverSaves(dataDir)
	m := NewManager(dataDir)
	m.viewGame(game)
	if m.settings.BackupSaves && m.ModsActive() {
		_, _ = m.BackupSaves(backupAuto) // never a reason not to play
	}
	cmd := steamCommandFor(m, args)
	p := m.ownProfile()
	if p == nil {
		_ = m.SettleNow()
		return exitCode(cmd.Run())
	}
	m.helper = true
	say, end := m.beat(p.ID)
	defer end()
	_ = m.SettleNow() // the profile's mod settings
	env, done, err := m.playApart(p.ID)
	if err != nil { // nothing is played with other saves than the profile's
		say(ownFailed, "spaceSavesFailed")
		return 1
	}
	_, _ = m.backupFrom(m.spaceStore(p.ID, spaceSaves), backupAuto, p.Name)
	cmd.Env = append(cmd.Env, env...)
	if err := cmd.Start(); err != nil {
		done()
		say(ownFailed, "ownFailed")
		return exitCode(err)
	}
	say(ownPlaying, "")
	code := exitCode(cmd.Wait())
	for m.gameOpen() { // it may have started itself again
		time.Sleep(time.Second)
	}
	done()
	return code
}
