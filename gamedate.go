package main

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// When was the installed version of the game made? A mod from before may not work as expected.
//
// Steam keeps, for each version it installs, a file with the date in which the game's authors uploaded it. That is
// the best answer: it needs no network, and it is right for old versions too. Without it (other stores), the date
// of the latest public version is asked for on the web.

type GameDate struct {
	When time.Time `json:"when"`
	From string    `json:"from"` // steam | web
}

// steamInfoURL gives what Steam says about a game. Steam itself only answers its own program.
var steamInfoURL = "https://api.steamcmd.net/v1/info/"

const webDateLasts = 12 * time.Hour

type gameDates struct {
	mu    sync.Mutex
	sig   string // the version Steam has installed when local was read
	local *GameDate
}

type webDate struct {
	When  time.Time `json:"when"`
	Asked time.Time `json:"asked"`
}

func (m *Manager) webDatesFile() string { return filepath.Join(m.dataDir, "game-dates.json") }

// GameDate is nil if it isn't known. Only with ask does it go to the web.
func (m *Manager) GameDate(ask bool) *GameDate {
	m.mu.RLock()
	id, dir := m.activeGameID(), m.settings.GamePath
	m.mu.RUnlock()
	m.dates.mu.Lock()
	defer m.dates.mu.Unlock()
	app := GetGameConfig(id).SteamAppID
	if acf := steamAppFile(dir, app); acf != "" {
		if sig := acf + fileSig(acf); sig != m.dates.sig {
			m.dates.sig, m.dates.local = sig, steamVersionDate(acf)
		}
		if m.dates.local != nil {
			return m.dates.local
		}
	}
	all := map[string]webDate{}
	readJSON(m.webDatesFile(), &all)
	d := all[id]
	if ask && time.Since(d.Asked) > webDateLasts {
		if when, ok := askGameDate(m.client, app); ok {
			d = webDate{When: when, Asked: time.Now()}
			all[id] = d
			_ = writeJSON(m.webDatesFile(), all)
		}
	}
	if d.When.IsZero() {
		return nil
	}
	return &GameDate{When: d.When, From: "web"}
}

// steamAppFile is where Steam says what it has installed of a game.
func steamAppFile(gameDir, app string) string {
	common := filepath.Dir(gameDir)
	if gameDir == "" || !strings.EqualFold(filepath.Base(common), "common") {
		return ""
	}
	if p := filepath.Join(filepath.Dir(common), "appmanifest_"+app+".acf"); fileExists(p) {
		return p
	}
	return ""
}

var acfDepotRe = regexp.MustCompile(`"(\d+)"\s*\{[^{}]*?"manifest"\s+"(\d+)"`)

func steamVersionDate(acf string) *GameDate {
	b, err := os.ReadFile(acf)
	if err != nil {
		return nil
	}
	text := string(b)
	i := strings.Index(text, `"InstalledDepots"`)
	if i < 0 {
		return nil
	}
	dirs := []string{filepath.Join(filepath.Dir(filepath.Dir(acf)), "depotcache")}
	for _, l := range steamLibrariesForBrowse() {
		dirs = append(dirs, filepath.Join(l, "depotcache")) // it is in Steam's own folder, whatever the disk of the game
	}
	latest := time.Time{}
	for _, d := range acfDepotRe.FindAllStringSubmatch(text[i:], -1) {
		for _, dir := range dirs {
			if t, ok := manifestDate(filepath.Join(dir, d[1]+"_"+d[2]+".manifest")); ok {
				if t.After(latest) {
					latest = t
				}
				break
			}
		}
	}
	if latest.IsZero() {
		return nil
	}
	return &GameDate{When: latest, From: "steam"}
}

