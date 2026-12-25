package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Time played with each profile. Loomfly looks every few seconds whether a game is running; if it is closed
// meanwhile, the game's own log tells when that session ended.

const (
	playVanilla = "~vanilla"
	playNone    = "~none" // modded, without an active profile
	playTick    = 10 * time.Second
)

type PlayStat struct {
	Seconds  int64     `json:"seconds"`
	Last     time.Time `json:"last"`
	Sessions int       `json:"sessions"`
}

type playSession struct {
	Game string    `json:"game"`
	Key  string    `json:"key"`
	Dir  string    `json:"dir"`
	Seen time.Time `json:"seen"`
}

type playTracker struct {
	mu    sync.Mutex
	stats map[string]map[string]*PlayStat
	live  map[string]*playSession
	hint  map[string]string // what the last Play button press started, per game
	saved time.Time
	turns int // sessions begun or ended since Loomfly opened: the interface refreshes when it changes
}

func (m *Manager) playFile() string    { return filepath.Join(m.dataDir, "playtime.json") }
func (m *Manager) sessionFile() string { return filepath.Join(m.dataDir, "session.json") }

func (m *Manager) loadPlaytime() {
	p := &m.play
	p.stats, p.live, p.hint = map[string]map[string]*PlayStat{}, map[string]*playSession{}, map[string]string{}
	readJSON(m.playFile(), &p.stats)
	readJSON(m.sessionFile(), &p.live)
	if p.stats == nil {
		p.stats = map[string]map[string]*PlayStat{}
	}
	if p.live == nil {
		p.live = map[string]*playSession{}
	}
}

func (m *Manager) stat(game, key string) *PlayStat {
	p := &m.play
	if p.stats[game] == nil {
		p.stats[game] = map[string]*PlayStat{}
	}
	if p.stats[game][key] == nil {
		p.stats[game][key] = &PlayStat{}
	}
	return p.stats[game][key]
}

func (m *Manager) savePlaytime() {
	_ = writeJSON(m.playFile(), m.play.stats)
	if len(m.play.live) == 0 {
		_ = os.Remove(m.sessionFile())
	} else {
		_ = writeJSON(m.sessionFile(), m.play.live)
	}
	m.play.saved = time.Now()
}

// playKey is what is being played right now: vanilla, a profile, or mods without a profile.
func (m *Manager) playKey(game string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if game == m.activeGameID() && !m.ModsActive() {
		return playVanilla
	}
	if p := m.activeProfileFor(game); p != "" {
		return p
	}
	return playNone
}

func (m *Manager) noteLaunch(game string) {
	k := m.playKey(game)
	m.play.mu.Lock()
	m.play.hint[game] = k
	m.play.mu.Unlock()
}

// trackPlay runs for as long as Loomfly is open.
func (m *Manager) trackPlay(stop <-chan struct{}) {
	tk := time.NewTicker(playTick)
	defer tk.Stop()
	turns := m.PlayTurns()
	for {
		m.playStep(time.Now(), gameRunning)
		watchScreen(m.dataDir, m.isLive)
		if !m.anyGameOpen() {
			recoverSaves(m.dataDir)
		}
		if n := m.PlayTurns(); n != turns {
			turns = n
			// A profile chosen while playing gets its saves once the game is closed and Steam has sent them.
			time.AfterFunc(25*time.Second, func() { _ = m.SettleNow() })
		}
		select {
		case <-stop:
			return
		case <-tk.C:
		}
	}
}

