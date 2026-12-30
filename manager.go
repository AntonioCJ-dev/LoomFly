package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ---------------------------------------------------------------- types

type Settings struct {
	ActiveGame           string              `json:"activeGame"`
	GamePath             string              `json:"gamePath"`
	GamePaths            map[string]string   `json:"gamePaths,omitempty"`
	LaunchMode           string              `json:"launchMode"` // auto | steam | direct
	LaunchModes          map[string]string   `json:"launchModes,omitempty"`
	ShowNSFW             bool                `json:"showNSFW"`
	ShowDeprecated       bool                `json:"showDeprecated"`
	ProtocolHandler      bool                `json:"protocolHandler"`
	RemoveConfigOnRemove bool                `json:"removeConfigOnRemove"`
	AutoRefresh          bool                `json:"autoRefresh"`
	ActiveProfile        string              `json:"activeProfile"`
	ActiveProfiles       map[string]string   `json:"activeProfiles,omitempty"`
	ModLinksURL          string              `json:"modLinksUrl,omitempty"`
	ApiLinksURL          string              `json:"apiLinksUrl,omitempty"`
	SetupDone            bool                `json:"setupDone,omitempty"`
	Accent               string              `json:"accent"`
	Theme                string              `json:"theme"`
	Language             string              `json:"language"`
	Style                string              `json:"style"`
	HighContrast         bool                `json:"highContrast"`
	StylePerGame         bool                `json:"stylePerGame"`
	Styles               map[string]string   `json:"styles,omitempty"` // style of each game, when StylePerGame
	ThemeAuto            bool                `json:"themeAuto"`        // follow the system's light/dark setting
	CheckUpdates         bool                `json:"checkUpdates"`     // tell when there is a new Loomfly
	SkipVersion          string              `json:"skipVersion,omitempty"`
	BackupSaves          bool                `json:"backupSaves"` // copy the saves before playing with mods
	Favorites            map[string][]string `json:"favorites,omitempty"`
	CheckBeforePlay      bool                `json:"checkBeforePlay"` // look for missing dependencies first
	IgnoredNeeds         map[string][]string `json:"ignoredNeeds,omitempty"`
	ShowNews             bool                `json:"showNews"` // what changed in the catalog since the last visit
	DevTools             bool                `json:"devTools"` // for those who make mods (devmod.go)
}

type ModRecord struct {
	FullName     string    `json:"fullName"`
	Owner        string    `json:"owner"`
	Name         string    `json:"name"`
	Version      string    `json:"version"`
	Description  string    `json:"description"`
	Icon         string    `json:"icon"`
	Files        []string  `json:"files"`
	Enabled      bool      `json:"enabled"`
	Dependency   bool      `json:"dependency"` // installed automatically as a dependency
	Local        bool      `json:"local"`      // installed from a local file
	Dependencies []string  `json:"dependencies"`
	InstalledAt  time.Time `json:"installedAt"`
	Pinned       bool      `json:"pinned,omitempty"` // stays at this version
	ByHand       bool      `json:"byHand,omitempty"` // it was already in the game's folder, put there by hand
}

type LoaderRecord struct {
	Version     string    `json:"version"`
	Files       []string  `json:"files"`
	External    bool      `json:"external"`
	InstalledAt time.Time `json:"installedAt"`
}

type GameState struct {
	GamePath string                `json:"gamePath"`
	Loader   *LoaderRecord         `json:"loader"`
	Mods     map[string]*ModRecord `json:"mods"`
}

type Profile struct {
	Name    string    `json:"name"`
	Game    string    `json:"game,omitempty"` // "" treated as silksong
	Mods    []string  `json:"mods"`           // full names
	Created time.Time `json:"created"`
	// Its own saves and settings (spaces.go), stored under ID, which doesn't change when it is renamed.
	ID        string `json:"id,omitempty"`
	OwnSaves  bool   `json:"ownSaves,omitempty"`
	OwnConfig bool   `json:"ownConfig,omitempty"`
	Args      string `json:"args,omitempty"` // launch options (launchargs.go)
}

type TaskInfo struct {
	Running  bool     `json:"running"`
	Title    string   `json:"title"`
	Detail   string   `json:"detail"`
	Progress float64  `json:"progress"` // 0..1, or -1 for indeterminate
	Log      []string `json:"log"`
	Warn     []string `json:"warn"`
	Error    string   `json:"error"`
}

type Manager struct {
	compile  func(ctx context.Context, dir string) (string, error) // instead of the real one, in tests
	quit     func() error                                          // the same
	trying   bool                                                  // a trial is being set: what there is stays as it is (trial.go)
	op       sync.Mutex                                            // serialises all mutating operations
	mu       sync.RWMutex
	dataDir  string
	settings Settings
	state    GameState
	profiles []Profile
	cat      *Catalog
	cats     map[string]*Catalog
	client   *http.Client

	taskMu  sync.Mutex
	task    TaskInfo
	playReq *PlayRequest

	appUpd       appUpdater
	savesMu      sync.Mutex
	visitMu      sync.Mutex
	checkMu      sync.Mutex
	colMu        sync.Mutex
	codeMu       sync.Mutex
	lastCode     string // the last code asked for, and what it has
	lastCodeData []byte
	dates        gameDates
	links        modDates
	play         playTracker
	dev          devTools
	running      func() bool // replaced by tests
	// Only in the helper process that looks after a profile's game (ownplay.go): that it is one, and whose saves
	// have to be in place right now.
	helper    bool
	sessionOf string
}

// ---------------------------------------------------------------- setup & persistence

func NewManager(dataDir string) *Manager {
	m := &Manager{
		dataDir: dataDir,
		cats:    map[string]*Catalog{},
		client:  &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: 60 * time.Second, IdleConnTimeout: 90 * time.Second}},
		settings: Settings{
			ActiveGame:      GameSilksong,
			GamePaths:       map[string]string{},
			LaunchModes:     map[string]string{},
			ActiveProfiles:  map[string]string{},
			LaunchMode:      "auto",
			AutoRefresh:     true,
			Accent:          "crimson",
			Theme:           "void",
			Language:        "en",
			Style:           "aguja",
			CheckUpdates:    true,
			BackupSaves:     true,
			CheckBeforePlay: true,
			ShowNews:        true,
		},
	}
	_ = os.MkdirAll(dataDir, 0o755)
	readJSON(filepath.Join(dataDir, "settings.json"), &m.settings)
	readJSON(filepath.Join(dataDir, "profiles.json"), &m.profiles)
	if m.settings.GamePaths == nil {
		m.settings.GamePaths = map[string]string{}
	}
	if m.settings.LaunchModes == nil {
		m.settings.LaunchModes = map[string]string{}
	}
	perGame := m.settings.ActiveProfiles != nil // older versions kept a single active profile
	if !perGame {
		m.settings.ActiveProfiles = map[string]string{}
	}
	// Migrate legacy single-game fields.
	if m.settings.GamePath != "" && m.settings.GamePaths[GameSilksong] == "" {
		m.settings.GamePaths[GameSilksong] = m.settings.GamePath
	}
	if m.settings.ActiveProfile != "" && !perGame {
		m.settings.ActiveProfiles[GameSilksong] = m.settings.ActiveProfile
	}
	if !ValidGameID(m.settings.ActiveGame) {
		m.settings.ActiveGame = GameSilksong
	}
	// Initialize per-game catalogs.
	for _, g := range builtinGames {
		c := NewCatalogForGame(dataDir, g.ID, g.Backend, m.effectiveCatalogURL(g.ID), m.effectiveApiLinksURL(g.ID))
		c.tr = m.Lerr
		_ = c.LoadCache()
		m.cats[g.ID] = c
	}
	m.cat = m.cats[m.activeGameID()]
	// Auto-detect missing game paths for all supported games.
	dirty := false
	for _, g := range builtinGames {
		if m.settings.GamePaths[g.ID] == "" {
			if c := DetectGamePathsFor(g.ID); len(c) > 0 {
				m.settings.GamePaths[g.ID] = c[0]
				dirty = true
			}
		}
	}
	m.settings.GamePath = m.gamePathFor(m.activeGameID())
	m.settings.ActiveProfile = m.activeProfileFor(m.activeGameID())
	if dirty {
		m.saveSettings()
	}
	m.loadState()
	m.loadPlaytime()
	return m
}

