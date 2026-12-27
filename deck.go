package main

import (
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// The Steam Deck, and any other computer used from Steam's Game Mode.
//
// There Loomfly is one more entry of the library: it fills the screen, it is used with the controller and it can't
// count on a desktop around it. Everything that needs one is done before, from desktop mode, with one button.

//go:embed packaging/icon256.png
var iconPNG []byte

type deckInfo struct {
	Deck      bool   `json:"deck"`     // a Steam Deck, or something with SteamOS
	GameMode  bool   `json:"gameMode"` // inside Steam's full screen interface
	FromSteam bool   `json:"-"`        // Steam started Loomfly, so it can't be closed meanwhile
	OS        string `json:"-"`
}

// deck is found out once, before the variables that Steam sets are taken away.
var deck deckInfo

func lookDeck() deckInfo {
	d := deckInfo{FromSteam: steamStarted}
	if runtime.GOOS != "linux" {
		return d
	}
	b, _ := os.ReadFile("/etc/os-release")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			d.OS = strings.Trim(v, `"`)
		}
	}
	if v, ok := osReleaseValue(string(b), "VERSION_ID"); ok && !strings.Contains(d.OS, v) {
		d.OS += " " + v
	}
	id, _ := osReleaseValue(string(b), "ID")
	board, _ := os.ReadFile("/sys/devices/virtual/dmi/id/board_name")
	name := strings.TrimSpace(string(board))
	d.Deck = os.Getenv("SteamDeck") == "1" || id == "steamos" || name == "Jupiter" || name == "Galileo"
	d.GameMode = os.Getenv("SteamGamepadUI") == "1" || strings.EqualFold(os.Getenv("XDG_CURRENT_DESKTOP"), "gamescope")
	return d
}

func osReleaseValue(s, key string) (string, bool) {
	for _, l := range strings.Split(s, "\n") {
		if v, ok := strings.CutPrefix(l, key+"="); ok {
			return strings.Trim(strings.TrimSpace(v), `"`), true
		}
	}
	return "", false
}

var steamStarted bool

// cleanSteamEnv leaves Steam's own libraries and marks out of whatever Loomfly opens: a browser with them may not
// start, and the game would seem to be part of Loomfly.
func cleanSteamEnv() {
	if os.Getenv("SteamGameId") != "" || os.Getenv("SteamClientLaunch") != "" {
		steamStarted = true
	}
	for _, k := range []string{"LD_PRELOAD", "LD_LIBRARY_PATH"} {
		sep := ":"
		if k == "LD_PRELOAD" {
			sep = " "
		}
		keep := []string{}
		for _, p := range strings.Split(strings.ReplaceAll(os.Getenv(k), " ", ":"), ":") {
			if low := strings.ToLower(p); p != "" && !strings.Contains(low, "steam") && !strings.Contains(low, "gameoverlayrenderer") {
				keep = append(keep, p)
			}
		}
		if len(keep) == 0 {
			_ = os.Unsetenv(k)
		} else {
			_ = os.Setenv(k, strings.Join(keep, sep))
		}
	}
	path := []string{}
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		if !strings.Contains(p, "/steam-runtime") && !strings.Contains(p, "/steamrt") {
			path = append(path, p)
		}
	}
	_ = os.Setenv("PATH", strings.Join(path, string(os.PathListSeparator)))
	for _, k := range []string{"SteamAppId", "SteamGameId", "SteamOverlayGameId", "SteamClientLaunch", "SteamEnv", "STEAM_COMPAT_DATA_PATH", "STEAM_COMPAT_CLIENT_INSTALL_PATH"} {
		_ = os.Unsetenv(k)
	}
}

// ---------------------------------------------------------------- in Steam's library

const desktopEntry = `[Desktop Entry]
Type=Application
Name=Loomfly
Comment=Mod manager for Hollow Knight and Hollow Knight: Silksong
Exec="{exe}"
Icon={icon}
Terminal=false
Categories=Game;Utility;
StartupWMClass=Loomfly
`

