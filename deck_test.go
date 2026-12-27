//go:build linux

package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBrowserCommand(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	flatpak := filepath.Join(os.Getenv("PATH"), "flatpak")
	os.WriteFile(flatpak, []byte("#!/bin/sh\n"), 0o755)
	c := windowCommand("/x/exports/bin/com.google.Chrome", "/p", "http://u", true)
	i := slices.Index(c, "com.google.Chrome")
	if c[0] != flatpak || c[1] != "run" || i < 0 || slices.Index(c, "--filesystem=/run/udev:ro") > i || !slices.Contains(c[i:], "--app=http://u") {
		t.Errorf("without this a browser in a Flatpak doesn't see the controller: %v", c)
	}
	if !slices.Contains(c, "--password-store=basic") { // or KDE asks for the wallet's password on the first start
		t.Error(c)
	}
	if !slices.Contains(c, "--start-fullscreen") || !slices.Contains(c, "--force-device-scale-factor=1.25") {
		t.Error("small on the Deck's screen", c)
	}
	c = windowCommand("/usr/bin/chromium", "/p", "http://u", false)
	if c[0] != "/usr/bin/chromium" || slices.Contains(c, "--start-fullscreen") || slices.Contains(c, "run") {
		t.Error(c)
	}
	c = firefoxCommand("/x/exports/bin/org.mozilla.firefox", "/p", "http://u")
	if c[0] != flatpak || !slices.Contains(c, "--kiosk") || c[len(c)-1] != "http://u" {
		t.Error(c)
	}
}

// Steam gives its programs libraries of its own. What Loomfly opens must not get them.
func TestCleanSteamEnv(t *testing.T) {
	t.Setenv("LD_PRELOAD", "/home/deck/.local/share/Steam/ubuntu12_64/gameoverlayrenderer.so")
	t.Setenv("LD_LIBRARY_PATH", "/home/deck/.local/share/Steam/ubuntu12_32/x:/opt/mine")
	t.Setenv("PATH", "/home/deck/.local/share/Steam/steamrt64/pv-runtime/steam-runtime-steamrt/bin:/usr/bin")
	t.Setenv("SteamAppId", "0")
	t.Setenv("SteamGameId", "123456789012")
	t.Setenv("SteamDeck", "1")
	t.Setenv("SteamGamepadUI", "1")
	cleanSteamEnv()
	if os.Getenv("LD_PRELOAD") != "" || os.Getenv("LD_LIBRARY_PATH") != "/opt/mine" || os.Getenv("SteamAppId") != "" || os.Getenv("SteamGameId") != "" || os.Getenv("PATH") != "/usr/bin" {
		t.Error(os.Environ())
	}
	d := lookDeck()
	if !d.Deck || !d.GameMode || !d.FromSteam {
		t.Errorf("%+v", d)
	}
}

const localConfig = `"UserLocalConfigStore"
{
	"friends"
	{
		"1030300"
		{
			"name"		"} not this one {"
		}
	}
	"Software"
	{
		"Valve"
		{
			"Steam"
			{
				"apps"
				{
					"1030300"
					{
						"LastPlayed"		"1766000000"
					}
					"367520"
					{
						"cloud"
						{
							"LaunchOptions"		"not this either"
						}
						"LaunchOptions"		"mangohud %command% -popupwindow"
						"Playtime"		"3"
					}
				}
			}
		}
	}
}
`

