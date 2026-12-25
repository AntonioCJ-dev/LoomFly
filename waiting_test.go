package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// waitingTest is checkGame with a catalog whose archives hold the test assemblies. what is "name@version" -> file.
func waitingTest(t *testing.T, game string, what map[string]string, pkgs ...*TSPackage) (*Manager, *atomic.Int32) {
	t.Helper()
	m, hits := checkGame(t, game), &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		f := what[strings.TrimSuffix(r.URL.Path[1:], ".zip")]
		if f == "" {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile(filepath.Join("testdata", "modcheck", f))
		if err != nil {
			b = []byte("a picture")
		}
		_, _ = w.Write(mustZip(t, map[string]string{"M.dll": string(b)}))
	}))
	t.Cleanup(srv.Close)
	m.cat.mu.Lock()
	m.cat.packages = pkgs
	for _, p := range pkgs {
		m.cat.byName[p.FullName] = p
		for i := range p.Versions {
			p.Versions[i].DownloadURL = srv.URL + "/" + p.FullName + "@" + p.Versions[i].VersionNumber + ".zip"
		}
	}
	m.cat.mu.Unlock()
	return m, hits
}

const oldDLL, newDLL = "for-old-game.dll", "for-this-game.dll"

func TestWaitingLooksInsideTheNewVersion(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		for _, c := range []struct{ file, state string }{{newDLL, "works"}, {oldDLL, "fails"}, {"picture", "unknown"}} {
			t.Run(game+" "+c.state, func(t *testing.T) {
				m, hits := waitingTest(t, game, map[string]string{"a-Old@2.0.0": c.file}, pkg("a-Old", "Old", nil, "2.0.0", "1.0.0"), pkg("b-New", "New", nil, "2.0.0"))
				if w := m.Waiting(false); len(w) != 1 || w[0].FullName != "a-Old" || w[0].State != "later" || w[0].New != "2.0.0" || len(w[0].Missing) != 7 || hits.Load() != 0 {
					t.Fatalf("%+v", w)
				}
				if w := m.Waiting(true); len(w) != 1 || w[0].State != c.state {
					t.Fatalf("%+v", w)
				}
				if m.state.Mods["a-Old"].Version != "1.0.0" {
					t.Error("looking must not install")
				}
				if w := m.Waiting(true); w[0].State != c.state || hits.Load() != 1 {
					t.Error("examined twice", hits.Load())
				}
				// another version of the game: everything has to be looked at again
				put(t, filepath.Join(managedDir(game, m.settings.GamePath), "PlayMaker.dll"), "new")
				if w := m.Waiting(false); len(w) != 1 || w[0].State != "later" {
					t.Errorf("%+v", w)
				}
			})
		}
	}
}

func TestWaitingWithoutNewVersion(t *testing.T) {
	m, hits := waitingTest(t, GameSilksong, nil, pkg("a-Old", "Old", nil, "1.0.0"))
	if w := m.Waiting(true); len(w) != 1 || w[0].State != "none" || w[0].New != "" || hits.Load() != 0 {
		t.Fatalf("%+v", w)
	}
	// the download fails: said as not known, and tried again the next time
	m, hits = waitingTest(t, GameSilksong, nil, pkg("a-Old", "Old", nil, "2.0.0"))
	for i := 1; i < 3; i++ {
		if w := m.Waiting(true); w[0].State != "later" || hits.Load() != int32(i) {
			t.Fatalf("%+v %d", w, hits.Load())
		}
	}
}

func TestInstallAsksAboutModsForAnotherVersion(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		t.Run(game, func(t *testing.T) {
			m, _ := waitingTest(t, game, map[string]string{"c-Map@1.0.0": newDLL, "d-Lib@1.0.0": oldDLL, "b-New@2.0.0": oldDLL, "b-New@1.0.0": newDLL, "a-Old@2.0.0": oldDLL},
				pkg("c-Map", "Map", []string{"d-Lib-1.0.0"}, "1.0.0"), pkg("d-Lib", "Lib", nil, "1.0.0"), pkg("b-New", "New", nil, "2.0.0", "1.0.0"), pkg("a-Old", "Old", nil, "2.0.0"))
			var e *BrokenError
			if err := m.Install("c-Map", ""); !errors.As(err, &e) || len(e.Mods) != 1 || e.Mods[0].Name != "d-Lib" || len(e.Mods[0].Missing) != 7 {
				t.Fatalf("%v", err)
			}
			if m.state.Mods["c-Map"] != nil || m.state.Mods["d-Lib"] != nil {
				t.Error("something was installed")
			}
			if len(m.History()) != 0 {
				t.Error("nothing changed, but it is in the history")
			}
			must(t, m.InstallAnyway("c-Map", ""))
			if m.state.Mods["c-Map"] == nil || m.state.Mods["d-Lib"] == nil {
				t.Error("not installed")
			}
			// one that already may fail isn't made worse by its update
			must(t, m.Install("a-Old", ""))
		})
	}
}

func TestUpdateAllKeepsWhatWorks(t *testing.T) {
	m, _ := waitingTest(t, GameSilksong, map[string]string{"b-New@2.0.0": oldDLL, "a-Old@2.0.0": newDLL}, pkg("a-Old", "Old", nil, "2.0.0"), pkg("b-New", "New", nil, "2.0.0"))
	must(t, m.UpdateAll())
	if a, b := m.state.Mods["a-Old"].Version, m.state.Mods["b-New"].Version; a != "2.0.0" || b != "1.0.0" {
		t.Error(a, b)
	}
	if w := m.Task().Warn; len(w) != 1 || !strings.Contains(w[0], "New") {
		t.Error(w)
	}
	if len(m.Waiting(false)) != 0 {
		t.Error("still waiting")
	}
}
