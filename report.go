package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// A text to paste where someone can help: a mod's author or the community. In English, whatever the
// language of the interface, and without anything that says who wrote it.

var (
	userDirRe     = regexp.MustCompile(`(?i)([\\/])(users|home|documents and settings)([\\/]+)[^\\/\r\n"'<>|:]+`)
	steamIDRe     = regexp.MustCompile(`\b7656119\d{10}\b`)
	savesIDRe     = regexp.MustCompile(`(?i)(Silksong[\\/]+)\d{5,}`)
	gameVerRe     = regexp.MustCompile(`\b[12]\.\d{1,2}\.\d{4,6}(?:\.\d{1,5})?\b`)
	codeVerRe     = regexp.MustCompile(`1\x00\.\x00\d\x00\.\x00(?:\d\x00){1,3}\.\x00(?:\d\x00){4,6}`)
	bepVerRe      = regexp.MustCompile(`BepInEx\] BepInEx (\d[\d.]+) - `)
	maxReportMods = 200
)

func scrub(s string) string {
	s = userDirRe.ReplaceAllString(s, "$1$2$3…")
	s = steamIDRe.ReplaceAllString(s, "…")
	s = savesIDRe.ReplaceAllString(s, "$1…")
	if h, err := os.UserHomeDir(); err == nil && len(h) > 3 {
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}

// gameVersion is the number the game shows in its menu, "" if it isn't where Unity keeps it.
func gameVersion(gameID, dir string) string {
	managed := managedDir(gameID, dir)
	if managed == "" {
		return ""
	}
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(managed), "globalgamemanagers")); err == nil {
		if v := gameVerRe.Find(b); v != nil {
			return string(v)
		}
	}
	// Hollow Knight has it only in its code, as UTF-16
	if b, err := os.ReadFile(filepath.Join(managed, "Assembly-CSharp.dll")); err == nil {
		if v := codeVerRe.Find(b); v != nil {
			return strings.ReplaceAll(string(v), "\x00", "")
		}
	}
	return ""
}

// reportHead says where the game runs. Called with the lock.
func (m *Manager) reportHead() string {
	g, dir := m.activeGame(), m.settings.GamePath
	var b strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	osName := map[string]string{"windows": "Windows", "darwin": "macOS", "linux": "Linux"}[runtime.GOOS]
	if runsThroughWine(g.ID, dir) {
		osName += " (Proton/Wine)"
	}
	line("**%s**", g.Name)
	ver := gameVersion(g.ID, dir)
	build, _ := installedBuild(g.ID, dir)
	if strings.HasPrefix(build, "steam:") {
		ver = strings.TrimSpace(ver + " (Steam build " + build[6:] + ")")
	}
	if ver == "" {
		ver = "unknown"
	}
	store := map[string]string{"steam": "Steam", "gog": "GOG", "xbox": "Xbox / Game Pass"}[DetectStore(dir)]
	if store == "" {
		store = "other"
	}
	line("- Game version: %s", ver)
	line("- Store: %s, on %s", store, osName)
	loader := "not installed"
	if m.state.Loader != nil {
		loader = m.state.Loader.Version
		if m.state.Loader.External {
			loader = "installed outside Loomfly"
		}
		if g.Backend == BackendBepInEx {
			if b, err := os.ReadFile(filepath.Join(dir, "BepInEx", "LogOutput.log")); err == nil {
				if v := bepVerRe.FindSubmatch(b); v != nil {
					loader = string(v[1]) + " (" + loader + ")"
				}
			}
		}
	}
	line("- %s: %s", g.LoaderName, loader)
	line("- Loomfly: %s", appVersion)
	return b.String()
}

// reportMods lists the mods that are on, with their versions, and those that are off. Called with the lock.
func (m *Manager) reportMods(old map[string]bool) (active, off []string) {
	for k, r := range m.state.Mods {
		if !r.Enabled {
			off = append(off, k)
			continue
		}
		t := k + " " + r.Version
		if r.Local {
			t = r.Name + " " + r.Version + " (from a file)"
		}
		if old[k] {
			t += " *"
		}
		active = append(active, strings.TrimSpace(t))
	}
	sort.Slice(active, func(i, j int) bool { return strings.ToLower(active[i]) < strings.ToLower(active[j]) })
	if len(active) > maxReportMods {
		active = append(active[:maxReportMods], "…")
	}
	return
}