func (m *Manager) playStep(now time.Time, running func(game, dir string) bool) {
	for _, g := range builtinGames {
		m.mu.RLock()
		dir := m.gamePathFor(g.ID)
		m.mu.RUnlock()
		on := dir != "" && running(g.ID, dir)
		key := ""
		if on {
			key = m.playKey(g.ID)
		}
		m.play.mu.Lock()
		s := m.play.live[g.ID]
		switch {
		case on && s == nil:
			if h := m.play.hint[g.ID]; h != "" {
				key = h
			}
			m.play.live[g.ID] = &playSession{Game: g.ID, Key: key, Dir: dir, Seen: now}
			st := m.stat(g.ID, key)
			st.Sessions++
			m.play.turns++
			st.Last = now
			m.savePlaytime()
		case on:
			st := m.stat(g.ID, s.Key)
			st.Seconds += int64(playGap(now.Sub(s.Seen), m.play.saved.IsZero()) / time.Second)
			st.Last, s.Seen = now, now
			if now.Sub(m.play.saved) > time.Minute {
				m.savePlaytime()
			}
		case s != nil: // it ended, maybe while Loomfly was closed
			st := m.stat(g.ID, s.Key)
			end := now
			if m.play.saved.IsZero() {
				end = s.Seen
				if fi, err := os.Stat(unityPlayerLog(g.ID, s.Dir)); err == nil && fi.ModTime().After(s.Seen) && fi.ModTime().Before(now) {
					end = fi.ModTime()
				}
			}
			st.Seconds += int64(playGap(end.Sub(s.Seen), m.play.saved.IsZero()) / time.Second)
			if end.After(st.Last) {
				st.Last = end
			}
			delete(m.play.live, g.ID)
			m.play.turns++
			delete(m.play.hint, g.ID)
			m.savePlaytime()
		}
		m.play.mu.Unlock()
	}
	m.play.mu.Lock()
	if m.play.saved.IsZero() {
		m.play.saved = now
	}
	m.play.mu.Unlock()
}

// playGap guards against the computer sleeping between two looks: that time was not played. The first look
// after opening Loomfly may cover hours of real play.
func playGap(d time.Duration, first bool) time.Duration {
	switch {
	case d < 0:
		return 0
	case first:
		return min(d, 16*time.Hour)
	case d > 6*playTick:
		return playTick
	}
	return d
}

func (m *Manager) isLive(game string) bool {
	m.play.mu.Lock()
	defer m.play.mu.Unlock()
	return m.play.live[game] != nil
}

func (m *Manager) anyGameOpen() bool {
	m.play.mu.Lock()
	defer m.play.mu.Unlock()
	return len(m.play.live) > 0
}

// PlayTurns changes each time a game is opened or closed.
func (m *Manager) PlayTurns() int {
	m.play.mu.Lock()
	defer m.play.mu.Unlock()
	return m.play.turns
}

// Playtime returns the active game's times and whether it is being played.
func (m *Manager) Playtime() (map[string]PlayStat, bool) {
	g := m.activeGameID()
	m.play.mu.Lock()
	defer m.play.mu.Unlock()
	out := map[string]PlayStat{}
	for k, v := range m.play.stats[g] {
		out[k] = *v
	}
	return out, m.play.live[g] != nil
}

func (m *Manager) renamePlaytime(game, old, name string) {
	m.play.mu.Lock()
	defer m.play.mu.Unlock()
	for k, v := range m.play.stats[game] {
		if strings.EqualFold(k, old) {
			delete(m.play.stats[game], k)
			if name != "" {
				m.play.stats[game][name] = v
			}
			break
		}
	}
	if s := m.play.live[game]; s != nil && strings.EqualFold(s.Key, old) && name != "" {
		s.Key = name
	}
	m.savePlaytime()
}

// ---------------------------------------------------------------- shortcuts

// PlayRequest is a game and profile to start, asked for by a desktop shortcut (--play "silksong/Boss rush").
type PlayRequest struct {
	Game    string `json:"game"`
	Profile string `json:"profile"`
}

func parsePlayArg(args []string) string {
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--play="); ok {
			return v
		}
		if a == "--play" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func (m *Manager) requestPlay(arg string) bool {
	game, profile, _ := strings.Cut(arg, "/")
	if !ValidGameID(game) {
		return false
	}
	m.taskMu.Lock()
	m.playReq = &PlayRequest{Game: GetGameConfig(game).ID, Profile: strings.TrimSpace(profile)}
	m.taskMu.Unlock()
	return true
}

func (m *Manager) takePlayRequest() *PlayRequest {
	m.taskMu.Lock()
	defer m.taskMu.Unlock()
	r := m.playReq
	m.playReq = nil
	return r
}

func (m *Manager) CreateShortcut(profile string) (string, error) {
	m.mu.RLock()
	i := m.profileIndex(profile)
	g := m.activeGame()
	m.mu.RUnlock()
	if i < 0 {
		return "", m.Lerr(nil, "profileNotFound")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", m.Lerr(err, "shortcutFailed")
	}
	name := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) || r < 32 {
			return '_'
		}
		return r
	}, g.ShortName+" - "+profile)
	p, err := createShortcut(name, exe, g.ID+"/"+profile)
	if err != nil {
		return "", m.Lerr(err, "shortcutFailed")
	}
	return p, nil
}
