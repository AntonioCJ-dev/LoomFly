//go:build !windows

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// Non-Windows builds exist for development and Linux/macOS releases (the UI opens in a browser).

func DetectGamePaths() []string { return DetectGamePathsFor(GameSilksong) }

func DetectGamePathsFor(gameID string) []string {
	cfg := GetGameConfig(gameID)
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" {
			return
		}
		np, err := NormalizeGamePathFor(cfg.ID, p)
		if err != nil || seen[np] {
			return
		}
		seen[np] = true
		out = append(out, np)
	}
	addCommon := func(common string) {
		if !dirExists(common) {
			return
		}
		for _, fn := range cfg.FolderNames {
			add(filepath.Join(common, fn))
		}
		if cfg.GlobPattern != "" {
			m, _ := filepath.Glob(filepath.Join(common, cfg.GlobPattern))
			for _, p := range m {
				if nameMatchesGame(cfg.ID, filepath.Base(p)) {
					add(p)
				}
			}
		}
	}
	// Steam (native, Flatpak, Snap) and every library listed in libraryfolders.vdf.
	for _, lib := range steamLibrariesUnix() {
		addCommon(filepath.Join(lib, "steamapps", "common"))
	}
	// GOG through Heroic, Lutris and common game folders; on macOS GOG installs into /Applications.
	for _, p := range heroicInstallPaths() {
		if nameMatchesGame(cfg.ID, filepath.Base(p)) {
			add(p)
		}
	}
	for _, p := range lutrisGamePaths() {
		if nameMatchesGame(cfg.ID, p) {
			add(p)
		}
	}
	home, _ := os.UserHomeDir()
	for _, root := range []string{filepath.Join(home, "Games"), filepath.Join(home, "Games", "Heroic"), filepath.Join(home, "GOG Games"), "/Applications", filepath.Join(home, "Applications")} {
		addCommon(root)
		for _, fn := range cfg.FolderNames {
			add(filepath.Join(root, fn+".app"))
		}
	}
	return out
}

