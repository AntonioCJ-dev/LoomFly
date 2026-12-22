package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Which build of a game is installed matters as much as the system Loomfly runs on: on Linux and
// macOS the Windows build runs through Proton/Wine, and the Mac build lives inside an .app bundle.

const (
	BuildWindows = "windows"
	BuildMac     = "mac"
	BuildLinux   = "linux"
)

// gameBuild reports which build of the game is in gameDir.
func gameBuild(gameID, gameDir string) string {
	if gameDir == "" {
		return hostBuild()
	}
	if macAppFor(gameID, gameDir) != "" {
		return BuildMac
	}
	if exe := FindGameExeFor(gameID, gameDir); strings.HasSuffix(strings.ToLower(exe), ".exe") {
		return BuildWindows
	}
	if runtime.GOOS == "windows" {
		return BuildWindows
	}
	return BuildLinux
}

func hostBuild() string {
	switch runtime.GOOS {
	case "windows":
		return BuildWindows
	case "darwin":
		return BuildMac
	}
	return BuildLinux
}

// runsThroughWine is true for the Windows build on Linux/macOS (Steam Proton, Heroic, Lutris, CrossOver…).
func runsThroughWine(gameID, gameDir string) bool {
	return runtime.GOOS != "windows" && gameDir != "" && gameBuild(gameID, gameDir) == BuildWindows
}

// macAppFor returns the game's .app bundle: gameDir itself, or one inside it.
func macAppFor(gameID, gameDir string) string {
	if gameDir == "" {
		return ""
	}
	isGameApp := func(p string) bool {
		return dirExists(filepath.Join(p, "Contents", "Resources", "Data", "Managed")) && nameMatchesGame(gameID, filepath.Base(p))
	}
	if strings.HasSuffix(strings.ToLower(gameDir), ".app") && isGameApp(gameDir) {
		return gameDir
	}
	entries, _ := os.ReadDir(gameDir)
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".app") {
			if p := filepath.Join(gameDir, e.Name()); isGameApp(p) {
				return p
			}
		}
	}
	return ""
}

func nameMatchesGame(gameID, name string) bool {
	cfg := GetGameConfig(gameID)
	low := strings.ToLower(name)
	for _, ex := range cfg.ExeExclude {
		if strings.Contains(low, ex) {
			return false
		}
	}
	for _, kw := range cfg.ExeKeywords {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

// managedDir is the game's <Data>/Managed folder for any build.
func managedDir(gameID, gameDir string) string {
	if app := macAppFor(gameID, gameDir); app != "" {
		return filepath.Join(app, "Contents", "Resources", "Data", "Managed")
	}
	entries, _ := os.ReadDir(gameDir)
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), "_Data") && dirExists(filepath.Join(gameDir, e.Name(), "Managed")) {
			return filepath.Join(gameDir, e.Name(), "Managed")
		}
	}
	return ""
}

// protonLocalLow is the game's AppData/LocalLow inside a Steam Proton prefix, if the game is a Steam
// library install running through Proton.
func protonLocalLow(gameDir, steamAppID string) string {
	// <library>/steamapps/common/<game>  ->  <library>/steamapps/compatdata/<appid>/pfx/...
	common := filepath.Dir(gameDir)
	if !strings.EqualFold(filepath.Base(common), "common") || steamAppID == "" {
		return ""
	}
	pfx := filepath.Join(filepath.Dir(common), "compatdata", steamAppID, "pfx")
	if dirExists(pfx) {
		return filepath.Join(pfx, "drive_c", "users", "steamuser", "AppData", "LocalLow")
	}
	return ""
}

// unityDataDir is where Unity keeps the game's saves, settings and Player.log for this build.
func unityDataDir(gameID, gameDir string) string {
	cfg := GetGameConfig(gameID)
	home, _ := os.UserHomeDir()
	switch {
	case runtime.GOOS == "windows":
		return filepath.Join(home, "AppData", "LocalLow", "Team Cherry", cfg.TeamCherryDir)
	case runsThroughWine(gameID, gameDir):
		if ll := wineLocalLow(gameDir, cfg); ll != "" {
			return filepath.Join(ll, "Team Cherry", cfg.TeamCherryDir)
		}
		return ""
	case runtime.GOOS == "darwin":
		return filepath.Join(home, "Library", "Application Support", "unity.Team Cherry."+cfg.TeamCherryDir)
	default:
		cfgHome := os.Getenv("XDG_CONFIG_HOME")
		if cfgHome == "" {
			cfgHome = filepath.Join(home, ".config")
		}
		return filepath.Join(cfgHome, "unity3d", "Team Cherry", cfg.TeamCherryDir)
	}
}

// unityPlayerLog is the game's Player.log for this build.
func unityPlayerLog(gameID, gameDir string) string {
	cfg := GetGameConfig(gameID)
	if runtime.GOOS == "darwin" && !runsThroughWine(gameID, gameDir) {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Logs", "Team Cherry", cfg.TeamCherryDir, "Player.log")
	}
	d := unityDataDir(gameID, gameDir)
	if d == "" {
		return ""
	}
	return filepath.Join(d, "Player.log")
}

// wineLocalLow finds AppData/LocalLow in the Wine prefix the Windows build runs in: Steam Proton's
// compatdata, a prefix that contains the game (Lutris, Bottles, CrossOver), or Heroic's prefixes.
func wineLocalLow(gameDir string, cfg GameConfig) string {
	if ll := protonLocalLow(gameDir, cfg.SteamAppID); ll != "" {
		return ll
	}
	usersLocalLow := func(driveC string) string {
		users, _ := os.ReadDir(filepath.Join(driveC, "users"))
		var best string
		for _, u := range users {
			p := filepath.Join(driveC, "users", u.Name(), "AppData", "LocalLow")
			if dirExists(filepath.Join(p, "Team Cherry", cfg.TeamCherryDir)) {
				return p
			}
			if best == "" && dirExists(p) && !strings.EqualFold(u.Name(), "Public") {
				best = p
			}
		}
		return best
	}
	for d := gameDir; d != filepath.Dir(d); d = filepath.Dir(d) {
		if strings.EqualFold(filepath.Base(d), "drive_c") {
			return usersLocalLow(d)
		}
	}
	home, _ := os.UserHomeDir()
	for _, base := range []string{
		filepath.Join(home, "Games", "Heroic", "Prefixes", "default"),
		filepath.Join(home, "Games", "Heroic", "Prefixes"),
	} {
		for _, name := range []string{filepath.Base(gameDir), cfg.Name, cfg.ShortName} {
			if ll := usersLocalLow(filepath.Join(base, name, "drive_c")); ll != "" {
				return ll
			}
		}
	}
	return ""
}

// errUseLauncher: a Windows build installed through Heroic, Lutris or Bottles must be started there.
var errUseLauncher = errors.New("start the game from its launcher")