// installHere puts Loomfly where a download can't be deleted by mistake, with an entry in the menu.
func installHere(src string) (exe, desktop string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	exe = filepath.Join(home, ".local", "bin", "Loomfly")
	icon := filepath.Join(home, ".local", "share", "icons", "hicolor", "256x256", "apps", "loomfly.png")
	desktop = filepath.Join(home, ".local", "share", "applications", "loomfly.desktop")
	for _, p := range []string{exe, icon, desktop} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return "", "", err
		}
	}
	if a, err1 := os.Stat(src); err1 != nil {
		return "", "", err1
	} else if b, err2 := os.Stat(exe); err2 != nil || !os.SameFile(a, b) {
		data, err := os.ReadFile(src)
		if err != nil {
			return "", "", err
		}
		tmp := exe + ".new" // the one there may be running
		if err := os.WriteFile(tmp, data, 0o755); err != nil {
			return "", "", err
		}
		if err := os.Rename(tmp, exe); err != nil {
			return "", "", err
		}
	}
	if err := os.WriteFile(icon, iconPNG, 0o644); err != nil {
		return "", "", err
	}
	return exe, desktop, os.WriteFile(desktop, []byte(strings.NewReplacer("{exe}", exe, "{icon}", icon).Replace(desktopEntry)), 0o755)
}

func steamUserdata() []string {
	out := []string{}
	for _, l := range steamLibrariesForBrowse() {
		if d := filepath.Join(l, "userdata"); dirExists(d) {
			out = append(out, d)
		}
	}
	return out
}

// inSteamLibrary looks for Loomfly among the entries that aren't from Steam.
func inSteamLibrary(userdata []string, exe string) bool {
	for _, d := range userdata {
		files, _ := filepath.Glob(filepath.Join(d, "*", "config", "shortcuts.vdf"))
		for _, f := range files {
			if b, err := os.ReadFile(f); err == nil && strings.Contains(string(b), exe) {
				return true
			}
		}
	}
	return false
}

// addToSteam does what "Add to Steam" does in SteamOS: Steam has to be open.
func addToSteam(desktop string) error {
	if p, err := exec.LookPath("steamos-add-to-steam"); err == nil {
		return exec.Command(p, desktop).Run()
	}
	if err := os.WriteFile(filepath.Join(os.TempDir(), "addnonsteamgamefile"), nil, 0o644); err != nil {
		return err
	}
	return OpenURL("steam://addnonsteamgame/" + pathEscapeAll(desktop))
}

func pathEscapeAll(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(strconv.FormatInt(int64(c)+256, 16)[1:]))
		}
	}
	return b.String()
}

const deckBrowser = "org.chromium.Chromium"

