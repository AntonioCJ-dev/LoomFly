//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

func fatal(msg string) { fmt.Fprintln(os.Stderr, msg); os.Exit(1) }

// runWindow on Linux/macOS opens Loomfly in its own app window (Chrome, Edge, Brave, Chromium or
// Vivaldi in app mode, with a separate profile) or, without one of those, in the default browser.
// It returns — and Loomfly quits — when that window is closed.
func runWindow(url string, s *Server) {
	fmt.Println("Loomfly:", url)
	quit := make(chan struct{})
	var once sync.Once
	s.onClose = func() { once.Do(func() { close(quit) }) }
	if os.Getenv("LOOMFLY_NOBROWSER") != "" {
		<-quit
		return
	}
	open := func() *exec.Cmd {
		if exe, profile := appBrowser(s.m.dataDir); exe != "" {
			cmd := exec.Command(exe, "--app="+url, "--user-data-dir="+profile, "--class=Loomfly", "--name=Loomfly",
				"--no-first-run", "--no-default-browser-check", "--disable-features=Translate", "--window-size=1280,820")
			if cmd.Start() == nil {
				return cmd
			}
		}
		_ = OpenURL(url)
		return nil
	}
	cmd := open()
	// A second launch of Loomfly asks this one to show itself: reopen the window if it is gone.
	s.onFocus = func() {
		if time.Since(time.Unix(0, s.lastPing.Load())) > 30*time.Second {
			if c := open(); c != nil {
				cmd = c
			}
		}
	}
	waitForWindowClose(s, cmd, quit)
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill() // macOS keeps the browser running after its last window closes
	}
}

func waitForWindowClose(s *Server, cmd *exec.Cmd, quit <-chan struct{}) {
	exited := make(chan struct{})
	if cmd != nil {
		go func() { _ = cmd.Wait(); close(exited) }()
	}
	tk := time.NewTicker(time.Second)
	defer tk.Stop()
	for {
		select {
		case <-quit:
			return
		case <-exited:
			// The app window's own browser process ended (Linux). Give a reload a moment to ping.
			time.Sleep(1500 * time.Millisecond)
			if time.Since(time.Unix(0, s.lastPing.Load())) > 1500*time.Millisecond {
				return
			}
			exited = nil
		case <-tk.C:
			last, bye := s.lastPing.Load(), s.byeAt.Load()
			if bye != 0 && time.Since(time.Unix(0, bye)) > 4*time.Second {
				return // page closed and not reloaded
			}
			// Background pages ping rarely (timer throttling), so only a long silence means a crash.
			if last != 0 && time.Since(time.Unix(0, last)) > 5*time.Minute {
				return
			}
		}
	}
}

// flatpakBrowsers are the same ones as Flatpaks, the way to install them on the Steam Deck.
var flatpakBrowsers = []string{"com.google.Chrome", "org.chromium.Chromium", "com.microsoft.Edge", "com.brave.Browser", "com.vivaldi.Vivaldi"}

// appBrowser returns the browser for Loomfly's window and the folder where it keeps its things.
func appBrowser(dataDir string) (exe, profile string) {
	if exe = findAppBrowser(); exe != "" {
		return exe, filepath.Join(dataDir, "window")
	}
	if runtime.GOOS != "linux" {
		return "", ""
	}
	home, _ := os.UserHomeDir()
	for _, id := range flatpakBrowsers {
		for _, root := range []string{filepath.Join(home, ".local", "share", "flatpak"), "/var/lib/flatpak"} {
			if p := filepath.Join(root, "exports", "bin", id); fileExists(p) {
				return p, filepath.Join(home, ".var", "app", id, "loomfly") // the only place it can write in
			}
		}
	}
	return "", ""
}

// findAppBrowser returns a Chromium-based browser that supports --app windows.
func findAppBrowser() string {
	if p := os.Getenv("LOOMFLY_BROWSER"); p != "" {
		return p
	}
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		for _, app := range []string{"Google Chrome", "Microsoft Edge", "Brave Browser", "Chromium", "Vivaldi"} {
			for _, root := range []string{"/Applications", filepath.Join(home, "Applications")} {
				p := filepath.Join(root, app+".app", "Contents", "MacOS", app)
				if fileExists(p) {
					return p
				}
			}
		}
		return ""
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "microsoft-edge-stable", "brave-browser", "brave", "vivaldi", "vivaldi-stable"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}