func TestSetLaunchOptions(t *testing.T) {
	line := `"/home/deck/.config/Loomfly/steam-launch.sh" %command%`
	out, err := setLaunchOptions(localConfig, "1030300", line)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(localConfig, "\"LastPlayed\"\t\t\"1766000000\"\n", "\"LastPlayed\"\t\t\"1766000000\"\n\t\t\t\t\t\t\"LaunchOptions\"\t\t\"\\\"/home/deck/.config/Loomfly/steam-launch.sh\\\" %command%\"\n", 1)
	if out != want {
		t.Errorf("%s", out)
	}
	// what the user had is kept around it
	out, err = setLaunchOptions(localConfig, "367520", line)
	if err != nil || !strings.Contains(out, `"LaunchOptions"		"mangohud \"/home/deck/.config/Loomfly/steam-launch.sh\" %command% -popupwindow"`) || strings.Count(out, "not this either") != 1 {
		t.Errorf("%v %s", err, out)
	}
	// twice is the same as once
	if again, err := setLaunchOptions(out, "367520", line); err != nil || again != out {
		t.Error("changed again", err)
	}
	if _, err := setLaunchOptions(localConfig, "42", line); err != nil { // never played here: a new entry
		t.Error(err)
	} else if out, _ := setLaunchOptions(localConfig, "42", line); !strings.Contains(out, "\"42\"") || strings.Count(out, "{") != strings.Count(out, "}") {
		t.Error(out)
	}
	for _, bad := range []string{"", `"UserLocalConfigStore" { "Software"`, "{}"} {
		if _, err := setLaunchOptions(bad, "1", line); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	for had, want := range map[string]string{
		"": line, "-foo": line + " -foo", "./run_bepinex.sh %command%": line, `WINEDLLOVERRIDES="winhttp=n,b" %command%`: line,
		"PROTON_LOG=1 %command%": "PROTON_LOG=1 " + line, `"/old/Loomfly/steam-launch.sh" %command%`: line,
	} {
		if got := joinLaunchOptions(had, line); got != want {
			t.Errorf("%q: %q", had, got)
		}
	}
}

func TestInstallHere(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	src := filepath.Join(t.TempDir(), "Loomfly")
	os.WriteFile(src, []byte("program"), 0o755)
	for i := 0; i < 2; i++ {
		exe, desktop, err := installHere(src)
		if err != nil {
			t.Fatal(err)
		}
		if exe != filepath.Join(home, ".local/bin/Loomfly") || get(exe) != "program" || !strings.Contains(get(desktop), "Exec=\""+exe+"\"") {
			t.Error(exe, get(desktop))
		}
		if st, _ := os.Stat(exe); st.Mode().Perm()&0o111 == 0 {
			t.Error("it can't be run")
		}
		src = exe // from the installed one it stays as it is
	}
}

func TestShortcutKnown(t *testing.T) {
	ud := t.TempDir()
	if inSteamLibrary([]string{ud}, "/home/deck/.local/bin/Loomfly") {
		t.Error("nothing there")
	}
	put(t, filepath.Join(ud, "123", "config", "shortcuts.vdf"), "\x00shortcuts\x00\x000\x00\x01AppName\x00Loomfly\x00\x01Exe\x00\"/home/deck/.local/bin/Loomfly\"\x00\x08\x08")
	if !inSteamLibrary([]string{ud}, "/home/deck/.local/bin/Loomfly") {
		t.Error("it would be added twice")
	}
}

func TestPadEvents(t *testing.T) {
	p := padState{}
	ev := func(typ, code uint16, v int32) {
		b := make([]byte, 24)
		binary.LittleEndian.PutUint16(b[16:], typ)
		binary.LittleEndian.PutUint16(b[18:], code)
		binary.LittleEndian.PutUint32(b[20:], uint32(v))
		p.read(b, nil)
	}
	ev(1, 0x130, 1) // A
	ev(3, 0x10, -1) // left on the cross
	ev(3, 1, 32767) // stick down
	if got := p.String(); got != "a,left,ly=1.00" {
		t.Error(got)
	}
	ev(1, 0x130, 0)
	ev(3, 0x10, 0)
	ev(3, 1, 900) // a stick never rests at 0
	if got := p.String(); got != "" {
		t.Error(got)
	}
	ev(1, 0x133, 1) // the kernel calls "north" the one that Xbox pads label X
	ev(3, 5, 255)
	if got := p.String(); got != "rt,x" {
		t.Error(got)
	}
}

func TestReportSaysHowTheDeckIsDoing(t *testing.T) {
	m := testManager(t, GameSilksong)
	startWindowLog(m.dataDir)
	defer func() { winLog.path = "" }()
	home, _ := os.UserHomeDir()
	windowLog("window: %s/x --app=1: failed", home)
	startWindowLog(m.dataDir) // opened again
	windowLog("now")
	r := m.Report()
	if !strings.Contains(r, ": failed") || !strings.Contains(r, "now") || strings.Contains(r, home) {
		t.Error(r)
	}
}

func TestIsSteamProcess(t *testing.T) {
	for s, want := range map[string]bool{"5335 (steam) S 1 2": true, "5335 (steam) Z 1 2": false, "9 (steamwebhelper) S 1": false, "9 (a (steam) b) S 1": false, "": false} {
		if isSteamProcess(s) != want {
			t.Errorf("%q", s)
		}
	}
}

// The first browser can't start: Loomfly has to try the next one, not close.
func TestWindowTriesTheNextBrowser(t *testing.T) {
	bin, data, home := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin+":/bin:/usr/bin")
	t.Setenv("HOME", home)
	t.Setenv("LOOMFLY_NOBROWSER", "")
	bad, good := filepath.Join(bin, "chrome"), filepath.Join(bin, "firefox")
	os.WriteFile(bad, []byte("#!/bin/sh\necho no display; exit 1\n"), 0o755)
	os.WriteFile(good, []byte("#!/bin/sh\ntouch "+data+"/opened; sleep 2\n"), 0o755)
	t.Setenv("LOOMFLY_BROWSER", bad)
	old := deck
	deck = deckInfo{GameMode: true}
	defer func() { deck = old; winLog.path = "" }()
	startWindowLog(data)
	s := &Server{m: NewManager(data), token: "tok"}
	go func() {
		for !fileExists(filepath.Join(data, "opened")) {
			time.Sleep(20 * time.Millisecond)
		}
		s.lastPing.Store(time.Now().UnixNano()) // the page says it is there
	}()
	runWindow("http://127.0.0.1/x", s)
	l := get(filepath.Join(data, "loomfly.log"))
	if !fileExists(filepath.Join(data, "opened")) || !strings.Contains(l, "it closed by itself: no display") {
		t.Error(l)
	}
}
