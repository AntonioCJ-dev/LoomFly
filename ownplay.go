package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// Playing a profile that has its own saves.
//
// The player's usual saves are always the ones in the game's folder, except during such a game. A second Loomfly
// process without a window looks after it: it puts the profile's saves in place, starts the game, waits for it
// to close and puts the usual ones back.
//
// Steam Cloud is the reason for the care. Starting a game from Steam downloads every save that is missing, and
// when the last process of a game ends, Steam uploads whatever is in the folder and deletes the rest from the
// cloud. So the game is started directly, and the helper counts as part of the game for Steam (holdSteam) until
// the usual saves are back: the cloud never sees the profile's.

const (
	argOwnPlay    = "--play-own"
	ownStarting   = "starting"
	ownPlaying    = "playing"
	ownFailed     = "failed"
	ownBeat       = 2 * time.Second
	ownBeatMax    = 20 * time.Second // older than this, the helper is gone
	ownSteamWait  = 75 * time.Second
	ownAppearWait = 2 * time.Minute
)

// ownStray is how long the game may be open without a sign of the helper before it is told: Steam has started it
// some other way.
var ownStray = 6 * time.Second

// ownPaused: on Windows, Steam's Stop button ends every process of a game that is slow to close, this helper
// included, and Steam Cloud looks at the folder at once, with the profile's saves still in it.
var ownPaused = func(m *Manager) bool { return runtime.GOOS == "windows" && DetectStore(m.settings.GamePath) == "steam" }

type ownSession struct {
	PID     int    `json:"pid"`
	Profile string `json:"profile"`
	State   string `json:"state"`
	Error   string `json:"error,omitempty"`
}

func (m *Manager) ownFile() string { return filepath.Join(m.spacesDir(), "session.json") }

// ownSessionNow returns the game being looked after, if its helper is still alive.
func (m *Manager) ownSessionNow() *ownSession {
	info, err := os.Stat(m.ownFile())
	if err != nil || time.Since(info.ModTime()) > ownBeatMax {
		return nil
	}
	var s ownSession
	if !readJSON(m.ownFile(), &s) || s.State == ownFailed {
		return nil
	}
	return &s
}

// ownProfile is the profile whose saves the next game has to use, or nil for the usual ones.
func (m *Manager) ownProfile() *Profile {
	if p := m.spaceProfile(); p != nil && p.OwnSaves && p.ID != "" && m.ModsActive() {
		return p
	}
	return nil
}

// ownSavesPossible: not where Loomfly would leave the profile's saves within reach of the store's cloud, or where
// the game keeps them somewhere else.
func (m *Manager) ownSavesPossible() bool {
	if ownPaused(m) {
		return false
	}
	id, g := m.activeGameID(), m.settings.GamePath
	switch DetectStore(g) {
	case "steam":
		return canHoldSteam(g) || m.steamLine() != ""
	case "xbox": // the Xbox app keeps them in its own containers
		return false
	}
	if files, _ := filepath.Glob(filepath.Join(g, "goggame-*.info")); len(files) > 0 && galaxyInstalled() {
		return false // GOG Galaxy has a cloud too, and it hasn't been tested
	}
	return !runsThroughWine(id, g) // there its own launcher has to start it
}

// viewGame looks at another game without changing what the user has chosen.
func (m *Manager) viewGame(id string) {
	m.settings.ActiveGame = id
	m.settings.GamePath = m.gamePathFor(id)
	m.settings.ActiveProfile = m.activeProfileFor(id)
	if c, ok := m.cats[id]; ok {
		m.cat = c
	}
	m.loadState()
}

// recoverSaves puts the usual saves back after a game whose helper was cut short (a power cut, or stopping the
// game from Steam).
func recoverSaves(dataDir string) {
	for _, g := range builtinGames {
		if info, err := os.Stat(filepath.Join(dataDir, "spaces", g.ID, "session.json")); err == nil && time.Since(info.ModTime()) < ownBeatMax {
			continue // its helper is alive
		}
		st := spaceState{}
		if readJSON(filepath.Join(dataDir, "spaces", g.ID, "now.json"), &st); st[spaceSaves] == nil || st[spaceSaves].At == spaceCommon && !st[spaceSaves].Loading {
			continue
		}
		m := NewManager(dataDir)
		m.viewGame(g.ID)
		_ = m.SettleNow() // nothing, if the game is still open
	}
}