func readJSON(p string, v any) bool {
	b, err := os.ReadFile(p)
	if err != nil {
		return false
	}
	return json.Unmarshal(b, v) == nil
}

func writeJSON(p string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func (m *Manager) saveSettings() {
	_ = writeJSON(filepath.Join(m.dataDir, "settings.json"), m.settings)
}
func (m *Manager) saveProfiles() {
	_ = writeJSON(filepath.Join(m.dataDir, "profiles.json"), m.profiles)
}

func (m *Manager) stateFile() string {
	g := m.settings.GamePath
	if g == "" {
		return ""
	}
	if m.isHK() {
		return filepath.Join(hkModsDir(g), "loomfly-state.json")
	}
	return filepath.Join(g, "BepInEx", "loomfly-state.json")
}

func (m *Manager) fallbackStateFile() string {
	return filepath.Join(m.dataDir, "state-"+safeName(m.settings.GamePath)+".json")
}

func safeName(s string) string {
	re := regexp.MustCompile(`[^A-Za-z0-9]+`)
	s = re.ReplaceAllString(s, "_")
	if len(s) > 80 {
		s = s[len(s)-80:]
	}
	return s
}

func (m *Manager) loadState() {
	m.state = GameState{GamePath: m.settings.GamePath, Mods: map[string]*ModRecord{}}
	if m.settings.GamePath == "" {
		return
	}
	if !readJSON(m.stateFile(), &m.state) {
		readJSON(m.fallbackStateFile(), &m.state)
	}
	if m.state.Mods == nil {
		m.state.Mods = map[string]*ModRecord{}
	}
	m.state.GamePath = m.settings.GamePath
	m.reconcile()
}

func (m *Manager) saveState() {
	if m.settings.GamePath == "" {
		return
	}
	baseDir := filepath.Join(m.settings.GamePath, "BepInEx")
	if m.isHK() {
		baseDir = hkModsDir(m.settings.GamePath)
	}
	if st, err := os.Stat(baseDir); err == nil && st.IsDir() {
		if writeJSON(m.stateFile(), m.state) == nil {
			_ = os.Remove(m.fallbackStateFile())
			return
		}
	}
	_ = writeJSON(m.fallbackStateFile(), m.state)
}

// reconcile brings the recorded state in line with what is on disk.
func (m *Manager) reconcile() {
	g := m.settings.GamePath
	hasLoader := false
	if m.isHK() {
		hasLoader = m.hkHasLoader()
	} else {
		hasLoader = fileExists(filepath.Join(g, "winhttp.dll")) && dirExists(filepath.Join(g, "BepInEx", "core"))
	}
	if !hasLoader {
		m.state.Loader = nil
	} else if m.state.Loader == nil {
		m.state.Loader = &LoaderRecord{Version: "external", External: true}
	}
	for k, r := range m.state.Mods {
		found := false
		for _, f := range r.Files {
			if fileExists(m.modFilePath(r, f)) {
				found = true
				break
			}
		}
		if !found {
			delete(m.state.Mods, k)
		}
	}
}

// ---------------------------------------------------------------- task progress

func (m *Manager) beginTask(title string) {
	m.taskMu.Lock()
	m.task = TaskInfo{Running: true, Title: title, Progress: -1}
	m.taskMu.Unlock()
}

func (m *Manager) taskStep(detail string, progress float64) {
	m.taskMu.Lock()
	m.task.Detail = detail
	m.task.Progress = progress
	m.taskMu.Unlock()
}

func (m *Manager) taskLog(format string, a ...any) {
	m.taskMu.Lock()
	m.task.Log = append(m.task.Log, fmt.Sprintf(format, a...))
	m.taskMu.Unlock()
}

func (m *Manager) taskWarn(key string, args ...any) {
	msg := m.L(key, args...)
	m.taskMu.Lock()
	m.task.Warn = append(m.task.Warn, msg)
	m.task.Log = append(m.task.Log, msg)
	m.taskMu.Unlock()
}

func (m *Manager) endTask(err error) {
	m.taskMu.Lock()
	m.task.Running = false
	m.task.Progress = 1
	if err != nil {
		m.task.Error = err.Error()
	}
	m.taskMu.Unlock()
}

func (m *Manager) Task() TaskInfo {
	m.taskMu.Lock()
	defer m.taskMu.Unlock()
	t := m.task
	t.Log = append([]string(nil), m.task.Log...)
	t.Warn = append([]string(nil), m.task.Warn...)
	return t
}

// run wraps a mutating operation: serialises it, reports progress and persists state.
func (m *Manager) run(title string, fn func() error) error { return m.runAs(title, false, fn) }

func (m *Manager) runAs(title string, back bool, fn func() error) error {
	if !m.op.TryLock() {
		return m.Lerr(nil, "busy")
	}
	defer m.op.Unlock()
	m.beginTask(title)
	m.mu.Lock()
	game, before, searching := m.activeGameID(), m.modSetNow(), m.Bisect() != nil
	err := fn()
	m.saveState()
	m.syncActiveProfile()
	m.noteChanges(game, before, searching, back)
	if err == nil {
		err = m.settleSpaces()
	}
	m.mu.Unlock()
	m.endTask(err)
	return err
}

// ---------------------------------------------------------------- game folder helpers

func fileExists(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }
func dirExists(p string) bool  { st, err := os.Stat(p); return err == nil && st.IsDir() }

// FindGameExe returns the Silksong executable inside a folder, or "".
func FindGameExe(dir string) string { return FindGameExeFor(GameSilksong, dir) }

// FindGameExeFor returns the specified game's executable inside a folder, or "".
func FindGameExeFor(gameID, dir string) string {
	cfg := GetGameConfig(gameID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var fallback string
	for _, e := range entries {
		n := e.Name()
		low := strings.ToLower(n)
		if e.IsDir() {
			// macOS: the game is an .app bundle
			if strings.HasSuffix(low, ".app") && dirExists(filepath.Join(dir, n, "Contents", "Resources", "Data", "Managed")) && nameMatchesGame(gameID, n) {
				return filepath.Join(dir, n)
			}
			continue
		}
		excluded := false
		for _, ex := range cfg.ExeExclude {
			if strings.Contains(low, ex) {
				excluded = true
				break
			}
		}
		if excluded {
			continue
		}
		matched := false
		for _, kw := range cfg.ExeKeywords {
			if strings.Contains(low, kw) {
				matched = true
				break
			}
		}
		if matched && strings.HasSuffix(low, ".exe") {
			return filepath.Join(dir, n)
		}
		if runtime.GOOS != "windows" && matched && (strings.HasSuffix(low, ".x86_64") || !strings.Contains(low, ".")) {
			fallback = filepath.Join(dir, n)
		}
	}
	return fallback
}

func IsGameDir(dir string) bool { return IsGameDirFor(GameSilksong, dir) }

func IsGameDirFor(gameID, dir string) bool {
	if dir == "" || !dirExists(dir) {
		return false
	}
	if FindGameExeFor(gameID, dir) != "" {
		return true
	}
	cfg := GetGameConfig(gameID)
	if cfg.ID == GameHollowKnight {
		return dirExists(filepath.Join(dir, "hollow_knight_Data", "Managed"))
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), "_Data") && dirExists(filepath.Join(dir, e.Name(), "Managed")) {
			if strings.Contains(strings.ToLower(e.Name()), "silksong") {
				return true
			}
		}
	}
	return false
}

var errNotGameFolder = errors.New("not a valid game folder")

// NormalizeGamePath accepts the Silksong folder or .exe and returns the folder.
func NormalizeGamePath(p string) (string, error) { return NormalizeGamePathFor(GameSilksong, p) }

