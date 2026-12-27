//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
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
	run := func(args []string) *exec.Cmd {
		cmd := exec.Command(args[0], args[1:]...)
		out, _ := os.OpenFile(filepath.Join(s.m.dataDir, "browser.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		cmd.Stdout, cmd.Stderr = out, out
		err := cmd.Start()
		windowLog("window: %s: %v", strings.ReplaceAll(strings.Join(args, " "), s.token, "…"), err)
		if err != nil {
			return nil
		}
		return cmd
	}
	open := func() *exec.Cmd {
		for _, args := range windowCommands(s.m.dataDir, url, deck.GameMode) {
			cmd := run(args)
			if cmd == nil {
				continue
			}
			if s.lastPing.Load() != 0 { // it has worked before: another window
				return cmd
			}
			// A browser that can't start ends at once, and there is nobody to tell it: the next one.
			gone := make(chan struct{})
			go func() { _ = cmd.Wait(); close(gone) }()
			for i := 0; i < 80 && s.lastPing.Load() == 0; i++ {
				select {
				case <-gone:
					i = 80
				case <-time.After(250 * time.Millisecond):
				}
			}
			select {
			case <-gone:
				if s.lastPing.Load() == 0 {
					b, _ := os.ReadFile(filepath.Join(s.m.dataDir, "browser.log"))
					windowLog("window: it closed by itself: %s", tail(strings.ReplaceAll(strings.TrimSpace(string(b)), s.token, "…"), 700))
					continue
				}
			default:
			}
			s.window = gone
			return cmd
		}
		windowLog("window: the default browser")
		_ = OpenURL(url)
		return nil
	}
	windowLog("%s %s · %+v · desktop %q · display %q wayland %q", appTitle, appVersion, deck, os.Getenv("XDG_CURRENT_DESKTOP"), os.Getenv("DISPLAY"), os.Getenv("WAYLAND_DISPLAY"))
	offerBrowser(s.m)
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
	if s.window != nil {
		exited = s.window
	} else if cmd != nil {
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

// windowCommands are the ways to show Loomfly here, the best one first.
func windowCommands(dataDir, url string, full bool) (out [][]string) {
	if exe, profile := appBrowser(dataDir); exe != "" {
		c := windowCommand(exe, profile, url, full)
		out = append(out, c)
		if c[0] != exe { // without what was added to see the controller, which Loomfly also reads itself
			out = append(out, append([]string{exe}, c[len(flatpakRun(exe)):]...))
		}
	}
	if ff := findFirefox(); ff != "" && full {
		c := firefoxCommand(ff, firefoxProfile(dataDir, ff), url)
		out = append(out, c)
		if c[0] != ff {
			out = append(out, append([]string{ff}, c[len(flatpakRun(ff)):]...))
		}
	}
	return out
}

// windowCommand is how a Chromium-based browser shows Loomfly as a program of its own.
func windowCommand(exe, profile, url string, full bool) []string {
	args := append(flatpakRun(exe), "--app="+url, "--user-data-dir="+profile, "--class=Loomfly", "--name=Loomfly",
		"--no-first-run", "--no-default-browser-check", "--disable-features=Translate", "--password-store=basic")
	if full { // the Deck's screen is small and Loomfly is used from further away
		return append(args, "--window-size=1280,800", "--start-fullscreen", "--force-device-scale-factor=1.25")
	}
	return append(args, "--window-size=1280,820")
}

// flatpakRun starts a browser that is in a Flatpak letting it see the controllers: without the system's list of
// devices it doesn't find them.
func flatpakRun(exe string) []string {
	id := filepath.Base(exe)
	fp, err := exec.LookPath("flatpak")
	if err != nil || !strings.Contains(exe, "/exports/bin/") {
		return []string{exe}
	}
	return []string{fp, "run", "--filesystem=/run/udev:ro", "--device=all", id}
}

const firefoxFlatpak = "org.mozilla.firefox"

func findFirefox() string {
	if p, err := exec.LookPath("firefox"); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	for _, root := range []string{filepath.Join(home, ".local", "share", "flatpak"), "/var/lib/flatpak"} {
		if p := filepath.Join(root, "exports", "bin", firefoxFlatpak); fileExists(p) {
			return p
		}
	}
	return ""
}

func firefoxCommand(exe, profile, url string) []string {
	return append(flatpakRun(exe), "--no-remote", "--profile", profile, "--kiosk", url)
}

// firefoxProfile is a folder only for Loomfly, without the welcome pages.
func firefoxProfile(dataDir, exe string) string {
	p := filepath.Join(dataDir, "window-firefox")
	if strings.HasSuffix(exe, firefoxFlatpak) {
		home, _ := os.UserHomeDir()
		p = filepath.Join(home, ".var", "app", firefoxFlatpak, "loomfly")
	} else if fileExists("/snap/bin/firefox") { // it can't see hidden folders
		home, _ := os.UserHomeDir()
		p = filepath.Join(home, "snap", "firefox", "common", "loomfly")
	}
	_ = os.MkdirAll(p, 0o755)
	_ = os.WriteFile(filepath.Join(p, "user.js"), []byte(`user_pref("browser.aboutwelcome.enabled", false);
user_pref("browser.preonboarding.enabled", false);
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("datareporting.policy.dataSubmissionPolicyBypassNotification", true);
user_pref("layout.css.devPixelsPerPx", "1.25");
`), 0o644)
	return p
}

// offerBrowser: a Steam Deck comes without a browser, and without one there is nothing to see.
func offerBrowser(m *Manager) {
	if e, _ := appBrowser(m.dataDir); !deck.Deck || e != "" {
		return
	}
	ask, err := exec.LookPath("kdialog")
	if _, err2 := exec.LookPath("flatpak"); err != nil || err2 != nil {
		return
	}
	if exec.Command(ask, "--title", "Loomfly", "--yesno", m.L("deckAskBrowser")).Run() != nil {
		return
	}
	wait := exec.Command(ask, "--title", "Loomfly", "--msgbox", m.L("deckBrowserWait"))
	_ = wait.Start()
	err = installBrowser(func(string) {})
	if wait.Process != nil {
		_ = wait.Process.Kill()
		_ = wait.Wait()
	}
	if err != nil {
		_ = exec.Command(ask, "--title", "Loomfly", "--error", m.L("deckBrowserFailed")).Run()
	}
}

// detach lets a program live on when Loomfly closes.
func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