// Report is the text; mods counts the ones in it.
func (m *Manager) Report() string {
	d := m.Diagnose()
	old := map[string]bool{}
	for _, n := range m.BeforeMilestone() {
		old[n] = true
	}
	loose := m.Unmanaged()
	on := m.ModsActive()
	m.mu.RLock()
	defer m.mu.RUnlock()
	g := m.activeGame()
	var b strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	b.WriteString(m.reportHead())
	if !on {
		line("- Mods are switched off (Vanilla)")
	}
	if !d.When.IsZero() {
		s := ""
		if d.Stale {
			s = " (the mods have changed since then)"
		}
		line("- Last game: %s%s", d.When.UTC().Format("2006-01-02 15:04 UTC"), s)
	}
	if b, _ := m.broken(); len(b) > 0 {
		line("\n**Made for another version of the game** (it doesn't have this)")
		for _, x := range b {
			l := x.Missing
			more := ""
			if len(l) > 6 {
				l, more = l[:6], fmt.Sprintf(" and %d more", len(l)-6)
			}
			line("- %s: %s%s", x.Name, strings.Join(l, ", "), more)
		}
	}
	line("\n**Problems in the last game**")
	if d.Empty {
		line("No log yet.")
	} else if len(d.Issues) == 0 {
		line("None found in the logs.")
	}
	for i, is := range d.Issues {
		if i == 6 {
			line("…and %d more", len(d.Issues)-i)
			break
		}
		who := is.FullName
		if who == "" {
			who = is.Name
		}
		if r := m.state.Mods[is.FullName]; r != nil {
			who += " " + r.Version
		}
		what := map[string]string{issueMissing: "didn’t load, it needs " + is.Needs, issueLoad: "didn’t load", issueException: "threw an exception", issueError: "logged an error"}[is.Kind]
		if is.Count > 1 {
			what += fmt.Sprintf(" (×%d)", is.Count)
		}
		line("- %s: %s", who, what)
		line("```\n%s\n```", strings.ReplaceAll(strings.TrimSpace(is.Sample), "```", "'''"))
	}
	active, off := m.reportMods(old)
	line("\n**Enabled mods (%d)**", len(active))
	if len(active) > 0 {
		line("```\n%s\n```", strings.Join(active, "\n"))
	}
	if ms := g.Milestone; ms != nil && len(old) > 0 {
		line("\\* version from before %s (%s)", ms.Name, ms.Date)
	}
	if len(off) > 0 {
		line("Disabled: %d", len(off))
	}
	if len(loose) > 0 {
		line("Installed outside Loomfly: %s", strings.Join(loose, ", "))
	}
	if runtime.GOOS == "linux" {
		b.WriteString(m.deckReport())
	}
	return scrub(b.String())
}

// deckReport says how Loomfly itself is doing on Linux: its window and the controller are the parts that depend on
// each computer.
func (m *Manager) deckReport() string {
	var b strings.Builder
	mode := "desktop"
	if deck.GameMode {
		mode = "Game Mode"
	}
	fmt.Fprintf(&b, "\n**Loomfly on Linux**\n- %s, %s, Steam Deck: %v\n", deck.OS, mode, deck.Deck)
	br, _ := appBrowser(m.dataDir)
	fmt.Fprintf(&b, "- Browser: %s · in Steam's library: %v · launch options: %v\n", filepath.Base(br), m.GameModeReady(), m.steamLineSet())
	if n := pads.names(); len(n) > 0 {
		fmt.Fprintf(&b, "- Controllers: %s\n", strings.Join(n, "; "))
	} else {
		b.WriteString("- Controllers: none that Loomfly can read\n")
	}
	winLog.Lock()
	log, _ := os.ReadFile(winLog.path)
	before, _ := os.ReadFile(winLog.path + ".1") // the one before: on the Deck, the one that failed
	winLog.Unlock()
	fmt.Fprintf(&b, "```\n%s\n--- before\n%s\n```\n", tail(strings.TrimSpace(string(log)), 2500), tail(strings.TrimSpace(string(before)), 2500))
	return b.String()
}

// Milestone is a change of the game big enough to leave older mods in doubt.
type Milestone struct {
	Name string `json:"name"`
	Date string `json:"date"` // yyyy-mm-dd
}

func (ms *Milestone) before(date string) bool {
	when, err := time.Parse(time.RFC3339, date)
	return err == nil && when.UTC().Format("2006-01-02") < ms.Date
}

// BeforeMilestone lists the installed mods whose version, the one in use, is older than the game's milestone.
func (m *Manager) BeforeMilestone() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []string{}
	ms := m.activeGame().Milestone
	if ms == nil {
		return out
	}
	for k, r := range m.state.Mods {
		if p := m.cat.Get(k); p != nil && !r.Local {
			if v := p.Version(r.Version); v != nil && ms.before(v.DateCreated) {
				out = append(out, k)
			}
		}
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------- what happened with the window

// windowLog keeps the start of Loomfly itself: which browser, which controller, what went wrong. It is short, starts
// again every time and only leaves the computer in a report that the user copies.
var winLog struct {
	sync.Mutex
	path string
}

func startWindowLog(dataDir string) {
	winLog.Lock()
	defer winLog.Unlock()
	winLog.path = filepath.Join(dataDir, "loomfly.log")
	_ = os.Rename(winLog.path, winLog.path+".1")
}

func windowLog(f string, a ...any) {
	winLog.Lock()
	defer winLog.Unlock()
	if winLog.path == "" {
		return
	}
	if o, err := os.OpenFile(winLog.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintf(o, time.Now().Format("15:04:05 ")+f+"\n", a...)
		o.Close()
	}
}