// NormalizeGamePathFor accepts the game folder or .exe for gameID and returns the folder.
func NormalizeGamePathFor(gameID, p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), `"`)
	if fileExists(p) {
		p = filepath.Dir(p)
	}
	// A path inside or to a macOS .app bundle: the game folder is the one that holds the bundle.
	if i := strings.Index(strings.ToLower(p), ".app"); i >= 0 && (len(p) == i+4 || p[i+4] == '/' || p[i+4] == '\\') {
		p = filepath.Dir(p[:i+4])
	}
	// Xbox app installs keep the game in a "Content" subfolder.
	if !IsGameDirFor(gameID, p) && IsGameDirFor(gameID, filepath.Join(p, "Content")) {
		p = filepath.Join(p, "Content")
	}
	if !IsGameDirFor(gameID, p) {
		return "", errNotGameFolder
	}
	return filepath.Clean(p), nil
}

func (m *Manager) SetGamePath(p string) error { return m.SetGamePathFor("", p) }

func (m *Manager) SetGamePathFor(gameID, p string) error {
	if !m.op.TryLock() {
		return m.Lerr(nil, "busy")
	}
	defer m.op.Unlock()
	if gameID == "" || !ValidGameID(gameID) {
		gameID = m.activeGameID()
	} else {
		gameID = GetGameConfig(gameID).ID
	}
	np, err := NormalizeGamePathFor(gameID, p)
	if err != nil {
		return m.Lerr(nil, "notGameFolder")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setGamePathField(gameID, np)
	m.saveSettings()
	if gameID == m.activeGameID() {
		m.loadState()
	}
	return nil
}

// FindMissing looks for the games whose folder isn't known, or isn't there any more, and returns the ones it has
// found: they may have been installed, or moved to another disk, with Loomfly open.
func (m *Manager) FindMissing() []string {
	found := []string{}
	if !m.op.TryLock() {
		return found
	}
	defer m.op.Unlock()
	for _, g := range builtinGames {
		m.mu.RLock()
		p := m.gamePathFor(g.ID)
		m.mu.RUnlock()
		if IsGameDirFor(g.ID, p) {
			continue
		}
		c := DetectGamePathsFor(g.ID) // it reads the disk: without holding the page up
		if len(c) == 0 {
			continue
		}
		m.mu.Lock()
		m.setGamePathField(g.ID, c[0])
		m.saveSettings()
		if g.ID == m.activeGameID() {
			m.loadState()
		}
		m.mu.Unlock()
		found = append(found, g.ID)
	}
	return found
}

// SwitchGame changes the active game between Silksong and Hollow Knight.
func (m *Manager) SwitchGame(gameID string) error {
	if !m.op.TryLock() {
		return m.Lerr(nil, "busy")
	}
	defer m.op.Unlock()
	if !ValidGameID(gameID) {
		return m.Lerr(nil, "notGameFolder")
	}
	id := GetGameConfig(gameID).ID
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings.ActiveGame = id
	m.settings.GamePath = m.gamePathFor(id)
	m.settings.ActiveProfile = m.activeProfileFor(id)
	if c, ok := m.cats[id]; ok {
		m.cat = c
	}
	m.saveSettings()
	m.loadState()
	return nil
}

func (m *Manager) requireGame() error {
	if !IsGameDirFor(m.activeGameID(), m.settings.GamePath) {
		return m.Lerr(nil, "noGameFolder")
	}
	return nil
}

func (m *Manager) disabledRoot() string {
	if m.isHK() {
		return hkDisabledDir(m.settings.GamePath)
	}
	return filepath.Join(m.settings.GamePath, "BepInEx", "loomfly_disabled")
}

func isConfigFile(rel string) bool {
	return strings.HasPrefix(strings.ToLower(rel), "bepinex/config/")
}

// modFilePath returns where a recorded file currently lives on disk.
func (m *Manager) modFilePath(r *ModRecord, rel string) string {
	if m.isHK() {
		if r.Enabled {
			return filepath.Join(hkManagedDir(m.settings.GamePath), filepath.FromSlash(rel))
		}
		// rel is "Mods/<Folder>/..."
		sub := strings.TrimPrefix(rel, "Mods/")
		return filepath.Join(hkDisabledDir(m.settings.GamePath), filepath.FromSlash(sub))
	}
	if r.Enabled || isConfigFile(rel) {
		return filepath.Join(m.settings.GamePath, filepath.FromSlash(rel))
	}
	return filepath.Join(m.disabledRoot(), r.FullName, filepath.FromSlash(rel))
}

// ---------------------------------------------------------------- downloads

func (m *Manager) download(url, dest, label string) error {
	err := m.fetchTo(url, dest, 0, func(done, total int64) {
		if total > 0 {
			m.taskStep(m.L("downloading", label, humanBytes(done), humanBytes(total)), float64(done)/float64(total))
		} else {
			m.taskStep(m.L("downloadingNoTotal", label, humanBytes(done)), -1)
		}
	})
	var status errStatus
	switch {
	case err == nil:
		return nil
	case errors.As(err, &status):
		return m.Lerr(nil, "downloadHTTP", label, string(status))
	case errors.Is(err, errStalled):
		return m.Lerr(nil, "downloadStalled", label)
	case errors.Is(err, errCut):
		return m.Lerr(err, "downloadInterrupted")
	case errors.Is(err, errNoAnswer):
		return m.Lerr(err, "downloadFailed", label)
	}
	return err
}

type errStatus string

func (e errStatus) Error() string { return string(e) }

var (
	errNoAnswer = errors.New("no answer")
	errStalled  = errors.New("no more data")
	errCut      = errors.New("interrupted")
	errTooBig   = errors.New("too big")
)

// fetchTo downloads a file unless it is already there. limit is the largest size it may have, 0 for any.
func (m *Manager) fetchTo(url, dest string, limit int64, progress func(done, total int64)) error {
	if st, err := os.Stat(dest); err == nil && st.Size() > 0 {
		return nil // cached
	}
	_ = os.MkdirAll(filepath.Dir(dest), 0o755)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("%w: %w", errNoAnswer, err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := m.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", errNoAnswer, err)
	}
	defer resp.Body.Close()
	// Stall watchdog: large packages (1 GB+) may take a long time, which is fine,
	// but if no data arrives for 90 seconds the download is aborted.
	var stalled atomic.Bool
	watchdog := time.AfterFunc(90*time.Second, func() { stalled.Store(true); cancel() })
	defer watchdog.Stop()
	if resp.StatusCode != 200 {
		return errStatus(resp.Status)
	}
	total := resp.ContentLength
	if limit > 0 && total > limit {
		return errTooBig
	}
	f, err := os.CreateTemp(filepath.Dir(dest), filepath.Base(dest)+".*.part") // the same file may be wanted twice at once
	if err != nil {
		return err
	}
	fail := func(err error) error {
		f.Close()
		_ = os.Remove(f.Name())
		return err
	}
	var done int64
	buf := make([]byte, 64*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			watchdog.Reset(90 * time.Second)
			if _, werr := f.Write(buf[:n]); werr != nil {
				return fail(werr)
			}
			done += int64(n)
			if limit > 0 && done > limit {
				return fail(errTooBig)
			}
			if progress != nil {
				progress(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			if stalled.Load() {
				return fail(errStalled)
			}
			return fail(fmt.Errorf("%w: %w", errCut, rerr))
		}
	}
	if err := f.Close(); err != nil {
		return fail(err)
	}
	if err := os.Rename(f.Name(), dest); err != nil {
		_ = os.Remove(f.Name())
		if st, serr := os.Stat(dest); serr == nil && st.Size() > 0 {
			return nil // the other one got there first, and it is in use
		}
		return err
	}
	return nil
}

func humanBytes(n int64) string {
	switch {
	case n > 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n > 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n > 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

func (m *Manager) cachePath(fullName, version string) string {
	return filepath.Join(m.dataDir, "cache", fullName+"-"+version+".zip")
}

// ---------------------------------------------------------------- zip extraction

// cleanZipPath normalises a zip entry name; returns "" if unsafe.
func cleanZipPath(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimLeft(name, "/")
	if name == "" || strings.HasSuffix(name, "/") {
		return ""
	}
	c := path.Clean(name)
	if c == "." || strings.HasPrefix(c, "../") || c == ".." || strings.Contains(c, ":") {
		return ""
	}
	// macOS archive junk: never useful, and an extra "__MACOSX/.../X" folder can confuse
	// mods that scan plugins/ for folders by name (e.g. Architect level packs).
	if strings.HasPrefix(c, "__MACOSX/") || c == "__MACOSX" {
		return ""
	}
	if b := path.Base(c); b == ".DS_Store" || b == "Thumbs.db" || b == "desktop.ini" {
		return ""
	}
	return c
}

var bepinexDirs = map[string]bool{"plugins": true, "patchers": true, "monomod": true, "core": true, "config": true}

// mapModPath decides where a file from a Thunderstore package goes (relative to game root),
// following the same rules as r2modman/Gale for BepInEx games.
func mapModPath(p, fullName string) string {
	segs := strings.Split(p, "/")
	if len(segs) > 1 && strings.EqualFold(segs[0], "BepInEx") {
		segs = segs[1:]
	}
	first := strings.ToLower(segs[0])
	if len(segs) > 1 && bepinexDirs[first] {
		rest := strings.Join(segs[1:], "/")
		if first == "config" {
			return "BepInEx/config/" + rest
		}
		return "BepInEx/" + first + "/" + fullName + "/" + rest
	}
	return "BepInEx/plugins/" + fullName + "/" + strings.Join(segs, "/")
}

func extractFile(zf *zip.File, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, rc)
	cerr := out.Close()
	if err != nil {
		return err
	}
	if cerr == nil && zf.Mode()&0o111 != 0 { // keep scripts and native binaries runnable (Linux/macOS)
		_ = os.Chmod(dest, 0o755)
	}
	return cerr
}

type zipManifest struct {
	Name          string   `json:"name"`
	Namespace     string   `json:"namespace"`
	Author        string   `json:"author"`
	VersionNumber string   `json:"version_number"`
	Description   string   `json:"description"`
	Dependencies  []string `json:"dependencies"`
}

func readZipManifest(zr *zip.Reader) *zipManifest {
	for _, f := range zr.File {
		if strings.EqualFold(cleanZipPath(f.Name), "manifest.json") {
			rc, err := f.Open()
			if err != nil {
				return nil
			}
			b, _ := io.ReadAll(rc)
			rc.Close()
			b = []byte(strings.TrimPrefix(string(b), "\ufeff"))
			var mf zipManifest
			if json.Unmarshal(b, &mf) == nil {
				return &mf
			}
		}
	}
	return nil
}

// installModZip extracts a package into the game and returns the recorded files.
func (m *Manager) installModZip(zr *zip.Reader, fullName string) ([]string, error) {
	var files []string
	n := len(zr.File)
	for i, f := range zr.File {
		p := cleanZipPath(f.Name)
		if p == "" || f.FileInfo().IsDir() {
			continue
		}
		rel := mapModPath(p, fullName)
		dest := filepath.Join(m.settings.GamePath, filepath.FromSlash(rel))
		if isConfigFile(rel) && fileExists(dest) {
			files = append(files, rel) // keep user's existing config
			continue
		}
		m.taskStep(m.L("extracting", path.Base(p)), float64(i+1)/float64(n))
		if err := extractFile(f, dest); err != nil {
			return files, m.Lerr(err, "writeFailed", rel)
		}
		files = append(files, rel)
	}
	return files, nil
}

// ---------------------------------------------------------------- loader (BepInEx)

func (m *Manager) InstallLoader() error {
	return m.run(m.L("taskInstallLoader"), func() error { return m.installLoader(true) })
}

func (m *Manager) installLoader(force bool) error {
	if m.isHK() {
		return m.hkInstallLoader(force)
	}
	if err := m.requireGame(); err != nil {
		return err
	}
	if !force && m.state.Loader != nil {
		return nil
	}
	pkg := m.cat.Get(loaderFullName)
	if pkg == nil || pkg.Latest() == nil {
		if err := m.cat.Refresh(); err != nil {
			return err
		}
		if pkg = m.cat.Get(loaderFullName); pkg == nil {
			return m.Lerr(nil, "loaderNotFound")
		}
	}
	v := pkg.Latest()
	zp := m.cachePath(pkg.FullName, v.VersionNumber)
	if err := m.download(v.DownloadURL, zp, "BepInEx "+v.VersionNumber); err != nil {
		return err
	}
	zrc, err := zip.OpenReader(zp)
	if err != nil {
		_ = os.Remove(zp)
		return m.Lerr(err, "corruptDownload")
	}
	defer zrc.Close()
	// Find the folder that holds winhttp.dll: that's the game-root content.
	prefix := ""
	for _, f := range zrc.File {
		p := cleanZipPath(f.Name)
		if strings.EqualFold(path.Base(p), "winhttp.dll") {
			prefix = strings.TrimSuffix(p, path.Base(p))
			break
		}
	}
	var files []string
	for _, f := range zrc.File {
		p := cleanZipPath(f.Name)
		if p == "" || f.FileInfo().IsDir() || !strings.HasPrefix(p, prefix) {
			continue
		}
		rel := strings.TrimPrefix(p, prefix)
		if rel == "" {
			continue
		}
		low := strings.ToLower(rel)
		if runtime.GOOS == "windows" && (strings.HasSuffix(low, ".so") || strings.HasSuffix(low, ".dylib") || strings.HasSuffix(low, ".sh")) {
			continue
		}
		dest := filepath.Join(m.settings.GamePath, filepath.FromSlash(rel))
		if isConfigFile(rel) && fileExists(dest) {
			continue
		}
		m.taskStep(m.L("copying", rel), -1)
		if err := extractFile(f, dest); err != nil {
			return m.Lerr(err, "writeFailedGame", rel)
		}
		files = append(files, rel)
	}
	for _, d := range []string{"plugins", "patchers", "config"} {
		_ = os.MkdirAll(filepath.Join(m.settings.GamePath, "BepInEx", d), 0o755)
	}
	m.state.Loader = &LoaderRecord{Version: v.VersionNumber, Files: files, InstalledAt: time.Now()}
	if err := prepareRunScript(m.activeGameID(), m.settings.GamePath, bepinexEnabled(m.settings.GamePath)); err != nil {
		return m.Lerr(err, "writeFailedGame", runScript)
	}
	m.taskLog("%s", m.L("loaderInstalled", v.VersionNumber))
	return nil
}

func (m *Manager) doorstopFile() string {
	return filepath.Join(m.settings.GamePath, "doorstop_config.ini")
}

var doorstopEnabledRe = regexp.MustCompile(`(?m)^(\s*enabled\s*=\s*)(true|false)`)

// ModsActive reports whether the loader is installed and enabled.
func (m *Manager) ModsActive() bool {
	if m.isHK() {
		return m.hkModsActive()
	}
	b, err := os.ReadFile(m.doorstopFile())
	if err != nil {
		return false
	}
	mm := doorstopEnabledRe.FindSubmatch(b)
	return mm != nil && string(mm[2]) == "true"
}

func (m *Manager) SetModsActive(on bool) error {
	return m.run(m.L(map[bool]string{true: "taskModsOn", false: "taskVanilla"}[on]), func() error {
		if m.isHK() {
			return m.hkSetModsActive(on)
		}
		if m.state.Loader == nil {
			if !on {
				return nil
			}
			if err := m.installLoader(false); err != nil {
				return err
			}
		}
		b, err := os.ReadFile(m.doorstopFile())
		if err != nil {
			return m.Lerr(err, "doorstopMissing")
		}
		val := "false"
		if on {
			val = "true"
		}
		done := false
		out := doorstopEnabledRe.ReplaceAllFunc(b, func(s []byte) []byte {
			if done {
				return s
			}
			done = true
			sm := doorstopEnabledRe.FindSubmatch(s)
			return append(append([]byte{}, sm[1]...), val...)
		})
		if err := os.WriteFile(m.doorstopFile(), out, 0o644); err != nil {
			return err
		}
		return prepareRunScript(m.activeGameID(), m.settings.GamePath, on) // Linux/macOS launcher script
	})
}

// RemoveAllModding deletes the mod loader and every mod, leaving a vanilla game.
func (m *Manager) RemoveAllModding() error {
	return m.run(m.L("taskRemoveAll"), func() error {
		if m.isHK() {
			return m.hkRemoveAllModding()
		}
		g := m.settings.GamePath
		if err := m.requireGame(); err != nil {
			return err
		}
		for _, f := range []string{"winhttp.dll", "doorstop_config.ini", ".doorstop_version", "changelog.txt", "libdoorstop.so", "libdoorstop.dylib", "run_bepinex.sh"} {
			_ = os.Remove(filepath.Join(g, f))
		}
		if l := m.state.Loader; l != nil && !l.External {
			for _, f := range l.Files { // some packs bring it; not to be confused with one of the game's
				if f == "steam_appid.txt" {
					_ = os.Remove(filepath.Join(g, f))
				}
			}
		}
		if steamRunsScript(m.activeGame().SteamAppID) { // Steam would look for a script that is gone
			m.taskWarn("warnSteamOption")
		}
		if err := os.RemoveAll(filepath.Join(g, "BepInEx")); err != nil {
			return m.Lerr(err, "removeBepFailed")
		}
		m.state.Loader = nil
		m.state.Mods = map[string]*ModRecord{}
		_ = os.Remove(m.fallbackStateFile())
		return nil
	})
}

// ---------------------------------------------------------------- install / resolve

type installStep struct {
	pkg        *TSPackage
	ver        *TSVersion
	dependency bool
}

func (m *Manager) resolve(fullName, version string, asDep bool, plan *[]installStep, seen map[string]bool) error {
	pkg := m.cat.Find(fullName)
	if pkg == nil {
		return m.Lerr(nil, "pkgNotFound", fullName)
	}
	if seen[pkg.FullName] {
		return nil
	}
	seen[pkg.FullName] = true
	ver := pkg.Latest()
	if version != "" {
		if v := pkg.Version(version); v != nil {
			ver = v
		}
	}
	if ver == nil {
		return m.Lerr(nil, "noVersions", fullName)
	}
	for _, dep := range ver.Dependencies {
		dn, dv := ParseDep(dep)
		if IsLoaderPackage(dn) {
			continue
		}
		if rec := m.findInstalled(dn); rec != nil && (m.trying || dv == "" || CompareVersions(rec.Version, dv) >= 0) {
			seen[rec.FullName] = true
			if !rec.Enabled {
				*plan = append(*plan, installStep{pkg: m.cat.Find(dn), ver: nil, dependency: true}) // nil ver => just enable
			}
			continue
		}
		if rec := m.findInstalled(dn); rec != nil && rec.Pinned {
			seen[rec.FullName] = true
			m.taskWarn("warnPinned", rec.Name, rec.Version, dv)
			if !rec.Enabled {
				*plan = append(*plan, installStep{pkg: m.cat.Find(dn), ver: nil, dependency: true})
			}
			continue
		}
		if m.cat.Find(dn) == nil {
			m.taskWarn("warnDepMissing", dep)
			continue
		}
		if err := m.resolve(dn, "", true, plan, seen); err != nil {
			return err
		}
	}
	*plan = append(*plan, installStep{pkg: pkg, ver: ver, dependency: asDep})
	return nil
}

func (m *Manager) findInstalled(fullName string) *ModRecord {
	if r := m.state.Mods[fullName]; r != nil {
		return r
	}
	for k, r := range m.state.Mods {
		if strings.EqualFold(k, fullName) {
			return r
		}
	}
	return nil
}

// Install installs a package (latest or a given version) along with its dependencies. It stops with a BrokenError
// if any of them was made for another version of the game.
func (m *Manager) Install(fullName, version string) error {
	return m.run(m.L("taskInstall", displayName(fullName)), func() error { return m.installIf(fullName, version, false, m.lookBefore) })
}

// InstallAnyway is for when the user has already been told.
func (m *Manager) InstallAnyway(fullName, version string) error {
	return m.run(m.L("taskInstall", displayName(fullName)), func() error { return m.install(fullName, version, false) })
}

func (m *Manager) install(fullName, version string, asDep bool) error {
	return m.installIf(fullName, version, asDep, func([]installStep) error { return nil })
}

func (m *Manager) installIf(fullName, version string, asDep bool, ok func([]installStep) error) error {
	if err := m.requireGame(); err != nil {
		return err
	}
	if m.cat.Get(fullName) == nil && len(m.cat.All()) == 0 {
		if err := m.cat.Refresh(); err != nil {
			return err
		}
	} else if version == "" {
		m.cat.MakeFresh()
	}
	if IsLoaderPackage(fullName) {
		return m.installLoader(true)
	}
	if err := m.installLoader(false); err != nil {
		return err
	}
	var plan []installStep
	if err := m.resolve(fullName, version, asDep, &plan, map[string]bool{}); err != nil {
		return err
	}
	if err := ok(plan); err != nil {
		return err
	}
	for i, st := range plan {
		if st.ver == nil {
			if err := m.setEnabled(st.pkg.FullName, true); err != nil {
				return err
			}
			continue
		}
		m.taskStep(fmt.Sprintf("(%d/%d) %s %s", i+1, len(plan), st.pkg.Name, st.ver.VersionNumber), -1)
		there := ""
		if m.state.Mods[st.pkg.FullName] == nil {
			there = m.looseEntry(st.pkg.FullName)
		}
		if there != "" && m.trying {
			continue // it is always on, and it isn't ours
		}
		if err := m.installVersion(st.pkg, st.ver, st.dependency && there == ""); err != nil {
			return err
		}
		if r := m.state.Mods[st.pkg.FullName]; there != "" && r != nil && slices.ContainsFunc(r.Files, func(f string) bool { return strings.Contains(f, "/"+there+"/") }) {
			r.ByHand = true
		}
	}
	return nil
}

func (m *Manager) installVersion(pkg *TSPackage, ver *TSVersion, asDep bool) error {
	zp, err := m.fetchVersion(pkg, ver)
	if err != nil {
		return err
	}
	if m.isHK() {
		return m.hkInstallModArchive(pkg, ver, zp, asDep)
	}
	zrc, err := zip.OpenReader(zp)
	if err != nil {
		_ = os.Remove(zp)
		return m.Lerr(err, "corruptPkg", pkg.Name)
	}
	defer zrc.Close()

	old := m.state.Mods[pkg.FullName]
	wasDisabled := false
	if old != nil {
		asDep = asDep && old.Dependency // explicit installs stay explicit
		wasDisabled = !old.Enabled
		if err := m.keepPrevious(old, ver.VersionNumber); err != nil {
			return err
		}
		m.removeFiles(old, false)
	}
	files, err := m.installModZip(&zrc.Reader, pkg.FullName)
	rec := &ModRecord{
		FullName: pkg.FullName, Owner: pkg.Owner, Name: pkg.Name, Version: ver.VersionNumber,
		Description: ver.Description, Icon: ver.Icon, Files: files, Enabled: true,
		Dependency: asDep, Dependencies: ver.Dependencies, InstalledAt: time.Now(),
		ByHand: old != nil && old.ByHand,
	}
	m.state.Mods[pkg.FullName] = rec
	if err != nil {
		m.undoUpdate(old)
		return err
	}
	if wasDisabled {
		_ = m.moveFiles(rec, false)
	}
	if st, err := os.Stat(zp); err == nil && st.Size() > 200<<20 {
		zrc.Close()
		_ = os.Remove(zp)
	}
	if old != nil && old.Version != ver.VersionNumber {
		m.taskLog("%s", m.L("updatedLog", pkg.Name, old.Version, ver.VersionNumber))
	} else {
		m.taskLog("%s", m.L("installedLog", pkg.Name, ver.VersionNumber))
	}
	return nil
}

func displayName(fullName string) string {
	_, n, ok := strings.Cut(fullName, "-")
	if !ok {
		return fullName
	}
	return strings.ReplaceAll(n, "_", " ")
}

// InstallLocal installs a .zip or .dll provided by the user (e.g. from Nexus Mods).
func (m *Manager) InstallLocal(fileName string, data []byte) error {
	return m.run(m.L("taskInstall", fileName), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		if err := m.installLoader(false); err != nil {
			return err
		}
		if m.isHK() {
			return m.hkInstallLocal(fileName, data)
		}
		base := strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
		cleanBase := regexp.MustCompile(`[^A-Za-z0-9_.]+`).ReplaceAllString(base, "_")
		ext := strings.ToLower(filepath.Ext(fileName))
		switch ext {
		case ".dll":
			fullName := "Local-" + cleanBase
			rel := "BepInEx/plugins/" + fullName + "/" + filepath.Base(fileName)
			dest := filepath.Join(m.settings.GamePath, filepath.FromSlash(rel))
			if old := m.state.Mods[fullName]; old != nil {
				m.removeFiles(old, false)
			}
			_ = os.MkdirAll(filepath.Dir(dest), 0o755)
			if err := os.WriteFile(dest, data, 0o644); err != nil {
				return err
			}
			m.state.Mods[fullName] = &ModRecord{FullName: fullName, Owner: "Local", Name: cleanBase, Version: "local",
				Description: "local:" + filepath.Base(fileName), Files: []string{rel}, Enabled: true, Local: true, InstalledAt: time.Now()}
			m.taskLog("%s", m.L("installedFileLog", fileName))
			return nil
		case ".zip":
			zr, err := zip.NewReader(strings.NewReader(string(data)), int64(len(data)))
			if err != nil {
				return m.Lerr(err, "badZip")
			}
			for _, f := range zr.File {
				if strings.EqualFold(path.Base(cleanZipPath(f.Name)), "winhttp.dll") {
					return m.Lerr(nil, "zipHasLoader")
				}
			}
			owner, name, version, desc := "Local", cleanBase, "local", "local:"+filepath.Base(fileName)
			var deps []string
			if mf := readZipManifest(zr); mf != nil && mf.Name != "" {
				name = mf.Name
				if mf.Namespace != "" {
					owner = mf.Namespace
				} else if mf.Author != "" {
					owner = mf.Author
				}
				if mf.VersionNumber != "" {
					version = mf.VersionNumber
				}
				if mf.Description != "" {
					desc = mf.Description
				}
				deps = mf.Dependencies
			}
			fullName := owner + "-" + name
			// Strip a single wrapping folder (common in Nexus zips) unless it's a BepInEx layout.
			files, err := m.installLocalZip(zr, fullName)
			if old := m.state.Mods[fullName]; old != nil && err == nil {
				// files overwritten in place; keep record merged
				_ = old
			}
			m.state.Mods[fullName] = &ModRecord{FullName: fullName, Owner: owner, Name: name, Version: version,
				Description: desc, Files: files, Enabled: true, Local: true, Dependencies: deps, InstalledAt: time.Now()}
			if err != nil {
				return err
			}
			m.taskLog("%s", m.L("installedFileLog", name))
			for _, d := range deps {
				dn, _ := ParseDep(d)
				if IsLoaderPackage(dn) || m.findInstalled(dn) != nil {
					continue
				}
				if m.cat.Find(dn) != nil {
					if err := m.install(dn, "", true); err != nil {
						m.taskWarn("depFailed", dn)
					}
				}
			}
			return nil
		}
		return m.Lerr(nil, "unsupportedFormat")
	})
}

func (m *Manager) installLocalZip(zr *zip.Reader, fullName string) ([]string, error) {
	// detect single top-level folder wrapper
	top := ""
	single := true
	for _, f := range zr.File {
		p := cleanZipPath(f.Name)
		if p == "" {
			continue
		}
		seg, _, has := strings.Cut(p, "/")
		if !has {
			single = false
			break
		}
		if top == "" {
			top = seg
		} else if top != seg {
			single = false
			break
		}
	}
	if single && top != "" && !strings.EqualFold(top, "BepInEx") && !bepinexDirs[strings.ToLower(top)] {
		// re-root: build a filtered view
		var files []string
		for _, f := range zr.File {
			p := cleanZipPath(f.Name)
			if p == "" || f.FileInfo().IsDir() {
				continue
			}
			p = strings.TrimPrefix(p, top+"/")
			rel := mapModPath(p, fullName)
			dest := filepath.Join(m.settings.GamePath, filepath.FromSlash(rel))
			if isConfigFile(rel) && fileExists(dest) {
				files = append(files, rel)
				continue
			}
			if err := extractFile(f, dest); err != nil {
				return files, err
			}
			files = append(files, rel)
		}
		return files, nil
	}
	return m.installModZip(zr, fullName)
}

// ---------------------------------------------------------------- remove / enable

func (m *Manager) removeFiles(r *ModRecord, removeConfig bool) {
	if m.isHK() {
		dirs := map[string]bool{}
		for _, f := range r.Files {
			p := m.modFilePath(r, f)
			_ = os.Remove(p)
			dirs[filepath.Dir(p)] = true
		}
		stop := hkModsDir(m.settings.GamePath)
		for d := range dirs {
			removeEmptyDirs(d, stop)
		}
		return
	}
	dirs := map[string]bool{}
	for _, f := range r.Files {
		if isConfigFile(f) && !removeConfig {
			continue
		}
		p := m.modFilePath(r, f)
		_ = os.Remove(p)
		dirs[filepath.Dir(p)] = true
	}
	_ = os.RemoveAll(filepath.Join(m.disabledRoot(), r.FullName))
	for _, base := range []string{"plugins", "patchers", "monomod", "core"} {
		_ = os.RemoveAll(filepath.Join(m.settings.GamePath, "BepInEx", base, r.FullName))
	}
	for d := range dirs {
		removeEmptyDirs(d, filepath.Join(m.settings.GamePath, "BepInEx"))
	}
}

func removeEmptyDirs(dir, stop string) {
	for dir != stop && strings.HasPrefix(dir, stop) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return
		}
		if base := filepath.Base(dir); bepinexDirs[strings.ToLower(base)] && filepath.Dir(dir) == stop {
			return
		}
		_ = os.Remove(dir)
		dir = filepath.Dir(dir)
	}
}

