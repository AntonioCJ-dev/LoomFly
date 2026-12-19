//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Non-Windows builds exist for development and testing (the UI opens in a browser).

func DetectGamePaths() []string {
	home, _ := os.UserHomeDir()
	var out []string
	for _, p := range []string{
		filepath.Join(home, ".steam", "steam", "steamapps", "common", "Hollow Knight Silksong"),
		filepath.Join(home, ".local", "share", "Steam", "steamapps", "common", "Hollow Knight Silksong"),
	} {
		if np, err := NormalizeGamePath(p); err == nil {
			out = append(out, np)
		}
	}
	return out
}

func PickGameExe(title, allFiles string) string { return "" }

func OpenURL(url string) error      { return exec.Command("xdg-open", url).Start() }
func OpenPath(p string) error       { return exec.Command("xdg-open", p).Start() }
func SetProtocolHandler(bool) error { return nil }
func ProtocolHandlerIsUs() bool     { return false }

func LaunchGame(gameDir string, mode string) error {
	if mode != "direct" {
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
	return filepath.Join(home, ".config", "unity3d", "Team Cherry", "Hollow Knight Silksong", "Player.log")
}

func SavesPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "unity3d", "Team Cherry", "Hollow Knight Silksong")
}
