package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
)

// Native Linux/macOS builds load BepInEx through run_bepinex.sh (Doorstop's Unix launcher) instead of
// winhttp.dll. Loomfly keeps the script runnable, points it at the game and launches through it.

const runScript = "run_bepinex.sh"

var (
	scriptEnabledRe = regexp.MustCompile(`(?m)^enabled="[01]"`)
)

// nativeUnixBuild: the game runs natively on Linux/macOS (not through Wine/Proton).
func nativeUnixBuild(gameID, gameDir string) bool {
	return runtime.GOOS != "windows" && gameDir != "" && gameBuild(gameID, gameDir) != BuildWindows
}

// prepareRunScript makes run_bepinex.sh executable and mirrors the Modded/Vanilla switch into it
// (the script ignores doorstop_config.ini; this matters when Steam starts the game through it).
func prepareRunScript(gameID, gameDir string, enabled bool) error {
	sp := filepath.Join(gameDir, runScript)
	b, err := os.ReadFile(sp)
	if err != nil {
		return nil // no script: Windows-only pack or Windows build
	}
	v := "0"
	if enabled {
		v = "1"
	}
	if s := scriptEnabledRe.ReplaceAllString(string(b), `enabled="`+v+`"`); s != string(b) {
		if err := os.WriteFile(sp, []byte(s), 0o755); err != nil {
			return err
		}
	}
	return os.Chmod(sp, 0o755)
}

// nativeExe is what run_bepinex.sh needs as its first argument: the Linux executable or the .app.
func nativeExe(gameID, gameDir string) string {
	if app := macAppFor(gameID, gameDir); app != "" {
		return app
	}
	return FindGameExeFor(gameID, gameDir)
}

// bepinexEnabled reads Doorstop's switch from doorstop_config.ini.
func bepinexEnabled(gameDir string) bool {
	b, err := os.ReadFile(filepath.Join(gameDir, "doorstop_config.ini"))
	if err != nil {
		return false
	}
	mm := doorstopEnabledRe.FindSubmatch(b)
	return mm != nil && string(mm[2]) == "true"
}

func openArgs(app string, args []string) []string {
	if len(args) == 0 {
		return []string{app}
	}
	return append([]string{app, "--args"}, args...)
}

// launchNative starts a native Linux/macOS build: through run_bepinex.sh when BepInEx is on,
// otherwise the game itself. ok=false when this isn't a native build Loomfly can start directly.
func launchNative(gameID, gameDir string, args []string) (bool, error) {
	if !nativeUnixBuild(gameID, gameDir) {
		return false, nil
	}
	if GetGameConfig(gameID).Backend == BackendBepInEx && bepinexEnabled(gameDir) && fileExists(filepath.Join(gameDir, runScript)) {
		_ = prepareRunScript(gameID, gameDir, true)
		// The game is passed as the first argument, so the script works whatever executable name the
		// BepInEx pack was written for.
		cmd := exec.Command(filepath.Join(gameDir, runScript), append([]string{nativeExe(gameID, gameDir)}, args...)...)
		cmd.Dir = gameDir
		return true, cmd.Start()
	}
	if app := macAppFor(gameID, gameDir); app != "" {
		return true, exec.Command("open", openArgs(app, args)...).Start()
	}
	exe := FindGameExeFor(gameID, gameDir)
	if exe == "" {
		return true, os.ErrNotExist
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = gameDir
	return true, cmd.Start()
}