// Dependents lists installed mods that depend on fullName.
func (m *Manager) dependents(fullName string, onlyEnabled bool) []string {
	out := []string{}
	for _, r := range m.state.Mods {
		if onlyEnabled && !r.Enabled {
			continue
		}
		for _, d := range r.Dependencies {
			dn, _ := ParseDep(d)
			if strings.EqualFold(dn, fullName) {
				out = append(out, r.FullName)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

func (m *Manager) Dependents(fullName string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.dependents(fullName, false)
}

func (m *Manager) Uninstall(fullName string, cascade bool) error {
	return m.run(m.L("taskUninstall", displayName(fullName)), func() error { return m.uninstall(fullName, cascade) })
}

func (m *Manager) uninstall(fullName string, cascade bool) error {
	r := m.state.Mods[fullName]
	if r == nil {
		return nil
	}
	if cascade {
		for _, d := range m.dependents(fullName, false) {
			if err := m.uninstall(d, true); err != nil {
				return err
			}
		}
	}
	m.removeFiles(r, m.settings.RemoveConfigOnRemove)
	m.dropPrevious(r.FullName)
	delete(m.state.Mods, fullName)
	m.taskLog("%s", m.L("uninstalledLog", r.Name))
	return nil
}

// orphans returns dependency-only mods that nothing installed requires anymore.
func (m *Manager) orphans() []string {
	out := []string{}
	for k, r := range m.state.Mods {
		if r.Dependency && len(m.dependents(k, false)) == 0 {
			out = append(out, k)
		}
	}
	if len(out) > 0 {
		needs := m.looseNeeds()
		out = slices.DeleteFunc(out, func(k string) bool {
			return slices.ContainsFunc(needs, func(n string) bool { return strings.EqualFold(n, k) })
		})
	}
	sort.Strings(out)
	return out
}

// looseEntry is the folder where a mod already is, put there by hand and in use.
func (m *Manager) looseEntry(fullName string) string {
	if len(m.unmanaged()) == 0 {
		return ""
	}
	for _, a := range m.adoptables() {
		if a.Enabled && strings.EqualFold(a.FullName, fullName) {
			return a.Entry
		}
	}
	return ""
}

// looseNeeds is what the mods put there by hand need, for those that are in the catalog. They are always on.
func (m *Manager) looseNeeds() []string {
	out := []string{}
	if len(m.unmanaged()) == 0 {
		return out
	}
	for _, a := range m.adoptables() {
		p := m.cat.Find(a.FullName)
		if !a.Enabled || a.FullName == "" || p == nil || p.Latest() == nil {
			continue
		}
		for _, d := range p.Latest().Dependencies {
			n, _ := ParseDep(d)
			out = append(out, n)
		}
	}
	return out
}

func (m *Manager) Orphans() []string { m.mu.RLock(); defer m.mu.RUnlock(); return m.orphans() }

func (m *Manager) RemoveOrphans() error {
	return m.run(m.L("taskOrphans"), func() error {
		for {
			o := m.orphans()
			if len(o) == 0 {
				return nil
			}
			for _, k := range o {
				if err := m.uninstall(k, false); err != nil {
					return err
				}
			}
		}
	})
}

func (m *Manager) moveFiles(r *ModRecord, enable bool) error {
	if m.isHK() {
		for _, f := range r.Files {
			live := filepath.Join(hkManagedDir(m.settings.GamePath), filepath.FromSlash(f))
			sub := strings.TrimPrefix(f, "Mods/")
			stored := filepath.Join(hkDisabledDir(m.settings.GamePath), filepath.FromSlash(sub))
			src, dst := live, stored
			if enable {
				src, dst = stored, live
			}
			if !fileExists(src) {
				continue
			}
			_ = os.MkdirAll(filepath.Dir(dst), 0o755)
			_ = os.Remove(dst)
			if err := os.Rename(src, dst); err != nil {
				return m.Lerr(err, "moveFailed", filepath.Base(f))
			}
			removeEmptyDirs(filepath.Dir(src), hkModsDir(m.settings.GamePath))
		}
		return nil
	}
	for _, f := range r.Files {
		if isConfigFile(f) {
			continue
		}
		live := filepath.Join(m.settings.GamePath, filepath.FromSlash(f))
		stored := filepath.Join(m.disabledRoot(), r.FullName, filepath.FromSlash(f))
		src, dst := live, stored
		if enable {
			src, dst = stored, live
		}
		if !fileExists(src) {
			continue
		}
		_ = os.MkdirAll(filepath.Dir(dst), 0o755)
		_ = os.Remove(dst)
		if err := os.Rename(src, dst); err != nil {
			return m.Lerr(err, "moveFailed", filepath.Base(f))
		}
		removeEmptyDirs(filepath.Dir(src), filepath.Dir(m.disabledRoot()))
	}
	if enable {
		_ = os.RemoveAll(filepath.Join(m.disabledRoot(), r.FullName))
	}
	return nil
}

func (m *Manager) setEnabled(fullName string, on bool) error {
	r := m.findInstalled(fullName)
	if r == nil || r.Enabled == on {
		return nil
	}
	if err := m.moveFiles(r, on); err != nil {
		return err
	}
	r.Enabled = on
	if on {
		m.taskLog("%s", m.L("enabledLog", r.Name))
		for _, d := range r.Dependencies {
			dn, _ := ParseDep(d)
			if IsLoaderPackage(dn) {
				continue
			}
			if dr := m.findInstalled(dn); dr != nil {
				if err := m.setEnabled(dr.FullName, true); err != nil {
					return err
				}
			} else if m.cat.Find(dn) != nil {
				if err := m.install(dn, "", true); err != nil {
					return err
				}
			}
		}
	} else {
		m.taskLog("%s", m.L("disabledLog", r.Name))
	}
	return nil
}

func (m *Manager) SetEnabled(fullName string, on, cascade bool) error {
	title := m.L("taskEnable", displayName(fullName))
	if !on {
		title = m.L("taskDisable", displayName(fullName))
	}
	return m.run(title, func() error {
		if !on && cascade {
			for _, d := range m.dependents(fullName, true) {
				if err := m.setEnabled(d, false); err != nil {
					return err
				}
			}
		}
		return m.setEnabled(fullName, on)
	})
}

func (m *Manager) SetAllEnabled(on bool) error {
	return m.run(m.L(map[bool]string{true: "taskEnableAll", false: "taskDisableAll"}[on]), func() error {
		for k := range m.state.Mods {
			if err := m.setEnabled(k, on); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------------------------------------------------------------- updates

type UpdateInfo struct {
	FullName string `json:"fullName"`
	Name     string `json:"name"`
	From     string `json:"from"`
	To       string `json:"to"`
}

func (m *Manager) updates() []UpdateInfo {
	out := []UpdateInfo{}
	for k, r := range m.state.Mods {
		if r.Local || r.Pinned {
			continue
		}
		if p := m.cat.Get(k); p != nil && p.Latest() != nil && CompareVersions(p.Latest().VersionNumber, r.Version) > 0 {
			out = append(out, UpdateInfo{k, r.Name, r.Version, p.Latest().VersionNumber})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (m *Manager) LoaderUpdate() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.isHK() {
		return m.hkLoaderUpdate()
	}
	if m.state.Loader == nil || m.state.Loader.External {
		return ""
	}
	if p := m.cat.Get(loaderFullName); p != nil && p.Latest() != nil && CompareVersions(p.Latest().VersionNumber, m.state.Loader.Version) > 0 {
		return p.Latest().VersionNumber
	}
	return ""
}

func (m *Manager) UpdateAll() error {
	return m.run(m.L("taskUpdateAll"), func() error {
		m.cat.MakeFresh()
		ups := m.updates()
		for i, u := range ups {
			m.taskStep(fmt.Sprintf("(%d/%d) %s", i+1, len(ups), u.Name), -1)
			r := m.state.Mods[u.FullName]
			var broken *BrokenError
			if err := m.installIf(u.FullName, "", r != nil && r.Dependency, m.lookBefore); errors.As(err, &broken) {
				m.taskWarn("warnUpdateBroken", displayName(u.FullName), u.To) // the one that works stays
			} else if err != nil {
				return err
			}
		}
		if len(ups) == 0 {
			m.taskLog("%s", m.L("upToDate"))
		}
		return nil
	})
}

// ---------------------------------------------------------------- profiles

func (m *Manager) Profiles() []Profile {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cur := m.activeGameID()
	out := []Profile{}
	for _, p := range m.profiles {
		g := p.Game
		if g == "" {
			g = GameSilksong
		}
		if g == cur {
			out = append(out, p)
		}
	}
	return out
}

func (m *Manager) profileIndex(name string) int {
	cur := m.activeGameID()
	for i, p := range m.profiles {
		g := p.Game
		if g == "" {
			g = GameSilksong
		}
		if g == cur && strings.EqualFold(p.Name, name) {
			return i
		}
	}
	return -1
}

func (m *Manager) enabledList() []string {
	out := []string{}
	for k, r := range m.state.Mods {
		if r.Enabled && !r.Local {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func (m *Manager) syncActiveProfile() {
	if i := m.profileIndex(m.settings.ActiveProfile); i >= 0 {
		m.profiles[i].Mods = m.enabledList()
		m.saveProfiles()
	}
}

func (m *Manager) uniqueProfileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = m.L("defaultProfile")
	}
	n, i := name, 2
	for m.profileIndex(n) >= 0 {
		n = fmt.Sprintf("%s (%d)", name, i)
		i++
	}
	return n
}

func (m *Manager) CreateProfile(name string, empty bool) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	name = m.uniqueProfileName(name)
	p := Profile{Name: name, Game: m.activeGameID(), Created: time.Now(), Mods: []string{}}
	if !empty {
		p.Mods = m.enabledList()
	}
	m.profiles = append(m.profiles, p)
	m.saveProfiles()
	return name, nil
}

func (m *Manager) RenameProfile(old, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.profileIndex(old)
	if i < 0 {
		return m.Lerr(nil, "profileNotFound")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return m.Lerr(nil, "nameEmpty")
	}
	if j := m.profileIndex(name); j >= 0 && j != i {
		return m.Lerr(nil, "nameTaken")
	}
	if strings.EqualFold(m.settings.ActiveProfile, old) {
		m.setActiveProfileField(m.activeGameID(), name)
		m.saveSettings()
	}
	m.renamePlaytime(m.activeGameID(), m.profiles[i].Name, name)
	m.profiles[i].Name = name
	m.saveProfiles()
	return nil
}

func (m *Manager) DeleteProfile(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.profileIndex(name)
	if i < 0 {
		return nil
	}
	was := m.settings.ActiveProfile
	if strings.EqualFold(was, name) {
		m.setActiveProfileField(m.activeGameID(), "")
	}
	if p := m.profiles[i]; p.OwnSaves || p.OwnConfig {
		// its files may be the ones in the game's folder: put the shared ones back before letting go of it
		err := error(nil)
		if m.isRunning() {
			err = m.Lerr(nil, "closeGameFirst")
		} else {
			err = m.settleSpaces()
		}
		for _, k := range []string{spaceSaves, spaceConfig} {
			if err == nil && (k == spaceSaves && p.OwnSaves || k == spaceConfig && p.OwnConfig) {
				err = m.dropSpace(&p, k)
			}
		}
		if err != nil {
			m.setActiveProfileField(m.activeGameID(), was)
			return err
		}
	}
	m.renamePlaytime(m.activeGameID(), m.profiles[i].Name, "")
	m.profiles = append(m.profiles[:i], m.profiles[i+1:]...)
	m.saveSettings()
	m.saveProfiles()
	return nil
}

// ApplyProfile enables exactly the mods of a profile (installing missing ones) and disables the rest.
func (m *Manager) ApplyProfile(name string) error {
	return m.run(m.L("taskApplyProfile", name), func() error {
		i := m.profileIndex(name)
		if i < 0 {
			return m.Lerr(nil, "profileNotFound")
		}
		_ = os.Remove(m.bisectFile(m.activeGameID())) // choosing a profile ends a search for a faulty mod
		return m.applyModSet(m.profiles[i].Mods, nil, func() { m.setActiveProfileField(m.activeGameID(), m.profiles[i].Name); m.saveSettings() })
	})
}

// applyModSet: wanted are full names (optionally with versions map) that must end up enabled.
func (m *Manager) applyModSet(wanted []string, versions map[string]string, after func()) error {
	m.setActiveProfileField(m.activeGameID(), "") // avoid syncing a half-applied state
	want := map[string]bool{}
	for _, w := range wanted {
		want[w] = true
	}
	for i, w := range wanted {
		m.taskStep(fmt.Sprintf("(%d/%d) %s", i+1, len(wanted), displayName(w)), float64(i)/float64(len(wanted)+1))
		r := m.findInstalled(w)
		v := versions[w]
		if r == nil || (v != "" && r.Version != v && !r.Local) {
			if m.cat.Find(w) == nil {
				m.taskWarn("warnNotOnTS", w)
				continue
			}
			if err := m.install(w, v, false); err != nil {
				return err
			}
		} else if err := m.setEnabled(w, true); err != nil {
			return err
		}
	}
	// closure of dependencies of wanted mods stays enabled
	keep := map[string]bool{}
	var mark func(string)
	mark = func(n string) {
		r := m.findInstalled(n)
		if r == nil || keep[r.FullName] {
			return
		}
		keep[r.FullName] = true
		for _, d := range r.Dependencies {
			dn, _ := ParseDep(d)
			mark(dn)
		}
	}
	for w := range want {
		mark(w)
	}
	for _, r := range m.state.Mods {
		if r.Local && r.Enabled {
			mark(r.FullName)
		}
	}
	for _, d := range m.looseNeeds() {
		mark(d)
		if r := m.findInstalled(d); r != nil && !r.Enabled {
			if err := m.setEnabled(r.FullName, true); err != nil {
				return err
			}
		}
	}
	for k, r := range m.state.Mods {
		if !keep[k] && r.Enabled && !r.Local {
			if err := m.setEnabled(k, false); err != nil {
				return err
			}
		}
	}
	if after != nil {
		after()
	}
	return nil
}

// ---------------------------------------------------------------- config files

func (m *Manager) configDir() string {
	if m.isHK() {
		return unityDataDir(GameHollowKnight, m.settings.GamePath)
	}
	return filepath.Join(m.settings.GamePath, "BepInEx", "config")
}

type ConfigFile struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	Owner string `json:"owner"`
}

func (m *Manager) ConfigFiles() []ConfigFile {
	m.mu.RLock()
	defer m.mu.RUnlock()
	root := m.configDir()
	owners := map[string]string{}
	for _, r := range m.state.Mods {
		for _, f := range r.Files {
			if isConfigFile(f) {
				owners[strings.ToLower(strings.TrimPrefix(f, "BepInEx/config/"))] = r.Name
			}
		}
	}
	out := []ConfigFile{}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		low := strings.ToLower(p)
		if !(strings.HasSuffix(low, ".cfg") || strings.HasSuffix(low, ".json") || strings.HasSuffix(low, ".txt") || strings.HasSuffix(low, ".ini") || strings.HasSuffix(low, ".toml") || strings.HasSuffix(low, ".yaml") || strings.HasSuffix(low, ".yml")) {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		info, _ := d.Info()
		var size int64
		if info != nil {
			size = info.Size()
		}
		out = append(out, ConfigFile{Path: rel, Name: path.Base(rel), Size: size, Owner: owners[strings.ToLower(rel)]})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Path) < strings.ToLower(out[j].Path) })
	return out
}

func (m *Manager) configPath(rel string) (string, error) {
	c := cleanZipPath(rel)
	if c == "" {
		return "", m.Lerr(nil, "invalidPath")
	}
	return filepath.Join(m.configDir(), filepath.FromSlash(c)), nil
}

func (m *Manager) ReadConfig(rel string) (string, error) {
	p, err := m.configPath(rel)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	return string(b), err
}

func (m *Manager) WriteConfig(rel, content string) error {
	p, err := m.configPath(rel)
	if err != nil {
		return err
	}
	if !fileExists(p) {
		return m.Lerr(nil, "fileGone")
	}
	_ = os.WriteFile(p+".bak", mustRead(p), 0o644)
	return os.WriteFile(p, []byte(content), 0o644)
}

func mustRead(p string) []byte { b, _ := os.ReadFile(p); return b }

// ---------------------------------------------------------------- logs

func (m *Manager) ReadLog(kind string, maxLines int) (string, string) {
	var p string
	switch kind {
	case "player":
		p = unityPlayerLog(m.activeGameID(), m.settings.GamePath)
	default:
		if m.isHK() {
			if d := unityDataDir(GameHollowKnight, m.settings.GamePath); d != "" {
				p = filepath.Join(d, "ModLog.txt")
			}
		} else {
			p = filepath.Join(m.settings.GamePath, "BepInEx", "LogOutput.log")
		}
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", p
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return strings.Join(lines, "\n"), p
}

// ---------------------------------------------------------------- unmanaged plugins

// Unmanaged lists folders/dlls in the mods folder that Loomfly doesn't track.
func (m *Manager) Unmanaged() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.unmanaged()
}

func (m *Manager) unmanaged() []string {
	if m.isHK() {
		return m.hkUnmanaged()
	}
	known := map[string]bool{}
	for _, r := range m.state.Mods {
		for _, f := range r.Files {
			parts := strings.Split(f, "/")
			if len(parts) >= 3 && strings.EqualFold(parts[1], "plugins") {
				known[strings.ToLower(parts[2])] = true
			}
		}
	}
	out := []string{}
	entries, _ := os.ReadDir(filepath.Join(m.settings.GamePath, "BepInEx", "plugins"))
	for _, e := range entries {
		if !known[strings.ToLower(e.Name())] {
			out = append(out, e.Name())
		}
	}
	return out
}
