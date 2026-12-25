//go:build !windows

package main

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// steamManifest imitates one of Steam's files: the list of contents, and then the part with the date.
func steamManifest(depot, gid uint64, made int64) string {
	num := func(b []byte, field int, v uint64) []byte {
		return binary.AppendUvarint(binary.AppendUvarint(b, uint64(field<<3)), v)
	}
	section := func(magic uint32, body []byte) []byte {
		return append(binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, magic), uint32(len(body))), body...)
	}
	meta := num(num(num(nil, 1, depot), 2, gid), 3, uint64(made))
	return string(append(section(0x71F617D0, []byte("the files")), section(0x1F4812BE, meta)...))
}

func dateTest(t *testing.T) (m *Manager, steam string) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("uses Linux folders")
	}
	m, _, _ = spaceTest(t, GameSilksong)
	home, _ := os.UserHomeDir()
	steam = filepath.Join(home, ".local", "share", "Steam")
	m.settings.GamePath = filepath.Join(steam, "steamapps", "common", "Hollow Knight Silksong")
	silksongLinux(t, m.settings.GamePath)
	m.settings.GamePaths[GameSilksong] = m.settings.GamePath
	return m, steam
}

func acf(t *testing.T, steam string, depots ...string) {
	t.Helper()
	s := `"AppState" { "buildid" "5" "InstalledDepots" { `
	for _, d := range depots {
		s += `"` + d + `" { "manifest" "77" "size" "1" } `
	}
	put(t, filepath.Join(steam, "steamapps", "appmanifest_1030300.acf"), s+`} "SharedDepots" { "228989" "228980" } }`)
}

func TestGameDateFromSteam(t *testing.T) {
	m, steam := dateTest(t)
	webDates(t, 1, nil)
	acf(t, steam, "1030303", "1030399")
	made := time.Date(2026, 12, 22, 6, 17, 49, 0, time.UTC)
	put(t, filepath.Join(steam, "depotcache", "1030303_77.manifest"), steamManifest(1030303, 77, made.Unix()))
	put(t, filepath.Join(steam, "depotcache", "1030399_77.manifest"), steamManifest(1030399, 77, made.Add(-900*time.Hour).Unix()))
	put(t, filepath.Join(steam, "depotcache", "1030303_78.manifest"), steamManifest(1030303, 78, made.Add(900*time.Hour).Unix())) // not the one installed
	if got := m.GameDate(false); got == nil || !got.When.Equal(made) || got.From != "steam" {
		t.Fatalf("%+v", got)
	}
	// Steam updates the game with Loomfly open
	put(t, filepath.Join(steam, "steamapps", "appmanifest_1030300.acf"), `"InstalledDepots" { "1030303" { "manifest" "78" } }`)
	if got := m.GameDate(false); got == nil || !got.When.Equal(made.Add(900*time.Hour)) {
		t.Errorf("still the old one: %+v", got)
	}
}

func webDates(t *testing.T, when int64, asked *int) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if asked != nil {
			*asked++
		}
		_, _ = w.Write([]byte(`{"data":{"` + filepath.Base(r.URL.Path) + `":{"depots":{"branches":{"public":{"buildid":"9","timeupdated":"` + strconv.FormatInt(when, 10) + `"},"old":{"timeupdated":"1000"}}}}}}`))
	}))
	t.Cleanup(srv.Close)
	was := steamInfoURL
	steamInfoURL = srv.URL + "/v1/info/"
	t.Cleanup(func() { steamInfoURL = was })
}

func TestGameDateFromTheWeb(t *testing.T) {
	m, _, _ := spaceTest(t, GameSilksong) // not from Steam
	asked, made := 0, time.Date(2026, 12, 23, 3, 56, 13, 0, time.UTC)
	webDates(t, made.Unix(), &asked)
	if got := m.GameDate(false); got != nil || asked != 0 {
		t.Errorf("drawing the page mustn't wait for the web: %+v", got)
	}
	if got := m.GameDate(true); got == nil || !got.When.Equal(made) || got.From != "web" {
		t.Fatalf("%+v", got)
	}
	n := NewManager(m.dataDir)
	if got := n.GameDate(false); got == nil || !got.When.Equal(made) {
		t.Errorf("not remembered: %+v", got)
	}
	n.GameDate(true)
	if asked != 1 {
		t.Errorf("asked %d times", asked)
	}
}

func TestGameDateUnknown(t *testing.T) {
	m, steam := dateTest(t)
	was := steamInfoURL
	steamInfoURL = "http://127.0.0.1:1/"
	defer func() { steamInfoURL = was }()
	acf(t, steam, "1030303")
	put(t, filepath.Join(steam, "depotcache", "1030303_77.manifest"), steamManifest(1030303, 77, 5)[:14]) // damaged
	if got := m.GameDate(true); got != nil {
		t.Errorf("%+v", got)
	}
}

func TestModDates(t *testing.T) {
	a, b := pkg("HK-Old", "Old", nil, "1.0"), pkg("HK-Gone", "Gone", nil, "1.0")
	m := testManager(t, GameHollowKnight, a, b)
	var asked atomic.Int32 // several at once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.Method != "HEAD" {
			t.Error("the whole file was asked for")
		}
		if r.URL.Path == "/gone" {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Last-Modified", "Sun, 11 Jan 2026 22:15:28 GMT")
	}))
	defer srv.Close()
	a.Versions[0].DownloadURL, b.Versions[0].DownloadURL = srv.URL+"/old", srv.URL+"/gone"
	want := "2026-01-11T22:15:28Z"
	if got := m.ModDates([]string{"HK-Old", "HK-Gone", "HK-Nobody"}); len(got) != 1 || got["HK-Old"] != want {
		t.Fatalf("%v", got)
	}
	asked.Store(0)
	n := NewManager(m.dataDir)
	n.cat = m.cat
	if got := n.ModDates([]string{"HK-Old"}); got["HK-Old"] != want || asked.Load() != 0 {
		t.Errorf("asked again: %v", got)
	}
	n.state.Mods["HK-Old"] = &ModRecord{FullName: "HK-Old", Version: "1.0"}
	if got := n.installedDates()["HK-Old"]; got != want {
		t.Errorf("%q", got)
	}
	n.state.Mods["HK-Old"].Version = "0.9" // another version: its date isn't known
	if got := n.installedDates(); len(got) != 0 {
		t.Errorf("%v", got)
	}
}