// manifestDate reads creation_time from a file of Steam's depotcache: sections with a mark and a length, and in the
// one of the metadata, a protobuf message.
func manifestDate(p string) (time.Time, bool) {
	none := time.Time{}
	f, err := os.Open(p)
	if err != nil {
		return none, false
	}
	defer f.Close()
	for n := 0; n < 8; n++ {
		var head [8]byte
		if _, err := io.ReadFull(f, head[:]); err != nil {
			return none, false
		}
		size := int64(binary.LittleEndian.Uint32(head[4:]))
		if binary.LittleEndian.Uint32(head[:]) != 0x1F4812BE {
			if _, err := f.Seek(size, io.SeekCurrent); err != nil {
				return none, false
			}
			continue
		}
		b, err := io.ReadAll(io.LimitReader(f, min(size, 1<<16)))
		if err != nil {
			return none, false
		}
		for len(b) > 0 {
			key, k := binary.Uvarint(b)
			if k <= 0 {
				return none, false
			}
			v, k2 := binary.Uvarint(b[k:])
			if k2 <= 0 || key&7 != 0 {
				return none, false // the date comes before anything that isn't a number
			}
			if key>>3 == 3 {
				t := time.Unix(int64(v), 0).UTC()
				return t, t.Year() > 2010 && t.Year() < 2200
			}
			b = b[k+k2:]
		}
		return none, false
	}
	return none, false
}

func askGameDate(client *http.Client, app string) (time.Time, bool) {
	c := *client
	c.Timeout = 12 * time.Second
	req, _ := http.NewRequest("GET", steamInfoURL+app, nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.Do(req)
	if err != nil {
		return time.Time{}, false
	}
	defer resp.Body.Close()
	var d struct {
		Data map[string]struct {
			Depots struct {
				Branches map[string]struct {
					When json.RawMessage `json:"timeupdated"`
				} `json:"branches"`
			} `json:"depots"`
		} `json:"data"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&d) != nil {
		return time.Time{}, false
	}
	n, err := strconv.ParseInt(strings.Trim(string(d.Data[app].Depots.Branches["public"].When), `"`), 10, 64)
	if err != nil || n <= 0 {
		return time.Time{}, false
	}
	return time.Unix(n, 0).UTC(), true
}

// ---------------------------------------------------------------- the dates of Hollow Knight's mods

// ModLinks doesn't say when each mod was published, but the server of its file does.

type modDates struct {
	mu  sync.Mutex
	all map[string]string // by address: it includes the version
}

func (m *Manager) modDatesFile() string { return filepath.Join(m.dataDir, "hk-dates.json") }

func (m *Manager) knownDates() map[string]string {
	m.links.mu.Lock()
	defer m.links.mu.Unlock()
	if m.links.all == nil {
		m.links.all = map[string]string{}
		readJSON(m.modDatesFile(), &m.links.all)
	}
	out := make(map[string]string, len(m.links.all))
	for k, v := range m.links.all {
		out[k] = v
	}
	return out
}

// ModDates finds the date of the latest version of these mods.
func (m *Manager) ModDates(names []string) map[string]string {
	known := m.knownDates()
	out, found := map[string]string{}, map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	room := make(chan struct{}, 6)
	c := *m.client
	c.Timeout = 12 * time.Second
	for _, n := range names[:min(len(names), 80)] {
		p := m.cat.Get(n)
		if p == nil || p.Latest() == nil || p.Latest().DownloadURL == "" {
			continue
		}
		u := p.Latest().DownloadURL
		if d := known[u]; d != "" {
			out[n] = d
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			room <- struct{}{}
			defer func() { <-room }()
			req, err := http.NewRequest("HEAD", u, nil)
			if err != nil {
				return
			}
			req.Header.Set("User-Agent", userAgent)
			resp, err := c.Do(req)
			if err != nil {
				return
			}
			resp.Body.Close()
			if t, err := http.ParseTime(resp.Header.Get("Last-Modified")); err == nil && resp.StatusCode == 200 {
				mu.Lock()
				out[n], found[u] = t.UTC().Format(time.RFC3339), t.UTC().Format(time.RFC3339)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(found) > 0 {
		m.links.mu.Lock()
		for k, v := range found {
			m.links.all[k] = v
		}
		_ = writeJSON(m.modDatesFile(), m.links.all)
		m.links.mu.Unlock()
	}
	return out
}

// installedDates are the dates of the versions that are installed, where they are known.
func (m *Manager) installedDates() map[string]string {
	known := map[string]string{}
	if m.isHK() {
		known = m.knownDates()
	}
	out := map[string]string{}
	for k, r := range m.state.Mods {
		if r.Local {
			continue
		}
		p := m.cat.Get(k)
		if p == nil {
			continue
		}
		if v := p.Version(r.Version); v != nil {
			if d := v.DateCreated; d != "" {
				out[k] = d
			} else if d := known[v.DownloadURL]; d != "" {
				out[k] = d
			}
		}
	}
	return out
}
