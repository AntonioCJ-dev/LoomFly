package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed web
var webFS embed.FS

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

type Server struct {
	m       *Manager
	token   string
	addr    string
	onFocus func()
	// onMinimize gets the window out of the way after a desktop shortcut started the game.
	onMinimize func()
	// onClose closes the window (and with it Loomfly); with restart set, main starts the updated program.
	onClose func()
	restart atomic.Bool
	updated string       // "ok" or "failed" right after an update, for the page to say so once
	onReady func()       // called when the page asks for its first state
	pageUp  atomic.Int64 // how many times the page has asked for the state
	rescued int          // restarts in a row that the window has needed (rescue.go)
	ready   sync.Once
	// onLook is called with the saved theme and style when they change (the native window repaints its
	// background to match, so resizing never shows a strip of the old colour).
	onLook atomic.Value // func(theme, style string)
	// Linux/macOS: the page pings while it is open and says goodbye when closed, so Loomfly can quit
	// with its window (unix nanoseconds; 0 = never).
	window   chan struct{} // closed when the browser with the window ends
	lastPing atomic.Int64
	byeAt    atomic.Int64
}

type slimPkg struct {
	FullName    string   `json:"fullName"`
	Name        string   `json:"name"`
	Owner       string   `json:"owner"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Version     string   `json:"version"`
	Categories  []string `json:"categories"`
	Downloads   int      `json:"downloads"`
	Rating      int      `json:"rating"`
	Updated     string   `json:"updated"`
	Created     string   `json:"created"`
	Deprecated  bool     `json:"deprecated"`
	NSFW        bool     `json:"nsfw"`
	Pinned      bool     `json:"pinned"`
	URL         string   `json:"url"`
	Website     string   `json:"website"`
	Donation    string   `json:"donation"`
	Deps        []string `json:"deps"`
	Size        int64    `json:"size"`
	Dependants  int      `json:"dependants"`
	Released    string   `json:"released"` // the latest version
}

func (s *Server) catalog() []slimPkg {
	all := s.m.cat.All()
	known := map[string]string{}
	if s.m.isHK() {
		known = s.m.knownDates()
	}
	dependants := map[string]int{}
	for _, p := range all {
		if l := p.Latest(); l != nil {
			for _, d := range l.Dependencies {
				dn, _ := ParseDep(d)
				dependants[strings.ToLower(dn)]++
			}
		}
	}
	out := make([]slimPkg, 0, len(all))
	for _, p := range all {
		l := p.Latest()
		if l == nil || hiddenPackages[p.FullName] || IsLoaderPackage(p.FullName) {
			continue
		}
		deps := []string{}
		for _, d := range l.Dependencies {
			if dn, _ := ParseDep(d); !IsLoaderPackage(dn) {
				deps = append(deps, d)
			}
		}
		cats := []string{}
		for _, c := range p.Categories {
			if !strings.HasPrefix(c, "(Deprecated") {
				cats = append(cats, c)
			}
		}
		released := l.DateCreated
		if released == "" {
			released = known[l.DownloadURL]
		}
		out = append(out, slimPkg{
			FullName: p.FullName, Name: p.Name, Owner: p.Owner, Description: l.Description, Icon: l.Icon,
			Version: l.VersionNumber, Categories: cats, Downloads: p.TotalDownloads(), Rating: p.RatingScore,
			Updated: p.DateUpdated, Created: p.DateCreated, Deprecated: p.IsDeprecated, NSFW: p.HasNSFWContent,
			Pinned: p.IsPinned, URL: p.PackageURL, Website: l.WebsiteURL, Donation: p.DonationLink, Deps: deps,
			Size: l.FileSize, Released: released, Dependants: dependants[strings.ToLower(p.FullName)],
		})
	}
	return out
}

func (s *Server) state() map[string]any {
	m := s.m
	m.mu.RLock()
	activeID := m.activeGameID()
	gameInfo := GetGameConfig(activeID)
	g := m.settings.GamePath
	valid := IsGameDirFor(activeID, g)
	mods := make([]*ModRecord, 0, len(m.state.Mods))
	for _, r := range m.state.Mods {
		mods = append(mods, r)
	}
	sort.Slice(mods, func(i, j int) bool { return strings.ToLower(mods[i].Name) < strings.ToLower(mods[j].Name) })
	ups := m.updates()
	orph := m.orphans()
	dates := m.installedDates()
	loader := m.state.Loader
	previous := m.previousVersions()
	settings := m.settings
	settings.ActiveGame = activeID
	settings.GamePath = g
	settings.ActiveProfile = m.activeProfileFor(activeID)
	// Build games summary for UI switcher & settings.
	allGames := AllGames()
	gamesOut := make([]map[string]any, 0, len(allGames))
	for _, gc := range allGames {
		gp := m.gamePathFor(gc.ID)
		gamesOut = append(gamesOut, map[string]any{
			"id":          gc.ID,
			"name":        gc.Name,
			"shortName":   gc.ShortName,
			"subtitle":    gc.Subtitle,
			"backend":     gc.Backend,
			"steamAppId":  gc.SteamAppID,
			"loaderName":  gc.LoaderName,
			"sourceName":  gc.SourceName,
			"websiteUrl":  gc.WebsiteURL,
			"catalogUrl":  m.effectiveCatalogURL(gc.ID),
			"apiLinksUrl": m.effectiveApiLinksURL(gc.ID),
			"gamePath":    gp,
			"gameValid":   IsGameDirFor(gc.ID, gp),
			"store":       DetectStore(gp),
			"launchMode":  m.launchModeFor(gc.ID),
		})
	}
	m.mu.RUnlock()
	played, playing := m.Playtime()
	steamLine := ""
	if valid {
		steamLine = m.steamLine()
	}
	return map[string]any{
		"version":         appVersion,
		"activeGame":      activeID,
		"gameInfo":        gameInfo,
		"games":           gamesOut,
		"settings":        settings,
		"gamePath":        g,
		"gameValid":       valid,
		"gameExe":         FindGameExeFor(activeID, g),
		"loader":          loader,
		"loaderUpdate":    m.LoaderUpdate(),
		"modsActive":      valid && m.ModsActive(),
		"installed":       mods,
		"updates":         ups,
		"orphans":         orph,
		"profiles":        m.Profiles(),
		"catalogFetched":  m.cat.Fetched(),
		"catalogCount":    len(m.cat.All()),
		"protocolIsUs":    ProtocolHandlerIsUs(),
		"unmanaged":       m.Unmanaged(),
		"trial":           m.TrialNow(),
		"previous":        previous,
		"playtime":        played,
		"playing":         playing,
		"bisect":          m.Bisect(),
		"beforeMilestone": m.BeforeMilestone(),
		"gameDate":        m.GameDate(false),
		"modDates":        dates,
		"ownSaves":        valid && m.ownSavesPossible(),
		"platform":        platformName(),
		"deck":            map[string]any{"deck": deck.Deck, "gameMode": deck.GameMode, "canPrepare": runtime.GOOS == "linux" && !deck.GameMode && steamProgram() != "", "ready": runtime.GOOS == "linux" && m.GameModeReady(), "canSetLine": m.CanSetSteamLine()},
		"run": map[string]any{ // how this install runs: decides the setup hints shown on Linux/macOS
			"host":         runtime.GOOS,
			"build":        gameBuild(activeID, g),
			"wine":         valid && runsThroughWine(activeID, g),
			"native":       valid && nativeUnixBuild(activeID, g),
			"viaSteam":     valid && m.steamLoadsMods(),
			"store":        DetectStore(g),
			"steamLine":    steamLine,
			"steamLineSet": steamLine != "" && m.steamLineSet(),
		},
	}
}

func (s *Server) packageDetail(name string) (map[string]any, error) {
	p := s.m.cat.Find(name)
	if p == nil {
		return nil, s.m.Lerr(nil, "pkgNotFoundShort")
	}
	s.m.cat.enrichFromGitHub(p)
	dependants := []string{}
	for _, o := range s.m.cat.All() {
		if l := o.Latest(); l != nil {
			for _, d := range l.Dependencies {
				if dn, _ := ParseDep(d); strings.EqualFold(dn, p.FullName) {
					dependants = append(dependants, o.FullName)
				}
			}
		}
	}
	sort.Strings(dependants)
	return map[string]any{"package": p, "dependants": dependants}, nil
}

// ---------------------------------------------------------------- http plumbing

func writeJSONResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(400)
	out := map[string]any{"error": err.Error()}
	var b *BrokenError
	if errors.As(err, &b) {
		out["broken"] = b.Mods
	}
	_ = json.NewEncoder(w).Encode(out)
}

func reply(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeErr(w, err)
		return
	}
	if v == nil {
		v = map[string]bool{"ok": true}
	}
	writeJSONResp(w, v)
}

type req struct {
	Name    string   `json:"name"`
	Old     string   `json:"old"`
	Version string   `json:"version"`
	Cascade bool     `json:"cascade"`
	Enabled bool     `json:"enabled"`
	Empty   bool     `json:"empty"`
	Path    string   `json:"path"`
	Content string   `json:"content"`
	Code    string   `json:"code"`
	What    string   `json:"what"`
	URL     string   `json:"url"`
	Game    string   `json:"game"`
	Active  bool     `json:"active"`
	Vanilla bool     `json:"vanilla"`
	Force   bool     `json:"force"`
	On      bool     `json:"on"`
	Names   []string `json:"names"`
	Play    string   `json:"play"`
	Fails   bool     `json:"fails"`
	Section string   `json:"section"`
	Pub     *pubInfo `json:"pub"`
}

func (s *Server) Start() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	s.addr = ln.Addr().String()
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	static := http.FileServer(http.FS(sub))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		static.ServeHTTP(w, r)
	}))
	api := http.NewServeMux()
	s.routes(api)
	mux.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != s.addr {
			http.Error(w, "forbidden", 403)
			return
		}
		tok := r.Header.Get("X-Token")
		if tok == "" {
			tok = r.URL.Query().Get("t")
		}
		if tok != s.token {
			http.Error(w, "forbidden", 403)
			return
		}
		api.ServeHTTP(w, r)
	}))
	go func() { _ = http.Serve(ln, mux) }()
	return "http://" + s.addr + "/index.html?t=" + url.QueryEscape(s.token), nil
}

func decode(r *http.Request) req {
	var q req
	_ = json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&q)
	return q
}

func (s *Server) routes(mux *http.ServeMux) {
	m := s.m
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		st := s.state()
		s.pageUp.Add(1)
		s.ready.Do(func() {
			st["updated"] = s.updated
			if s.onReady != nil {
				go s.onReady()
			}
		})
		writeJSONResp(w, st)
	})
	mux.HandleFunc("POST /api/ping", func(w http.ResponseWriter, r *http.Request) {
		s.lastPing.Store(time.Now().UnixNano())
		s.byeAt.Store(0)
		reply(w, nil, nil)
	})
	mux.HandleFunc("POST /api/bye", func(w http.ResponseWriter, r *http.Request) {
		s.byeAt.Store(time.Now().UnixNano())
		reply(w, nil, nil)
	})
	mux.HandleFunc("GET /api/pad", func(w http.ResponseWriter, r *http.Request) { // the controller, as it changes
		f, ok := w.(http.Flusher)
		if !ok || runtime.GOOS != "linux" {
			http.Error(w, "no", 404)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		ch, stop := pads.listen()
		defer stop()
		fmt.Fprint(w, ": \n\n")
		f.Flush()
		for {
			select {
			case <-r.Context().Done():
				return
			case v := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", v)
				f.Flush()
			}
		}
	})
	mux.HandleFunc("POST /api/pad/seen", func(w http.ResponseWriter, r *http.Request) { // for the report
		windowLog("page: %s", tail(strings.ReplaceAll(decode(r).Content, "\n", " "), 400))
		reply(w, nil, nil)
	})
	mux.HandleFunc("GET /api/page/alive", func(w http.ResponseWriter, r *http.Request) {
		s.pageUp.Add(1)
		writeJSONResp(w, true)
	})
	mux.HandleFunc("POST /api/page/error", func(w http.ResponseWriter, r *http.Request) { // the page sends a few at most
		windowLog("page error: %s", tail(strings.ReplaceAll(decode(r).Content, "\n", " | "), 600))
		reply(w, nil, nil)
	})
	mux.HandleFunc("POST /api/keyboard", func(w http.ResponseWriter, r *http.Request) { // Steam's own, on the screen
		reply(w, nil, OpenURL("steam://open/keyboard"))
	})
	mux.HandleFunc("POST /api/deck/prepare", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.PrepareGameMode()) })
	mux.HandleFunc("POST /api/steam-line", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.SetSteamLine()) })
	mux.HandleFunc("POST /api/quit", func(w http.ResponseWriter, r *http.Request) {
		reply(w, nil, nil)
		time.AfterFunc(200*time.Millisecond, func() {
			if s.onClose != nil {
				s.onClose()
			}
		})
	})
	mux.HandleFunc("GET /api/task", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, struct {
			TaskInfo
			Play  *PlayRequest `json:"play,omitempty"`
			Plays int          `json:"plays"`
		}{m.Task(), m.takePlayRequest(), m.PlayTurns()})
	})
	mux.HandleFunc("GET /api/app-update", func(w http.ResponseWriter, r *http.Request) {
		v, err := m.AppUpdate(r.URL.Query().Get("force") == "1")
		reply(w, v, err)
	})
	mux.HandleFunc("POST /api/app-update/install", func(w http.ResponseWriter, r *http.Request) {
		v, err := m.InstallUpdate()
		reply(w, map[string]string{"version": v}, err)
		if err == nil {
			s.restart.Store(true)
			time.AfterFunc(900*time.Millisecond, func() {
				if s.onClose != nil {
					s.onClose()
				}
			})
		}
	})
	mux.HandleFunc("GET /api/saves", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"backups": m.SaveBackups(), "files": len(saveFiles(m.savesDir())), "dir": m.savesDir()})
	})
	mux.HandleFunc("POST /api/saves/backup", func(w http.ResponseWriter, r *http.Request) {
		n, err := m.BackupSaves(backupManual)
		reply(w, map[string]string{"id": n}, err)
	})
	mux.HandleFunc("POST /api/saves/restore", func(w http.ResponseWriter, r *http.Request) { q := decode(r); reply(w, nil, m.RestoreSaves(q.Name)) })
	mux.HandleFunc("POST /api/saves/delete", func(w http.ResponseWriter, r *http.Request) { q := decode(r); reply(w, nil, m.DeleteBackup(q.Name)) })
	mux.HandleFunc("GET /api/adoptable", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"mods": m.Adoptables()})
	})
	mux.HandleFunc("POST /api/adopt", func(w http.ResponseWriter, r *http.Request) {
		n, err := m.Adopt(decode(r).Names)
		reply(w, map[string]int{"count": n}, err)
	})
	mux.HandleFunc("POST /api/rollback", func(w http.ResponseWriter, r *http.Request) { q := decode(r); reply(w, nil, m.Rollback(q.Name)) })
	mux.HandleFunc("POST /api/pin", func(w http.ResponseWriter, r *http.Request) { q := decode(r); reply(w, nil, m.SetPinned(q.Name, q.On)) })
	mux.HandleFunc("POST /api/favorite", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		m.SetFavorite(q.Name, q.On)
		reply(w, nil, nil)
	})
	mux.HandleFunc("POST /api/shortcut", func(w http.ResponseWriter, r *http.Request) {
		p, err := m.CreateShortcut(decode(r).Name)
		reply(w, map[string]string{"path": p}, err)
	})
	mux.HandleFunc("GET /api/diagnose", func(w http.ResponseWriter, r *http.Request) { writeJSONResp(w, m.Diagnose()) })
	mux.HandleFunc("POST /api/bisect/start", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.StartBisect()) })
	mux.HandleFunc("POST /api/bisect/answer", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.AnswerBisect(decode(r).Fails)) })
	mux.HandleFunc("POST /api/bisect/stop", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.StopBisect(decode(r).Name)) })
	mux.HandleFunc("POST /api/minimize", func(w http.ResponseWriter, r *http.Request) {
		if s.onMinimize != nil {
			s.onMinimize()
		}
		reply(w, nil, nil)
	})
	mux.HandleFunc("GET /api/catalog", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"packages": s.catalog(), "categories": m.cat.Categories(), "fetched": m.cat.Fetched()})
	})
	mux.HandleFunc("POST /api/catalog/refresh", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.cat.Refresh()) })
	mux.HandleFunc("GET /api/package", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.packageDetail(r.URL.Query().Get("name"))
		reply(w, v, err)
	})
	mux.HandleFunc("GET /api/readme", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		kind := q.Get("kind")
		if kind != "changelog" {
			kind = "readme"
		}
		md, err := m.cat.fetchText(kind, q.Get("name"), q.Get("version"))
		reply(w, map[string]string{"markdown": md}, err)
	})
	mux.HandleFunc("GET /api/dependents", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"dependents": m.Dependents(r.URL.Query().Get("name"))})
	})
	mux.HandleFunc("POST /api/install", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		if q.Force {
			reply(w, nil, m.InstallAnyway(q.Name, q.Version))
			return
		}
		reply(w, nil, m.Install(q.Name, q.Version))
	})
	mux.HandleFunc("POST /api/uninstall", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.Uninstall(q.Name, q.Cascade))
	})
	mux.HandleFunc("POST /api/enable", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.SetEnabled(q.Name, q.Enabled, q.Cascade))
	})
	mux.HandleFunc("POST /api/enable-all", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.SetAllEnabled(q.Enabled))
	})
	mux.HandleFunc("POST /api/update-all", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.UpdateAll()) })
	mux.HandleFunc("POST /api/remove-orphans", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.RemoveOrphans()) })
	mux.HandleFunc("POST /api/loader/install", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.InstallLoader()) })
	mux.HandleFunc("POST /api/loader/remove-all", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.RemoveAllModding()) })
	mux.HandleFunc("POST /api/mods-active", func(w http.ResponseWriter, r *http.Request) { q := decode(r); reply(w, nil, m.SetModsActive(q.Active)) })
	mux.HandleFunc("POST /api/game/switch", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.SwitchGame(q.Game))
	})
	mux.HandleFunc("POST /api/game/path", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.SetGamePathFor(q.Game, q.Path))
	})
	mux.HandleFunc("POST /api/game/pick", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		gid := q.Game
		if gid == "" {
			gid = m.activeGameID()
		}
		if !hasNativePicker() { // macOS/Linux: the page shows its own folder browser
			reply(w, map[string]bool{"cancelled": true, "browse": true}, nil)
			return
		}
		p := PickGameExeFor(gid, m.L("pickExeTitle"), m.L("allFiles"))
		if p == "" {
			reply(w, map[string]bool{"cancelled": true}, nil)
			return
		}
		reply(w, nil, m.SetGamePathFor(gid, p))
	})
	// Folder browser for systems without a native picker: lists sub-folders and marks game folders.
	mux.HandleFunc("GET /api/fs", func(w http.ResponseWriter, r *http.Request) {
		gid := r.URL.Query().Get("game")
		if !ValidGameID(gid) {
			gid = m.activeGameID()
		}
		writeJSONResp(w, browseDir(gid, r.URL.Query().Get("path"), map[string][]string{"1": {".dll", ".csproj"}, "icon": {".png", ".jpg", ".jpeg"}}[r.URL.Query().Get("dev")]...))
	})
	mux.HandleFunc("GET /api/game/detect", func(w http.ResponseWriter, r *http.Request) {
		gid := r.URL.Query().Get("game")
		if gid == "" {
			gid = m.activeGameID()
		}
		writeJSONResp(w, map[string]any{"paths": DetectGamePathsFor(gid)})
	})
	mux.HandleFunc("POST /api/game/find", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"found": m.FindMissing()})
	})
	mux.HandleFunc("POST /api/launch", func(w http.ResponseWriter, r *http.Request) {
		if err := m.requireGame(); err != nil {
			writeErr(w, err)
			return
		}
		if m.ownProfile() != nil && !m.ownSavesPossible() { // rather than playing with the usual ones unawares
			writeErr(w, m.Lerr(nil, "ownNotHere"))
			return
		}
		if err := m.SettleNow(); err != nil { // the right saves, or no game
			writeErr(w, err)
			return
		}
		gid := m.activeGameID()
		warn := ""
		if m.settings.BackupSaves && m.ModsActive() { // never a reason not to play
			if _, err := m.BackupSaves(backupAuto); err != nil {
				warn = err.Error()
			}
		}
		m.noteLaunch(gid)
		if m.ModsActive() {
			m.GameChangeSeen()
		}
		if !m.isRunning() {
			m.keepScreen(m.launchArgs())
		}
		if p := m.ownProfile(); p != nil {
			reply(w, map[string]string{"warn": warn}, m.PlayOwn(p))
			return
		}
		err := m.launchGame()
		if errors.Is(err, errUseLauncher) {
			err = m.Lerr(nil, "launchFromLauncher")
		}
		reply(w, map[string]string{"warn": warn}, err)
	})
	mux.HandleFunc("GET /api/steam-line", func(w http.ResponseWriter, r *http.Request) {
		m.mu.RLock()
		defer m.mu.RUnlock()
		writeJSONResp(w, map[string]bool{"set": m.steamLineSet()})
	})
	mux.HandleFunc("POST /api/open", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		gid := q.Game
		if gid == "" {
			gid = m.activeGameID()
		}
		g := m.gamePathFor(gid)
		isHK := GetGameConfig(gid).Backend == BackendModLinks
		var target string
		switch q.What {
		case "game":
			target = g
		case "plugins":
			if isHK {
				target = hkModsDir(g)
			} else {
				target = filepath.Join(g, "BepInEx", "plugins")
			}
		case "config":
			if isHK {
				target = unityDataDir(gid, m.gamePathFor(gid))
			} else {
				target = filepath.Join(g, "BepInEx", "config")
			}
		case "bepinex":
			if isHK {
				target = hkManagedDir(g)
			} else {
				target = filepath.Join(g, "BepInEx")
			}
		case "saves":
			target = unityDataDir(gid, m.gamePathFor(gid))
		case "data":
			target = m.dataDir
		case "backups":
			target = m.backupsDir()
		case "mod":
			m.mu.RLock()
			rec := m.findInstalled(q.Name)
			if rec != nil {
				for _, f := range rec.Files {
					if !isConfigFile(f) {
						target = filepath.Dir(m.modFilePath(rec, f))
						break
					}
				}
			}
			m.mu.RUnlock()
		case "configfile":
			p, err := m.configPath(q.Path)
			if err != nil {
				writeErr(w, err)
				return
			}
			target = p
		case "publish":
			target = m.pubDir()
		case "project":
			if l, ok := m.devLink(q.Name); ok {
				if target = projectDir(l); target == "" {
					target = filepath.Dir(l.Path)
				}
			}
		case "steamgame":
			reply(w, nil, OpenURL("steam://gameproperties/"+GetGameConfig(gid).SteamAppID))
			return
		case "url":
			if !strings.HasPrefix(q.URL, "https://") && !strings.HasPrefix(q.URL, "http://") {
				writeErr(w, m.Lerr(nil, "invalidLink"))
				return
			}
			reply(w, nil, OpenURL(q.URL))
			return
		}
		if target == "" {
			writeErr(w, m.Lerr(nil, "nothingToOpen"))
			return
		}
		_ = os.MkdirAll(target, 0o755)
		reply(w, nil, OpenPath(target))
	})
	mux.HandleFunc("POST /api/local-install", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("filename")
		data, err := io.ReadAll(io.LimitReader(r.Body, 1<<30))
		if err != nil {
			writeErr(w, err)
			return
		}
		reply(w, nil, m.InstallLocal(name, data))
	})
	mux.HandleFunc("POST /api/settings", func(w http.ResponseWriter, r *http.Request) {
		var patch map[string]json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&patch)
		m.mu.Lock()
		cur, _ := json.Marshal(m.settings)
		var merged map[string]json.RawMessage
		_ = json.Unmarshal(cur, &merged)
		for k, v := range patch {
			if k == "gamePath" || k == "activeGame" || (k == "activeProfile" && string(v) != `""`) {
				continue
			}
			merged[k] = v
		}
		b, _ := json.Marshal(merged)
		var ns Settings
		_ = json.Unmarshal(b, &ns)
		if ns.GamePaths == nil {
			ns.GamePaths = map[string]string{}
		}
		if ns.LaunchModes == nil {
			ns.LaunchModes = map[string]string{}
		}
		if ns.ActiveProfiles == nil {
			ns.ActiveProfiles = map[string]string{}
		}
		protoChanged := ns.ProtocolHandler != m.settings.ProtocolHandler
		m.settings = ns
		if m.settings.ActiveProfile == "" {
			m.setActiveProfileField(m.activeGameID(), "")
		}
		// Keep Hollow Knight catalog URLs updated if user changed them.
		if hkCat, ok := m.cats[GameHollowKnight]; ok {
			hkCat.SetURLs(m.effectiveCatalogURL(GameHollowKnight), m.effectiveApiLinksURL(GameHollowKnight))
		}
		m.saveSettings()
		theme, style := m.settings.Theme, m.settings.Style
		m.mu.Unlock()
		if f, ok := s.onLook.Load().(func(string, string)); ok && f != nil {
			f(theme, style)
		}
		var err error
		if protoChanged {
			err = SetProtocolHandler(ns.ProtocolHandler)
		}
		if _, ok := patch["activeProfile"]; ok && err == nil {
			err = m.SettleNow()
		}
		reply(w, nil, err)
	})
	mux.HandleFunc("POST /api/profile/create", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		n, err := m.CreateProfile(q.Name, q.Empty)
		reply(w, map[string]string{"name": n}, err)
	})
	mux.HandleFunc("POST /api/profile/duplicate", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		n, err := m.DuplicateProfile(q.Old, q.Name)
		reply(w, map[string]string{"name": n}, err)
	})
	mux.HandleFunc("POST /api/profile/args", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.SetProfileArgs(q.Name, q.Content))
	})
	mux.HandleFunc("GET /api/keys", func(w http.ResponseWriter, r *http.Request) { writeJSONResp(w, map[string]any{"binds": m.Keys()}) })
	mux.HandleFunc("POST /api/keys", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.SetKey(q.Path, q.Section, q.Name, q.Content))
	})
	mux.HandleFunc("POST /api/report/author", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		a, err := m.AuthorReport(q.Name, q.Content)
		reply(w, a, err)
	})
	mux.HandleFunc("GET /api/report", func(w http.ResponseWriter, r *http.Request) { writeJSONResp(w, map[string]string{"text": m.Report()}) })
	mux.HandleFunc("POST /api/profile/own", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.SetProfileOwn(q.Name, q.What, q.On, q.Empty))
	})
	mux.HandleFunc("GET /api/preflight", func(w http.ResponseWriter, r *http.Request) { writeJSONResp(w, m.Preflight()) })
	mux.HandleFunc("POST /api/preflight/fix", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.FixNeeds()) })
	mux.HandleFunc("POST /api/preflight/ignore", func(w http.ResponseWriter, r *http.Request) { m.IgnoreNeeds(); reply(w, nil, nil) })
	mux.HandleFunc("GET /api/game-date", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"date": m.GameDate(true)})
	})
	mux.HandleFunc("POST /api/mod-dates", func(w http.ResponseWriter, r *http.Request) { writeJSONResp(w, m.ModDates(decode(r).Names)) })
	mux.HandleFunc("GET /api/modcheck", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"broken": m.BrokenMods(), "fine": m.CheckedMods()})
	})
	mux.HandleFunc("GET /api/history", func(w http.ResponseWriter, r *http.Request) {
		m.mu.RLock()
		list := m.History()
		m.mu.RUnlock()
		for i := range list {
			list[i].Before = nil // only Loomfly needs it
		}
		writeJSONResp(w, map[string]any{"entries": append([]HistoryEntry{}, list...)})
	})
	mux.HandleFunc("GET /api/history/plan", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, m.PlanBack(r.URL.Query().Get("id")))
	})
	mux.HandleFunc("POST /api/history/back", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.GoBack(decode(r).Name)) })
	mux.HandleFunc("GET /api/waiting", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"mods": m.Waiting(r.URL.Query().Get("ask") == "1")})
	})
	mux.HandleFunc("GET /api/news", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, m.CatalogNews(r.URL.Query().Get("seen") == "1"))
	})
	mux.HandleFunc("POST /api/profile/rename", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.RenameProfile(q.Old, q.Name))
	})
	mux.HandleFunc("POST /api/profile/delete", func(w http.ResponseWriter, r *http.Request) { q := decode(r); reply(w, nil, m.DeleteProfile(q.Name)) })
	mux.HandleFunc("POST /api/profile/apply", func(w http.ResponseWriter, r *http.Request) { q := decode(r); reply(w, nil, m.ApplyProfile(q.Name)) })
	mux.HandleFunc("POST /api/profile/share", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		code, err := m.ShareCode(q.Name)
		reply(w, map[string]string{"code": code}, err)
	})
	mux.HandleFunc("GET /api/collections", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"collections": m.Collections(true)})
	})
	mux.HandleFunc("POST /api/collections/use", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		n, err := m.UseCollection(q.Code, q.Name, q.Names, q.Force)
		reply(w, map[string]string{"name": n}, err)
	})
	mux.HandleFunc("POST /api/profile/compare", func(w http.ResponseWriter, r *http.Request) {
		c, err := m.CompareCode(decode(r).Code)
		reply(w, c, err)
	})
	mux.HandleFunc("POST /api/profile/match", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.MatchCode(decode(r).Code)) })
	mux.HandleFunc("POST /api/profile/import-code", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		n, err := m.ImportCode(q.Code)
		reply(w, map[string]string{"name": n}, err)
	})
	mux.HandleFunc("POST /api/profile/import-file", func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(io.LimitReader(r.Body, 256<<20))
		if err != nil {
			writeErr(w, err)
			return
		}
		fn := strings.TrimSuffix(filepath.Base(r.URL.Query().Get("filename")), filepath.Ext(r.URL.Query().Get("filename")))
		n, err := m.ImportProfileZip(data, fn)
		reply(w, map[string]string{"name": n}, err)
	})
	mux.HandleFunc("GET /api/profile/export-file", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		data, err := m.buildProfileZip(name)
		if err != nil {
			writeErr(w, err)
			return
		}
		fn := name
		if fn == "" {
			fn = "Loomfly"
		}
		fn = strings.Map(func(c rune) rune {
			if strings.ContainsRune(`\/:*?"<>|`, c) {
				return '_'
			}
			return c
		}, fn)
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+fn+`.r2z"`)
		_, _ = w.Write(data)
	})
	mux.HandleFunc("GET /api/configs", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"files": m.ConfigFiles()})
	})
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		c, err := m.ReadConfig(r.URL.Query().Get("path"))
		reply(w, map[string]string{"content": c}, err)
	})
	mux.HandleFunc("POST /api/config", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.WriteConfig(q.Path, q.Content))
	})
	mux.HandleFunc("GET /api/log", func(w http.ResponseWriter, r *http.Request) {
		c, p := m.ReadLog(r.URL.Query().Get("kind"), 3000)
		writeJSONResp(w, map[string]string{"content": c, "path": p})
	})
	mux.HandleFunc("GET /api/dev", func(w http.ResponseWriter, r *http.Request) { writeJSONResp(w, m.DevMods()) })
	mux.HandleFunc("GET /api/dev/log", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, m.DevLog(r.URL.Query().Get("id")))
	})
	mux.HandleFunc("GET /api/dev/new", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"kinds": m.ModKinds(), "folder": modsFolder(), "sdk": dotnetPath() != ""})
	})
	mux.HandleFunc("POST /api/dev/new", func(w http.ResponseWriter, r *http.Request) {
		var n newMod
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&n)
		p, err := m.NewMod(n)
		reply(w, map[string]string{"path": p}, err)
	})
	mux.HandleFunc("POST /api/dev/build", func(w http.ResponseWriter, r *http.Request) {
		res, err := m.DevBuild(decode(r).Name)
		reply(w, res, err)
	})
	mux.HandleFunc("POST /api/dev/quit", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.DevQuit(25*time.Second)) })
	mux.HandleFunc("GET /api/dev/changes", func(w http.ResponseWriter, r *http.Request) {
		l, err := m.DevChanges(r.URL.Query().Get("id"))
		reply(w, l, err)
	})
	mux.HandleFunc("POST /api/dev/pick", func(w http.ResponseWriter, r *http.Request) {
		if !hasNativePicker() {
			reply(w, map[string]bool{"browse": true}, nil)
			return
		}
		if decode(r).What == "icon" {
			reply(w, map[string]string{"path": PickPicture(m.L("pickIcon"))}, nil)
			return
		}
		reply(w, map[string]string{"path": PickModProject(m.L("pickDevTitle"))}, nil)
	})
	mux.HandleFunc("POST /api/dev/link", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.DevLink(decode(r).Path)) })
	mux.HandleFunc("POST /api/dev/unlink", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.DevUnlink(decode(r).Name)) })
	mux.HandleFunc("POST /api/dev/pub", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		d, err := m.PubDraft(q.Name, q.Pub)
		reply(w, d, err)
	})
	mux.HandleFunc("POST /api/dev/pub/zip", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		z, err := m.PubZip(q.Name, q.Pub)
		reply(w, z, err)
	})
	mux.HandleFunc("POST /api/dev/trial", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		if q.On {
			reply(w, nil, m.TrialStart(q.Name, q.Names))
			return
		}
		reply(w, nil, m.TrialEnd())
	})
	mux.HandleFunc("POST /api/dev/pub/link", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		reply(w, nil, m.PubLink(q.URL, q.Code))
	})
	mux.HandleFunc("POST /api/dev/sync", func(w http.ResponseWriter, r *http.Request) { reply(w, nil, m.DevSync(decode(r).Name)) })
	mux.HandleFunc("POST /api/clear-cache", func(w http.ResponseWriter, r *http.Request) {
		reply(w, nil, os.RemoveAll(filepath.Join(m.dataDir, "cache")))
	})
	mux.HandleFunc("POST /api/external", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		if s.onFocus != nil {
			s.onFocus()
		}
		if q.Play != "" {
			m.requestPlay(q.Play)
		}
		if q.URL != "" {
			go s.handleExternalURL(q.URL)
		}
		reply(w, nil, nil)
	})
}

// handleExternalURL processes ror2mm://v1/install/thunderstore.io/{owner}/{name}/{version}/
func (s *Server) handleExternalURL(u string) {
	low := strings.ToLower(u)
	if !strings.HasPrefix(low, "ror2mm://") {
		return
	}
	parts := strings.Split(strings.Trim(u[len("ror2mm://"):], "/"), "/")
	// v1 / install / thunderstore.io / owner / name / version
	if len(parts) >= 6 && parts[1] == "install" {
		full := parts[3] + "-" + parts[4]
		if s.m.cat.Find(full) == nil {
			_ = s.m.cat.Refresh()
		}
		if s.m.cat.Find(full) == nil {
			s.m.beginTask(s.m.L("taskInstall", displayName(full)))
			s.m.endTask(s.m.Lerr(nil, "notSilksongMod"))
			return
		}
		_ = s.m.Install(full, parts[5])
	}
}