// steamLibrariesUnix lists Steam library folders on Linux and macOS.
func steamLibrariesUnix() []string {
	home, _ := os.UserHomeDir()
	var roots []string
	if runtime.GOOS == "darwin" {
		roots = []string{filepath.Join(home, "Library", "Application Support", "Steam")}
	} else {
		roots = []string{
			filepath.Join(home, ".steam", "steam"),
			filepath.Join(home, ".steam", "root"),
			filepath.Join(home, ".local", "share", "Steam"),
			filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"), // Flatpak
			filepath.Join(home, "snap", "steam", "common", ".local", "share", "Steam"),                // Snap
		}
	}
	seen := map[string]bool{}
	var libs []string
	addLib := func(p string) {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		if !seen[p] && dirExists(p) {
			seen[p] = true
			libs = append(libs, p)
		}
	}
	for _, r := range roots {
		addLib(r)
		for _, vdf := range []string{filepath.Join(r, "steamapps", "libraryfolders.vdf"), filepath.Join(r, "config", "libraryfolders.vdf")} {
			b, err := os.ReadFile(vdf)
			if err != nil {
				continue
			}
			for _, m := range vdfPathRe.FindAllStringSubmatch(string(b), -1) {
				addLib(filepath.Clean(strings.ReplaceAll(m[1], `\\`, `\`)))
			}
		}
	}
	return libs
}

// heroicInstallPaths reads Heroic Games Launcher's list of installed GOG games (native and Flatpak).
func heroicInstallPaths() []string {
	home, _ := os.UserHomeDir()
	var files []string
	for _, cfgDir := range []string{
		filepath.Join(home, ".config", "heroic"),
		filepath.Join(home, ".var", "app", "com.heroicgameslauncher.hgl", "config", "heroic"),
		filepath.Join(home, "Library", "Application Support", "heroic"),
	} {
		files = append(files, filepath.Join(cfgDir, "gog_store", "installed.json"))
	}
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var doc struct {
			Installed []struct {
				InstallPath string `json:"install_path"`
			} `json:"installed"`
		}
		if json.Unmarshal(b, &doc) == nil {
			for _, g := range doc.Installed {
				if g.InstallPath != "" {
					out = append(out, g.InstallPath)
				}
			}
		}
	}
	return out
}

// lutrisGamePaths reads the game executables from Lutris' game configs (they point inside the
// Wine prefix or at a native install).
func lutrisGamePaths() []string {
	home, _ := os.UserHomeDir()
	var out []string
	for _, dir := range []string{
		filepath.Join(home, ".config", "lutris", "games"),
		filepath.Join(home, ".local", "share", "lutris", "games"),
		filepath.Join(home, ".var", "app", "net.lutris.Lutris", "config", "lutris", "games"),
	} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			for _, m := range lutrisExeRe.FindAllStringSubmatch(string(b), -1) {
				p := strings.Trim(strings.TrimSpace(m[1]), `'"`)
				if p != "" {
					out = append(out, p)
				}
			}
		}
	}
	return out
}

var (
	vdfPathRe   = regexp.MustCompile(`"path"\s+"([^"]+)"`)
	lutrisExeRe = regexp.MustCompile(`(?m)^\s*exe:\s*(.+)$`)
)

// gameRunning looks for the game's executable among the running processes (also inside Wine or Proton).
func gameRunning(gameID, gameDir string) bool {
	exe := FindGameExeFor(gameID, gameDir)
	if exe == "" {
		return false
	}
	name := strings.TrimSuffix(filepath.Base(exe), ".app")
	if runtime.GOOS == "darwin" {
		return exec.Command("pgrep", "-f", regexp.QuoteMeta(name+".app/Contents/MacOS")).Run() == nil
	}
	return len(gamePIDs(name)) > 0
}

func gamePIDs(name string) (out []int) {
	procs, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, p := range procs {
		b, err := os.ReadFile(p)
		if err != nil || len(b) == 0 {
			continue
		}
		// the program itself, or what Wine runs: "Z:\\...\\hollow_knight.exe"
		for i, a := range strings.SplitN(string(b), "\x00", 4) {
			a = strings.ReplaceAll(a, `\`, "/")
			if strings.EqualFold(a[strings.LastIndex(a, "/")+1:], name) && (i == 0 || strings.HasSuffix(strings.ToLower(name), ".exe")) {
				if pid, err := strconv.Atoi(filepath.Base(filepath.Dir(p))); err == nil {
					out = append(out, pid)
				}
				break
			}
		}
	}
	return
}

// quitGame asks the game to end.
func quitGame(gameID, gameDir string) error {
	exe := FindGameExeFor(gameID, gameDir)
	if exe == "" {
		return os.ErrNotExist
	}
	name := strings.TrimSuffix(filepath.Base(exe), ".app")
	if runtime.GOOS == "darwin" {
		return exec.Command("osascript", "-e", `tell application "`+strings.ReplaceAll(name, `"`, "")+`" to quit`).Run()
	}
	asked := false
	for _, pid := range gamePIDs(name) {
		if syscall.Kill(pid, syscall.SIGTERM) == nil {
			asked = true
		}
	}
	if !asked {
		return os.ErrNotExist
	}
	return nil
}

// createShortcut leaves a launcher on the desktop that opens Loomfly and starts this game and profile.
func createShortcut(name, exe, play string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	desk := filepath.Join(home, "Desktop")
	if runtime.GOOS != "darwin" {
		if out, err := exec.Command("xdg-user-dir", "DESKTOP").Output(); err == nil && strings.TrimSpace(string(out)) != "" {
			desk = strings.TrimSpace(string(out))
		}
	}
	if err := os.MkdirAll(desk, 0o755); err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" {
		q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
		p := filepath.Join(desk, name+".command")
		return p, os.WriteFile(p, []byte("#!/bin/sh\nnohup "+q(exe)+" --play "+q(play)+" >/dev/null 2>&1 &\n"), 0o755)
	}
	q := func(s string) string { // quoting rules of the Desktop Entry specification
		return `"` + strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", "$", `\\$`, "%", "%%").Replace(s) + `"`
	}
	p := filepath.Join(desk, name+".desktop")
	body := "[Desktop Entry]\nType=Application\nName=" + strings.ReplaceAll(name, `\`, `\\`) + "\nExec=" + q(exe) + " --play " + q(play) + "\nIcon=loomfly\nCategories=Game;\nTerminal=false\n"
	return p, os.WriteFile(p, []byte(body), 0o755)
}

func PickGameExe(title, allFiles string) string            { return "" }
func PickGameExeFor(gameID, title, allFiles string) string { return "" }
func PickPicture(title string) string                      { return "" }
func PickModProject(title string) string                   { return "" }

func openNative(target string) error {
	if runtime.GOOS == "darwin" {
		return startAndForget(exec.Command("open", target))
	}
	return startAndForget(exec.Command("xdg-open", target))
}

func OpenURL(url string) error      { return openNative(url) }
func OpenPath(p string) error       { return openNative(p) }
func SetProtocolHandler(bool) error { return nil }
func ProtocolHandlerIsUs() bool     { return false }

func LaunchGame(gameDir string, mode string) error {
	return LaunchGameFor(GameSilksong, gameDir, mode, nil)
}

func galaxyInstalled() bool {
	return runtime.GOOS == "darwin" && dirExists("/Applications/GOG Galaxy.app")
}

func steamProgram() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	p, _ := exec.LookPath("steam")
	return p
}

func DetectStore(gameDir string) string {
	low := strings.ToLower(gameDir)
	switch {
	case gameDir == "":
		return ""
	case strings.Contains(low, "steamapps"):
		return "steam"
	case strings.Contains(low, "heroic") || strings.Contains(low, "gog") || strings.HasPrefix(gameDir, "/Applications/"):
		return "gog"
	default:
		return "other"
	}
}

func LaunchGameFor(gameID, gameDir, mode string, args []string) error {
	cfg := GetGameConfig(gameID)
	store := DetectStore(gameDir)
	steam := func() error { return launchSteam(cfg.SteamAppID, args) }
	if runsThroughWine(gameID, gameDir) {
		// Windows build: Proton starts it from Steam; Heroic/Lutris/Bottles games start from their launcher.
		if store == "steam" || mode == "steam" {
			return steam()
		}
		return errUseLauncher
	}
	switch mode {
	case "steam":
		return steam()
	case "auto":
		// Steam only runs run_bepinex.sh if it is in the launch options. Then it is the better way: it brings
		// the saves from the cloud first. If not, with BepInEx on, Loomfly starts the script itself
		// (steam_appid.txt keeps Steam features working).
		viaScript := cfg.Backend == BackendBepInEx && bepinexEnabled(gameDir) && fileExists(filepath.Join(gameDir, runScript))
		if store == "steam" && (!viaScript || steamRunsScript(cfg.SteamAppID)) {
			return steam()
		}
	}
	if ok, err := launchNative(gameID, gameDir, args); ok {
		return err
	}
	return os.ErrNotExist
}

func steamLibrariesForBrowse() []string { return steamLibrariesUnix() }

func hidden(cmd *exec.Cmd) *exec.Cmd { return cmd } // only Windows opens a console for them
