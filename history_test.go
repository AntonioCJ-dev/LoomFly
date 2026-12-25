package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// historyTest serves every version of the given mods.
func historyTest(t *testing.T, game string, pkgs ...*TSPackage) *Manager {
	t.Helper()
	m := testManager(t, game, pkgs...)
	m.running = func() bool { return false }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(mustZip(t, map[string]string{"M.dll": strings.TrimSuffix(r.URL.Path[1:], ".zip")}))
	}))
	t.Cleanup(srv.Close)
	for _, p := range pkgs {
		for i := range p.Versions {
			p.Versions[i].DownloadURL = srv.URL + "/" + p.FullName + "@" + p.Versions[i].VersionNumber + ".zip"
		}
	}
	return m
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// modsNow describes the installed mods, reading the files the game would load.
func modsNow(m *Manager) string {
	out := []string{}
	for _, k := range sortedKeys(m.state.Mods) {
		r := m.state.Mods[k]
		s := k + " " + r.Version
		for _, f := range r.Files {
			if strings.HasSuffix(f, ".dll") && get(m.modFilePath(r, f)) != k+"@"+r.Version {
				s += " BROKEN"
			}
		}
		if !r.Enabled {
			s += " off"
		}
		if r.Dependency {
			s += " dep"
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

func TestHistoryUndoesUpdatesAndInstalls(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		t.Run(game, func(t *testing.T) {
			m := historyTest(t, game, pkg("a-Map", "Map", nil, "2.0.0", "1.0.0"), pkg("b-Lib", "Lib", nil, "1.0.0"), pkg("c-Boss", "Boss", []string{"b-Lib-1.0.0"}, "3.0.0"))
			must(t, m.Install("a-Map", "1.0.0"))
			if h := m.History(); len(h) != 1 || len(h[0].Changes) != 1 || h[0].Changes[0] != (Change{Name: "a-Map", What: "installed", To: "1.0.0"}) {
				t.Fatalf("%+v", h)
			}
			must(t, m.UpdateAll())
			must(t, m.Install("c-Boss", ""))
			must(t, m.SetEnabled("a-Map", false, false))
			h := m.History() // the newest first
			if len(h) != 4 || h[0].Changes[0].What != "disabled" || len(h[1].Changes) != 2 || h[2].Changes[0] != (Change{Name: "a-Map", What: "updated", From: "1.0.0", To: "2.0.0"}) {
				t.Fatalf("%+v", h)
			}
			before := modsNow(m)
			must(t, m.GoBack(h[2].ID))
			if got := modsNow(m); got != "a-Map 1.0.0" {
				t.Fatalf("%q", got)
			}
			// and going back can be undone too
			must(t, m.GoBack(m.History()[0].ID))
			if got := modsNow(m); got != before {
				t.Fatalf("%q, was %q", got, before)
			}
		})
	}
}

func TestHistoryBringsBackWhatWasRemoved(t *testing.T) {
	m := historyTest(t, GameSilksong, pkg("a-Map", "Map", []string{"b-Lib-1.0.0"}, "2.0.0", "1.0.0"), pkg("b-Lib", "Lib", nil, "1.0.0"))
	must(t, m.Install("a-Map", "1.0.0"))
	must(t, m.SetEnabled("a-Map", false, false))
	before := modsNow(m)
	must(t, m.Uninstall("a-Map", false))
	must(t, m.RemoveOrphans())
	h := m.History()
	must(t, m.GoBack(h[1].ID))
	if got := modsNow(m); got != before {
		t.Fatalf("%q, was %q", got, before)
	}
}

func TestHistoryKeepsProfilesApart(t *testing.T) {
	m := historyTest(t, GameSilksong, pkg("a-Map", "Map", nil, "1.0.0"), pkg("b-Boss", "Boss", nil, "1.0.0"))
	must(t, m.Install("a-Map", ""))
	_, _ = m.CreateProfile("One", false)
	_, _ = m.CreateProfile("Two", true)
	must(t, m.ApplyProfile("One"))
	must(t, m.ApplyProfile("Two"))
	must(t, m.Install("b-Boss", ""))
	id := ""
	for _, e := range m.History() {
		if len(e.Changes) > 0 && e.Changes[0].What == "disabled" {
			id = e.ID
		}
	}
	must(t, m.GoBack(id)) // to when "One" was in use
	if m.settings.ActiveProfile != "One" || modsNow(m) != "a-Map 1.0.0" {
		t.Errorf("%q %q", m.settings.ActiveProfile, modsNow(m))
	}
	if i := m.profileIndex("Two"); strings.Join(m.profiles[i].Mods, ",") != "b-Boss" {
		t.Errorf("the other profile changed: %v", m.profiles[i].Mods)
	}
}

func TestHistoryLocalModsAreOnlyTurnedOff(t *testing.T) {
	m := historyTest(t, GameSilksong, pkg("a-Map", "Map", nil, "1.0.0"))
	must(t, m.Install("a-Map", ""))
	must(t, m.InstallLocal("Mine.dll", []byte("mine")))
	h := m.History()
	must(t, m.GoBack(h[0].ID))
	for k, r := range m.state.Mods {
		if r.Local && r.Enabled {
			t.Errorf("%s still on", k)
		}
	}
	if len(m.state.Mods) != 2 {
		t.Error("a file that can't be downloaded again was deleted")
	}
}

func TestHistorySaysWhatItCannotDo(t *testing.T) {
	p := pkg("a-Map", "Map", nil, "2.0.0", "1.0.0")
	m := historyTest(t, GameHollowKnight, p)
	must(t, m.Install("a-Map", "1.0.0"))
	must(t, m.UpdateAll())
	p.Versions = p.Versions[:1] // ModLinks only knows the latest one
	m.dropPrevious("a-Map")
	_ = os.RemoveAll(filepath.Join(m.dataDir, "cache"))
	plan := m.PlanBack(m.History()[0].ID)
	if len(plan.Missing) != 1 || plan.Missing[0] != "a-Map" {
		t.Errorf("%+v", plan)
	}
	must(t, m.GoBack(m.History()[0].ID))
	if got := modsNow(m); got != "a-Map 2.0.0" {
		t.Errorf("%q", got)
	}
}

func TestHistoryIgnoresWhatDoesNotChangeMods(t *testing.T) {
	m := historyTest(t, GameSilksong, pkg("a-Map", "Map", nil, "1.0.0"), pkg("b-Boss", "Boss", nil, "1.0.0"))
	must(t, m.Install("a-Map", ""))
	must(t, m.Install("b-Boss", ""))
	_, _ = m.CreateProfile("One", false)
	own(t, m, "One", spaceConfig, true, false)
	must(t, m.StartBisect())
	_ = m.StopBisect("")
	if h := m.History(); len(h) != 2 {
		t.Errorf("%+v", h)
	}
	if n := NewManager(m.dataDir); len(n.History()) != 2 {
		t.Error("lost when closing")
	}
}
