package main

import (
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// A Unity game remembers the last window it had, also when a launch option asked for it. Without this, trying
// one profile in a window would leave the game in a window for all of them.

type screenPrefs struct {
	Values map[string]uint32 `json:"values"`
	When   time.Time         `json:"when"`
	Seen   bool              `json:"seen,omitempty"` // the game that got the options has been open
}

const screenPrefsMax = 3 * time.Minute // for a game that never opened

var screenArgRe = regexp.MustCompile(`(?i)^-+(screen-|popupwindow|monitor|window-mode)`)

func screenPrefsFile(dataDir, game string) string {
	return filepath.Join(dataDir, "screen-"+game+".json")
}

// keepScreen is called right before launching: it goes back to the usual screen and, if these options change
// it, takes note of it.
func (m *Manager) keepScreen(args []string) {
	id := m.activeGameID()
	putScreenBack(m.dataDir, id)
	for _, a := range args {
		if screenArgRe.MatchString(a) {
			if v := readScreenPrefs(id); len(v) > 0 {
				_ = writeJSON(screenPrefsFile(m.dataDir, id), screenPrefs{Values: v, When: time.Now()})
			}
			return
		}
	}
}

func putScreenBack(dataDir, game string) {
	f := screenPrefsFile(dataDir, game)
	var s screenPrefs
	if readJSON(f, &s) && writeScreenPrefs(game, s.Values) == nil {
		_ = os.Remove(f)
	}
}

// watchScreen runs every few seconds: once the game has been open and is closed again, its screen goes back.
func watchScreen(dataDir string, open func(game string) bool) {
	for _, g := range builtinGames {
		f := screenPrefsFile(dataDir, g.ID)
		var s screenPrefs
		if !fileExists(f) || !readJSON(f, &s) {
			continue
		}
		if open(g.ID) {
			if !s.Seen {
				s.Seen = true
				_ = writeJSON(f, s)
			}
		} else if s.Seen || time.Since(s.When) > screenPrefsMax {
			putScreenBack(dataDir, g.ID)
		}
	}
}