// PlayOwn starts the helper and waits until the game is starting or something went wrong.
func (m *Manager) PlayOwn(p *Profile) error {
	if ownPaused(m) {
		return m.Lerr(nil, "ownPaused")
	}
	if m.isRunning() {
		return m.Lerr(nil, "closeGameFirst")
	}
	_ = os.Remove(m.ownFile())
	done := make(chan struct{})
	throughSteam := m.steamLine() != ""
	if throughSteam { // Steam starts the helper, see steamwrap.go
		if !m.steamLineSet() {
			return m.Lerr(nil, "steamLineNeeded")
		}
		if err := launchSteam(m.activeGame().SteamAppID, nil); err != nil {
			return m.Lerr(err, "ownFailed")
		}
	} else {
		exe, err := ownExe()
		if err != nil {
			return m.Lerr(err, "ownFailed")
		}
		c := exec.Command(exe, argOwnPlay, m.activeGameID(), p.ID)
		if err := c.Start(); err != nil {
			return m.Lerr(err, "ownFailed")
		}
		go func() { _ = c.Wait(); close(done) }()
	}
	stray := time.Time{} // since when the game is open without its helper
	limit := time.After(ownSteamWait + 30*time.Second)
	for {
		var s ownSession
		if readJSON(m.ownFile(), &s) {
			switch s.State {
			case ownPlaying:
				return nil
			case ownFailed:
				_ = os.Remove(m.ownFile())
				return m.Lerr(nil, s.Error)
			}
		}
		if throughSteam && m.ownSessionNow() == nil {
			if stray.IsZero() && m.gameOpen() {
				stray = time.Now()
			} else if !stray.IsZero() && time.Since(stray) > ownStray {
				return m.Lerr(nil, "steamLineNeeded")
			}
		}
		select {
		case <-done:
			if readJSON(m.ownFile(), &s) && s.State == ownFailed {
				continue
			}
			return m.Lerr(nil, "ownFailed")
		case <-limit:
			return m.Lerr(nil, "ownFailed")
		case <-time.After(200 * time.Millisecond):
		}
	}
}

type ownHooks struct {
	hold  func() (release func(), ok bool)
	start func() (wait func(), err error)
	pause time.Duration
}

func runOwnPlay(dataDir, game, id string) {
	if !ValidGameID(game) {
		return
	}
	m := NewManager(dataDir)
	m.viewGame(GetGameConfig(game).ID)
	dir := m.settings.GamePath
	steam := DetectStore(dir) == "steam"
	args := []string{}
	for i := range m.profiles {
		if m.profiles[i].ID == id {
			args = splitArgs(m.profiles[i].Args)
		}
	}
	m.lookAfter(id, ownHooks{
		pause: time.Second,
		hold: func() (func(), bool) {
			if !steam {
				return func() {}, true
			}
			return holdSteam(dir, m.activeGame().SteamAppID, ownSteamWait)
		},
		start: func() (func(), error) {
			if steam {
				c := exec.Command(FindGameExeFor(m.activeGameID(), dir), args...)
				c.Dir = dir // the environment tells the game its Steam number (see holdSteam)
				if err := c.Start(); err != nil {
					return nil, err
				}
				return func() { _ = c.Wait() }, nil
			}
			if err := LaunchGameFor(m.activeGameID(), dir, m.launchModeFor(m.activeGameID()), args); err != nil {
				return nil, err
			}
			return func() { // started through a launcher: wait for it to appear
				for end := time.Now().Add(ownAppearWait); time.Now().Before(end) && !m.gameOpen(); {
					time.Sleep(time.Second)
				}
			}, nil
		},
	})
}

// beat keeps the session's file up to date while a helper looks after a game. say changes what it tells (after a
// failure it stays, for Loomfly's window to read it) and end finishes it.
func (m *Manager) beat(id string) (say func(state, err string), end func()) {
	s := ownSession{PID: os.Getpid(), Profile: id, State: ownStarting}
	_ = os.MkdirAll(m.spacesDir(), 0o755)
	_ = writeJSON(m.ownFile(), s)
	stop, beating := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(beating)
		tk := time.NewTicker(ownBeat)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-tk.C:
				_ = os.Chtimes(m.ownFile(), now, now)
			}
		}
	}()
	over := false
	quiet := func() {
		if !over {
			over = true
			close(stop)
			<-beating
		}
	}
	say = func(state, err string) {
		if state == ownFailed {
			quiet()
		}
		s.State, s.Error = state, err
		_ = writeJSON(m.ownFile(), s)
	}
	return say, func() {
		if !over {
			quiet()
			_ = os.Remove(m.ownFile())
		}
	}
}

func (m *Manager) lookAfter(id string, h ownHooks) {
	m.helper = true
	defer func() { m.helper = false }()
	say, end := m.beat(id)
	defer end()
	fail := func(key string) { say(ownFailed, key) }
	release, ok := h.hold()
	if !ok {
		fail("ownNeedsSteam")
		return
	}
	defer release() // last of all: with this, Steam looks at the folder
	m.sessionOf = id
	back := func() bool {
		m.sessionOf = ""
		for i := 0; i < 30; i++ { // a file may still be held for a moment
			if m.SettleNow() == nil && !m.spacesPending() {
				return true
			}
			time.Sleep(h.pause)
		}
		return false
	}
	if err := m.SettleNow(); err != nil || m.spacesPending() {
		back()
		fail("spaceSavesFailed")
		return
	}
	wait, err := h.start()
	if err != nil {
		back()
		fail("ownFailed")
		return
	}
	say(ownPlaying, "")
	wait()
	for m.gameOpen() { // the game may have started itself again
		time.Sleep(h.pause)
	}
	back()
	end() // before Steam is let go
}