// installBrowser adds Chromium for this user only: it asks for no password.
func installBrowser(say func(string)) error {
	fp, err := exec.LookPath("flatpak")
	if err != nil {
		return err
	}
	say("Flathub")
	_ = exec.Command(fp, "remote-add", "--user", "--if-not-exists", "flathub", "https://dl.flathub.org/repo/flathub.flatpakrepo").Run()
	say("Chromium")
	out, err := exec.Command(fp, "install", "--user", "--noninteractive", "--or-update", "flathub", deckBrowser).CombinedOutput()
	windowLog("flatpak install: %v %s", err, tail(string(out), 1500))
	return err
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// PrepareGameMode leaves everything ready to use Loomfly from Steam's Game Mode.
func (m *Manager) PrepareGameMode() error {
	m.beginTask(m.L("taskDeck"))
	err := func() error {
		if runtime.GOOS != "linux" {
			return errors.New("only on Linux")
		}
		src, err := ownExe()
		if err != nil {
			return err
		}
		exe, desktop, err := installHere(src)
		if err != nil {
			return m.Lerr(err, "deckCopy")
		}
		_ = writeSteamScript(m.dataDir, exe)
		if e, _ := appBrowser(m.dataDir); e == "" {
			if err := installBrowser(func(s string) { m.taskStep(m.L("deckBrowser", s), -1) }); err != nil && findFirefox() == "" { // Firefox will do
				return m.Lerr(err, "deckBrowserFailed")
			}
		}
		if !inSteamLibrary(steamUserdata(), exe) {
			m.taskStep(m.L("deckSteam"), -1)
			if err := addToSteam(desktop); err != nil {
				return m.Lerr(err, "deckSteamFailed")
			}
			for i := 0; i < 20 && !inSteamLibrary(steamUserdata(), exe); i++ {
				time.Sleep(500 * time.Millisecond)
			}
		}
		return nil
	}()
	windowLog("prepare: %v", err)
	m.endTask(err)
	return err
}

// GameModeReady: Loomfly is already in Steam's library and has a browser for its window.
func (m *Manager) GameModeReady() bool {
	home, _ := os.UserHomeDir()
	exe := filepath.Join(home, ".local", "bin", "Loomfly")
	b, _ := appBrowser(m.dataDir)
	return (b != "" || findFirefox() != "") && fileExists(exe) && inSteamLibrary(steamUserdata(), exe)
}

// ---------------------------------------------------------------- the game's launch options

var errVDF = errors.New("Steam's settings can't be understood")

// vdfBlock is where a block's content starts and ends in the text.
type vdfBlock struct{ from, to int }

// vdfFind goes down a path of keys. missing is the first key that isn't there, inside the block returned.
func vdfFind(s string, at vdfBlock, path []string) (b vdfBlock, missing int, err error) {
	for n, want := range path {
		found := false
		i := at.from
		for i < at.to {
			k, v, sub, next, err := vdfNext(s, i, at.to)
			if err != nil {
				return at, 0, err
			}
			if next < 0 {
				break
			}
			if sub != nil && strings.EqualFold(k, want) {
				at, found = *sub, true
				break
			}
			_ = v
			i = next
		}
		if !found {
			return at, n, nil
		}
	}
	return at, len(path), nil
}

// vdfNext reads a key with its value (its place, with the quotes) or its block. next is -1 at the end.
func vdfNext(s string, i, end int) (key string, val *vdfBlock, sub *vdfBlock, next int, err error) {
	space := func() {
		for i < end {
			if s[i] == '/' && i+1 < end && s[i+1] == '/' {
				for i < end && s[i] != '\n' {
					i++
				}
			} else if strings.IndexByte(" \t\r\n", s[i]) >= 0 {
				i++
			} else {
				return
			}
		}
	}
	quoted := func() (vdfBlock, bool) {
		if i >= end || s[i] != '"' {
			return vdfBlock{}, false
		}
		from := i
		for i++; i < end; i++ {
			if s[i] == '\\' {
				i++
			} else if s[i] == '"' {
				i++
				return vdfBlock{from, i}, true
			}
		}
		return vdfBlock{}, false
	}
	space()
	if i >= end {
		return "", nil, nil, -1, nil
	}
	k, ok := quoted()
	if !ok {
		return "", nil, nil, 0, errVDF
	}
	key = s[k.from+1 : k.to-1]
	space()
	if v, ok := quoted(); ok {
		return key, &v, nil, i, nil
	}
	if i >= end || s[i] != '{' {
		return "", nil, nil, 0, errVDF
	}
	from := i + 1
	for i, depth := i, 0; i < end; i++ {
		switch s[i] {
		case '"':
			for i++; i < end && s[i] != '"'; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return key, nil, &vdfBlock{from, i}, i + 1, nil
			}
		}
	}
	return "", nil, nil, 0, errVDF
}

var vdfEscape, vdfUnescape = strings.NewReplacer(`\`, `\\`, `"`, `\"`), strings.NewReplacer(`\\`, `\`, `\"`, `"`)

var (
	oldLineRe = regexp.MustCompile(`"[^"]*` + regexp.QuoteMeta(steamFile) + `"\s*`)
	winhttpRe = regexp.MustCompile(`WINEDLLOVERRIDES=("[^"]*winhttp[^"]*"|\S*winhttp\S*)\s*`)
)

// joinLaunchOptions adds Loomfly's line to what the user has, in place of the ones it makes unnecessary.
func joinLaunchOptions(had, line string) string {
	had = oldLineRe.ReplaceAllString(had, "")
	had = winhttpRe.ReplaceAllString(had, "")
	had = strings.TrimSpace(strings.ReplaceAll(had, "./"+runScript+" ", ""))
	if had == "" {
		return line
	}
	if strings.Contains(had, "%command%") {
		return strings.Replace(had, "%command%", line, 1)
	}
	return line + " " + had
}

// setLaunchOptions changes that one value in Steam's localconfig.vdf and nothing else.
func setLaunchOptions(text, appID, line string) (string, error) {
	path := []string{"UserLocalConfigStore", "Software", "Valve", "Steam", "apps", appID}
	b, n, err := vdfFind(text, vdfBlock{0, len(text)}, path)
	if err != nil || n < 4 {
		return "", errVDF
	}
	indent := strings.Repeat("\t", n)
	entry := func(at string, value string) string {
		return at + "\"LaunchOptions\"\t\t\"" + vdfEscape.Replace(value) + "\"\n"
	}
	insert := func(s string) string { // before the line with the closing brace
		at := b.to
		for at > b.from && strings.IndexByte(" \t", text[at-1]) >= 0 {
			at--
		}
		return text[:at] + s + text[at:]
	}
	if n < len(path) {
		in, out := "", ""
		for i := n; i < len(path); i++ {
			tabs := strings.Repeat("\t", i)
			in += tabs + "\"" + path[i] + "\"\n" + tabs + "{\n"
			out = tabs + "}\n" + out
		}
		return insert(in + entry(strings.Repeat("\t", len(path)), line) + out), nil
	}
	for i := b.from; i < b.to; {
		k, v, _, next, err := vdfNext(text, i, b.to)
		if err != nil {
			return "", err
		}
		if next < 0 {
			break
		}
		if v != nil && strings.EqualFold(k, "LaunchOptions") {
			had := vdfUnescape.Replace(text[v.from+1 : v.to-1])
			return text[:v.from] + "\"" + vdfEscape.Replace(joinLaunchOptions(had, line)) + "\"" + text[v.to:], nil
		}
		i = next
	}
	return insert(entry(indent, line)), nil
}

