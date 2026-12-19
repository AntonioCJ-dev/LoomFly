//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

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
func DetectGamePaths() []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" {
			return
		}
		np, err := NormalizeGamePath(p)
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
		add(filepath.Join(common, "Hollow Knight Silksong"))
		if m, _ := filepath.Glob(filepath.Join(common, "*Silksong*")); len(m) > 0 {
			for _, p := range m {
				add(p)
			}
		}
	}
	// GOG
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\GOG.com\Games`, registry.ENUMERATE_SUB_KEYS); err == nil {
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			base := `SOFTWARE\WOW6432Node\GOG.com\Games\` + n
			if strings.Contains(strings.ToLower(regString(registry.LOCAL_MACHINE, base, "gameName")), "silksong") {
				add(regString(registry.LOCAL_MACHINE, base, "path"))
			}
		}
	}
	for c := 'C'; c <= 'Z'; c++ {
		d := string(c) + `:\`
		add(filepath.Join(d, "XboxGames", "Hollow Knight Silksong", "Content"))
		add(filepath.Join(d, "XboxGames", "Hollow Knight- Silksong", "Content"))
		add(filepath.Join(d, "GOG Games", "Hollow Knight Silksong"))
		add(filepath.Join(d, "Program Files (x86)", "GOG Galaxy", "Games", "Hollow Knight Silksong"))
	}
	return out
}

// PickGameExe opens a native file dialog and returns the chosen path ("" if cancelled).
func PickGameExe(title, allFiles string) string {
	script := `Add-Type -AssemblyName System.Windows.Forms
$f = New-Object System.Windows.Forms.OpenFileDialog
$f.Title = $env:LOOMFLY_DLG_TITLE
$f.Filter = 'Hollow Knight Silksong|*.exe|' + $env:LOOMFLY_DLG_ALL + '|*.*'
$owner = New-Object System.Windows.Forms.Form -Property @{TopMost=$true; ShowInTaskbar=$false}
if ($f.ShowDialog($owner) -eq 'OK') { [Console]::OutputEncoding=[Text.Encoding]::UTF8; Write-Output $f.FileName }`
	cmd := hidden(exec.Command("powershell", "-NoProfile", "-STA", "-NonInteractive", "-Command", script))
	cmd.Env = append(os.Environ(), "LOOMFLY_DLG_TITLE="+title, "LOOMFLY_DLG_ALL="+allFiles)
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
	steam := strings.Contains(strings.ToLower(gameDir), `steamapps`)
	if mode == "steam" || (mode == "auto" && steam) {
		return OpenURL("steam://rungameid/1030300")
	}
	exe := FindGameExe(gameDir)
	if exe == "" {
		return os.ErrNotExist
	}
	cmd := exec.Command(exe)
	cmd.Dir = gameDir
	return cmd.Start()
}

func PlayerLogPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "AppData", "LocalLow", "Team Cherry", "Hollow Knight Silksong", "Player.log")
}

func SavesPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "AppData", "LocalLow", "Team Cherry", "Hollow Knight Silksong")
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

func ProtocolHandlerIsUs() bool {
	exe, _ := os.Executable()
	v := regString(registry.CURRENT_USER, `Software\Classes\ror2mm\shell\open\command`, "")
	return exe != "" && strings.Contains(strings.ToLower(v), strings.ToLower(exe))
}
