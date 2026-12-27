//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const createNoWindow = 0x08000000

func hidden(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd
}

func regString(root registry.Key, path, name string) string {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return v
}

var vdfPathRe = regexp.MustCompile(`"path"\s+"([^"]+)"`)

func steamLibraries() []string {
	var roots []string
	for _, r := range []string{
		regString(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"),
		regString(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"),
		regString(registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath"),
		`C:\Program Files (x86)\Steam`,
		`C:\Program Files\Steam`,
	} {
		if r != "" {
			roots = append(roots, filepath.Clean(filepath.FromSlash(r)))
		}
	}
	libs := append([]string{}, roots...)
	for _, r := range roots {
		b, err := os.ReadFile(filepath.Join(r, "steamapps", "libraryfolders.vdf"))
		if err != nil {
			continue
		}
		for _, m := range vdfPathRe.FindAllStringSubmatch(string(b), -1) {
			libs = append(libs, filepath.Clean(strings.ReplaceAll(m[1], `\\`, `\`)))
		}
	}
	for c := 'C'; c <= 'Z'; c++ {
		d := string(c) + `:\`
		for _, s := range []string{"SteamLibrary", "Steam", `Games\Steam`, `Games\SteamLibrary`, `Program Files (x86)\Steam`} {
			libs = append(libs, filepath.Join(d, s))
		}
	}
	return libs
}

// DetectGamePaths searches Steam libraries, GOG and the Xbox app for Silksong.
func DetectGamePaths() []string { return DetectGamePathsFor(GameSilksong) }

// DetectGamePathsFor searches Steam libraries, GOG and the Xbox app for the specified game.
func DetectGamePathsFor(gameID string) []string {
	cfg := GetGameConfig(gameID)
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" {
			return
		}
		np, err := NormalizeGamePathFor(cfg.ID, p)
		if err != nil {
			return
		}
		k := strings.ToLower(np)
		if !seen[k] {
			seen[k] = true
			out = append(out, np)
		}
	}
	for _, lib := range steamLibraries() {
		common := filepath.Join(lib, "steamapps", "common")
		if !dirExists(common) {
			continue
		}
		for _, fn := range cfg.FolderNames {
			add(filepath.Join(common, fn))
		}
		if cfg.GlobPattern != "" {
			if m, _ := filepath.Glob(filepath.Join(common, cfg.GlobPattern)); len(m) > 0 {
				for _, p := range m {
					add(p)
				}
			}
		}
	}
	// GOG
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\GOG.com\Games`, registry.ENUMERATE_SUB_KEYS); err == nil {
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			base := `SOFTWARE\WOW6432Node\GOG.com\Games\` + n
			gn := strings.ToLower(regString(registry.LOCAL_MACHINE, base, "gameName"))
			match := cfg.GOGKeyword != "" && strings.Contains(gn, cfg.GOGKeyword)
			for _, ex := range cfg.ExeExclude {
				if strings.Contains(gn, ex) {
					match = false
				}
			}
			if match {
				add(regString(registry.LOCAL_MACHINE, base, "path"))
			}
		}
	}
	for c := 'C'; c <= 'Z'; c++ {
		d := string(c) + `:\`
		for _, fn := range cfg.FolderNames {
			add(filepath.Join(d, "XboxGames", fn, "Content"))
			add(filepath.Join(d, "GOG Games", fn))
			add(filepath.Join(d, "Program Files (x86)", "GOG Galaxy", "Games", fn))
		}
		// Match any XboxGames folder variant (e.g. "Hollow Knight - Silksong").
		if cfg.GlobPattern != "" {
			if m, _ := filepath.Glob(filepath.Join(d, "XboxGames", cfg.GlobPattern)); len(m) > 0 {
				for _, p := range m {
					low := strings.ToLower(filepath.Base(p))
					skip := false
					for _, ex := range cfg.ExeExclude {
						if strings.Contains(low, ex) {
							skip = true
							break
						}
					}
					if !skip {
						add(filepath.Join(p, "Content"))
						add(p)
					}
				}
			}
		}
	}
	return out
}

// PickGameExe opens a native file dialog and returns the chosen path ("" if cancelled).
func PickGameExe(title, allFiles string) string { return PickGameExeFor(GameSilksong, title, allFiles) }

func PickGameExeFor(gameID, title, allFiles string) string {
	return pickFile(title, GetGameConfig(gameID).Name+"|*.exe|"+allFiles+"|*.*")
}

// PickModProject asks for a mod's project or DLL.
func PickModProject(title string) string { return pickFile(title, ".csproj, .dll|*.csproj;*.dll") }

// PickPicture asks for a picture for an icon.
func PickPicture(title string) string { return pickFile(title, "PNG, JPG|*.png;*.jpg;*.jpeg") }

func pickFile(title, filter string) string {
	script := `Add-Type -AssemblyName System.Windows.Forms
$f = New-Object System.Windows.Forms.OpenFileDialog
$f.Title = $env:LOOMFLY_DLG_TITLE
$f.Filter = $env:LOOMFLY_DLG_FILTER
$owner = New-Object System.Windows.Forms.Form -Property @{TopMost=$true; ShowInTaskbar=$false}
if ($f.ShowDialog($owner) -eq 'OK') { [Console]::OutputEncoding=[Text.Encoding]::UTF8; Write-Output $f.FileName }`
	cmd := hidden(exec.Command("powershell", "-NoProfile", "-STA", "-NonInteractive", "-Command", script))
	cmd.Env = append(os.Environ(), "LOOMFLY_DLG_TITLE="+title, "LOOMFLY_DLG_FILTER="+filter)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func OpenURL(url string) error {
	return hidden(exec.Command("rundll32", "url.dll,FileProtocolHandler", url)).Start()
}

func OpenPath(p string) error {
	return exec.Command("explorer.exe", p).Start()
}

func LaunchGame(gameDir string, mode string) error {
	return LaunchGameFor(GameSilksong, gameDir, mode, nil)
}

func galaxyInstalled() bool {
	d := regString(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\GOG.com\GalaxyClient\paths`, "client")
	return d != "" && fileExists(filepath.Join(d, "GalaxyClient.exe"))
}

func steamProgram() string {
	if p := filepath.FromSlash(regString(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamExe")); fileExists(p) {
		return p
	}
	return ""
}

func DetectStore(gameDir string) string {
	low := strings.ToLower(gameDir)
	switch {
	case strings.Contains(low, "steamapps"):
		return "steam"
	case strings.Contains(low, "xboxgames") || fileExists(filepath.Join(gameDir, "gamelaunchhelper.exe")) || fileExists(filepath.Join(filepath.Dir(gameDir), "gamelaunchhelper.exe")):
		return "xbox"
	case strings.Contains(low, "gog games") || strings.Contains(low, "gog galaxy"):
		return "gog"
	case gameDir == "":
		return ""
	default:
		return "other"
	}
}

func LaunchGameFor(gameID, gameDir, mode string, args []string) error {
	cfg := GetGameConfig(gameID)
	store := DetectStore(gameDir)
	if mode == "steam" || (mode == "auto" && store == "steam") {
		return launchSteam(cfg.SteamAppID, args)
	}
	// PC Game Pass / Microsoft Store games require gamelaunchhelper.exe when present.
	if mode == "auto" && store == "xbox" {
		for _, cand := range []string{
			filepath.Join(gameDir, "gamelaunchhelper.exe"),
			filepath.Join(filepath.Dir(gameDir), "gamelaunchhelper.exe"),
		} {
			if fileExists(cand) {
				cmd := exec.Command(cand)
				cmd.Dir = filepath.Dir(cand)
				return cmd.Start()
			}
		}
	}
	exe := FindGameExeFor(cfg.ID, gameDir)
	if exe == "" {
		return os.ErrNotExist
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = gameDir
	return cmd.Start()
}

// SetProtocolHandler registers Loomfly for the "Install with Mod Manager" button on Thunderstore (ror2mm://).
func SetProtocolHandler(on bool) error {
	const base = `Software\Classes\ror2mm`
	if !on {
		_ = registry.DeleteKey(registry.CURRENT_USER, base+`\shell\open\command`)
		_ = registry.DeleteKey(registry.CURRENT_USER, base+`\shell\open`)
		_ = registry.DeleteKey(registry.CURRENT_USER, base+`\shell`)
		_ = registry.DeleteKey(registry.CURRENT_USER, base+`\DefaultIcon`)
		return registry.DeleteKey(registry.CURRENT_USER, base)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, base, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	_ = k.SetStringValue("", "URL:Loomfly (Thunderstore)")
	_ = k.SetStringValue("URL Protocol", "")
	k.Close()
	if ik, _, err := registry.CreateKey(registry.CURRENT_USER, base+`\DefaultIcon`, registry.ALL_ACCESS); err == nil {
		_ = ik.SetStringValue("", `"`+exe+`",0`)
		ik.Close()
	}
	ck, _, err := registry.CreateKey(registry.CURRENT_USER, base+`\shell\open\command`, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer ck.Close()
	return ck.SetStringValue("", `"`+exe+`" "%1"`)
}

// gameRunning looks for the game's executable among the running processes.
func gameRunning(gameID, gameDir string) bool {
	exe := FindGameExeFor(gameID, gameDir)
	return exe != "" && len(gamePIDs(filepath.Base(exe))) > 0
}

func gamePIDs(exe string) map[uint32]bool {
	out := map[uint32]bool{}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), exe) {
			out[e.ProcessID] = true
		}
	}
	return out
}

var quitting struct { // Windows keeps every callback for ever: there is only one
	sync.Mutex
	pids  map[uint32]bool
	asked bool
}

var quitWindow = syscall.NewCallback(func(h syscall.Handle, _ uintptr) uintptr {
	var pid uint32
	_, _ = windows.GetWindowThreadProcessId(windows.HWND(h), &pid)
	if quitting.pids[pid] && windows.IsWindowVisible(windows.HWND(h)) {
		const wmClose = 0x0010
		_, _, _ = user32.NewProc("PostMessageW").Call(uintptr(h), wmClose, 0, 0)
		quitting.asked = true
	}
	return 1
})

// quitGame asks the game's window to close, as its X or Alt+F4 do.
func quitGame(gameID, gameDir string) error {
	quitting.Lock()
	defer quitting.Unlock()
	quitting.pids, quitting.asked = gamePIDs(filepath.Base(FindGameExeFor(gameID, gameDir))), false
	_, _, _ = user32.NewProc("EnumWindows").Call(quitWindow, 0)
	if !quitting.asked {
		return os.ErrNotExist
	}
	return nil
}

// createShortcut leaves a .lnk on the desktop that opens Loomfly and starts this game and profile.
func createShortcut(name, exe, play string) (string, error) {
	const script = `$d = [Environment]::GetFolderPath('Desktop')
$p = Join-Path $d ($env:LOOMFLY_LNK_NAME + '.lnk')
$s = (New-Object -ComObject WScript.Shell).CreateShortcut($p)
$s.TargetPath = $env:LOOMFLY_LNK_EXE
$s.Arguments = '--play "' + $env:LOOMFLY_LNK_PLAY + '"'
$s.WorkingDirectory = Split-Path $env:LOOMFLY_LNK_EXE
$s.IconLocation = $env:LOOMFLY_LNK_EXE + ',0'
$s.Save()
[Console]::OutputEncoding=[Text.Encoding]::UTF8; Write-Output $p`
	cmd := hidden(exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'\n"+script))
	cmd.Env = append(os.Environ(), "LOOMFLY_LNK_NAME="+name, "LOOMFLY_LNK_EXE="+exe, "LOOMFLY_LNK_PLAY="+strings.ReplaceAll(play, `"`, ""))
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func ProtocolHandlerIsUs() bool {
	exe, _ := os.Executable()
	v := regString(registry.CURRENT_USER, `Software\Classes\ror2mm\shell\open\command`, "")
	return exe != "" && strings.Contains(strings.ToLower(v), strings.ToLower(exe))
}

func steamLibrariesForBrowse() []string {
	var out []string
	for _, l := range steamLibraries() {
		if dirExists(filepath.Join(l, "steamapps", "common")) {
			out = append(out, l)
		}
	}
	return out
}

func detach(*exec.Cmd) {}

func appBrowser(string) (exe, profile string) { return "", "" }

func findFirefox() string { return "" }