func newestLocalConfig(userdata []string) string {
	best, when := "", time.Time{}
	for _, d := range userdata {
		files, _ := filepath.Glob(filepath.Join(d, "*", "config", "localconfig.vdf"))
		for _, f := range files {
			if st, err := os.Stat(f); err == nil && st.ModTime().After(when) {
				best, when = f, st.ModTime()
			}
		}
	}
	return best
}

// steamRunning looks for its process. The file with its number isn't enough: Steam takes it away a few seconds before
// it has written everything.
func steamRunning() bool {
	dirs, _ := filepath.Glob("/proc/[0-9]*")
	for _, d := range dirs {
		if b, err := os.ReadFile(filepath.Join(d, "stat")); err == nil && isSteamProcess(string(b)) {
			return true
		}
	}
	return false
}

// isSteamProcess reads a line of /proc/<pid>/stat: number (name) state…
func isSteamProcess(stat string) bool {
	i, j := strings.IndexByte(stat, '('), strings.LastIndexByte(stat, ')')
	if i < 0 || j < i || j+2 >= len(stat) {
		return false
	}
	return stat[i+1:j] == "steam" && stat[j+2] != 'Z' // not one that has already ended
}

// CanSetSteamLine: only from a desktop, because Steam has to be closed for a moment (it writes that file at the end).
func (m *Manager) CanSetSteamLine() bool {
	return m.steamLine() != "" && !deck.GameMode && !deck.FromSteam && steamProgram() != "" && newestLocalConfig(steamUserdata()) != ""
}

// SetSteamLine closes Steam, writes the line for the games given and opens Steam again.
func (m *Manager) SetSteamLine() error {
	if !m.CanSetSteamLine() {
		return m.Lerr(nil, "steamLineNo")
	}
	if m.anyGameOpen() {
		return m.Lerr(nil, "closeGameFirst")
	}
	m.beginTask(m.L("taskSteamLine"))
	err := m.setSteamLine()
	windowLog("steam line: %v", err)
	m.endTask(err)
	return err
}

func (m *Manager) setSteamLine() error {
	steam, line, app := steamProgram(), m.steamLine(), m.activeGame().SteamAppID
	was := steamRunning()
	if was {
		m.taskStep(m.L("steamCloses"), -1)
		if err := startAndForget(exec.Command(steam, "-shutdown")); err != nil {
			return m.Lerr(err, "steamLineFailed")
		}
		for end := time.Now().Add(90 * time.Second); steamRunning(); time.Sleep(300 * time.Millisecond) {
			if time.Now().After(end) {
				return m.Lerr(nil, "steamLineFailed")
			}
		}
		time.Sleep(time.Second) // its last writes
	}
	if was {
		defer func() {
			m.taskStep(m.L("steamOpens"), -1)
			c := exec.Command(steam)
			detach(c)
			if c.Start() == nil {
				go func() { _ = c.Wait() }()
			}
		}()
	}
	f := newestLocalConfig(steamUserdata())
	b, err := os.ReadFile(f)
	if err != nil {
		return m.Lerr(err, "steamLineFailed")
	}
	out, err := setLaunchOptions(string(b), app, line)
	if err != nil {
		return m.Lerr(err, "steamLineFailed")
	}
	if err := os.WriteFile(f+".loomfly", b, 0o600); err != nil {
		return m.Lerr(err, "steamLineFailed")
	}
	mode := os.FileMode(0o644)
	if st, err := os.Stat(f); err == nil {
		mode = st.Mode().Perm()
	}
	tmp := f + ".new"
	if err := os.WriteFile(tmp, []byte(out), mode); err != nil {
		return m.Lerr(err, "steamLineFailed")
	}
	if err := os.Rename(tmp, f); err != nil {
		return m.Lerr(err, "steamLineFailed")
	}
	return nil
}
