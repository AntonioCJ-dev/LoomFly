package main

import (
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed web
var webFS embed.FS

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

type Server struct {
	m       *Manager
	token   string
	addr    string
	onFocus func()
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
}

func (s *Server) catalog() []slimPkg {
	all := s.m.cat.All()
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
		out = append(out, slimPkg{
			FullName: p.FullName, Name: p.Name, Owner: p.Owner, Description: l.Description, Icon: l.Icon,
			Version: l.VersionNumber, Categories: cats, Downloads: p.TotalDownloads(), Rating: p.RatingScore,
			Updated: p.DateUpdated, Created: p.DateCreated, Deprecated: p.IsDeprecated, NSFW: p.HasNSFWContent,
			Pinned: p.IsPinned, URL: p.PackageURL, Website: l.WebsiteURL, Donation: p.DonationLink, Deps: deps,
			Size: l.FileSize, Dependants: dependants[strings.ToLower(p.FullName)],
		})
	}
	return out
}

func (s *Server) state() map[string]any {
	m := s.m
	m.mu.RLock()
	g := m.settings.GamePath
	valid := IsGameDir(g)
	mods := make([]*ModRecord, 0, len(m.state.Mods))
	for _, r := range m.state.Mods {
		mods = append(mods, r)
	}
	sort.Slice(mods, func(i, j int) bool { return strings.ToLower(mods[i].Name) < strings.ToLower(mods[j].Name) })
	ups := m.updates()
	orph := m.orphans()
	loader := m.state.Loader
	settings := m.settings
	profiles := append([]Profile(nil), m.profiles...)
	m.mu.RUnlock()
	return map[string]any{
		"version":        appVersion,
		"settings":       settings,
		"gamePath":       g,
		"gameValid":      valid,
		"gameExe":        FindGameExe(g),
		"loader":         loader,
		"loaderUpdate":   m.LoaderUpdate(),
		"modsActive":     valid && m.ModsActive(),
		"installed":      mods,
		"updates":        ups,
		"orphans":        orph,
		"profiles":       profiles,
		"catalogFetched": m.cat.Fetched(),
		"catalogCount":   len(m.cat.All()),
		"protocolIsUs":   ProtocolHandlerIsUs(),
		"unmanaged":      m.Unmanaged(),
		"platform":       platformName(),
	}
}

func (s *Server) packageDetail(name string) (map[string]any, error) {
	p := s.m.cat.Find(name)
	if p == nil {
		return nil, s.m.Lerr(nil, "pkgNotFoundShort")
	}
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
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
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
	Name    string `json:"name"`
	Old     string `json:"old"`
	Version string `json:"version"`
	Cascade bool   `json:"cascade"`
	Enabled bool   `json:"enabled"`
	Empty   bool   `json:"empty"`
	Path    string `json:"path"`
	Content string `json:"content"`
	Code    string `json:"code"`
	What    string `json:"what"`
	URL     string `json:"url"`
	Active  bool   `json:"active"`
	Vanilla bool   `json:"vanilla"`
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
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) { writeJSONResp(w, s.state()) })
	mux.HandleFunc("GET /api/task", func(w http.ResponseWriter, r *http.Request) { writeJSONResp(w, m.Task()) })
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
	mux.HandleFunc("POST /api/game/path", func(w http.ResponseWriter, r *http.Request) { q := decode(r); reply(w, nil, m.SetGamePath(q.Path)) })
	mux.HandleFunc("POST /api/game/pick", func(w http.ResponseWriter, r *http.Request) {
		p := PickGameExe(m.L("pickExeTitle"), m.L("allFiles"))
		if p == "" {
			reply(w, map[string]bool{"cancelled": true}, nil)
			return
		}
		reply(w, nil, m.SetGamePath(p))
	})
	mux.HandleFunc("GET /api/game/detect", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, map[string]any{"paths": DetectGamePaths()})
	})
	mux.HandleFunc("POST /api/launch", func(w http.ResponseWriter, r *http.Request) {
		if err := m.requireGame(); err != nil {
			writeErr(w, err)
			return
		}
		reply(w, nil, LaunchGame(m.settings.GamePath, m.settings.LaunchMode))
	})
	mux.HandleFunc("POST /api/open", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		g := m.settings.GamePath
		var target string
		switch q.What {
		case "game":
			target = g
		case "plugins":
			target = filepath.Join(g, "BepInEx", "plugins")
		case "config":
			target = filepath.Join(g, "BepInEx", "config")
		case "bepinex":
			target = filepath.Join(g, "BepInEx")
		case "saves":
			target = SavesPath()
		case "data":
			target = m.dataDir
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
			if k == "gamePath" || (k == "activeProfile" && string(v) != `""`) {
				continue
			}
			merged[k] = v
		}
		b, _ := json.Marshal(merged)
		var ns Settings
		_ = json.Unmarshal(b, &ns)
		protoChanged := ns.ProtocolHandler != m.settings.ProtocolHandler
		m.settings = ns
		m.saveSettings()
		m.mu.Unlock()
		var err error
		if protoChanged {
			err = SetProtocolHandler(ns.ProtocolHandler)
		}
		reply(w, nil, err)
	})
	mux.HandleFunc("POST /api/profile/create", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		n, err := m.CreateProfile(q.Name, q.Empty)
		reply(w, map[string]string{"name": n}, err)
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
	mux.HandleFunc("POST /api/clear-cache", func(w http.ResponseWriter, r *http.Request) {
		reply(w, nil, os.RemoveAll(filepath.Join(m.dataDir, "cache")))
	})
	mux.HandleFunc("POST /api/external", func(w http.ResponseWriter, r *http.Request) {
		q := decode(r)
		if s.onFocus != nil {
			s.onFocus()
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
