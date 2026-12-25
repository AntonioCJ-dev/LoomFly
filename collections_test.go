package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTheCollectionsFileIsRight(t *testing.T) {
	b, err := os.ReadFile("collections.json")
	must(t, err)
	f, err := readCollections(b)
	must(t, err)
	langs := []string{"en", "es", "fr", "de", "it", "pt-BR", "ru", "ja", "ko", "zh-CN"}
	seen := map[string]bool{}
	for _, c := range f.Collections {
		if seen[c.Game+c.ID] {
			t.Error("twice", c.ID)
		}
		seen[c.Game+c.ID] = true
		picked := map[string]int{}
		for _, l := range langs {
			if c.Name[l] == "" || c.Text[l] == "" {
				t.Error(c.ID, l)
			}
		}
		for _, m := range c.Mods {
			if strings.HasPrefix(m.Name, "HK-") != (c.Game == GameHollowKnight) {
				t.Error("wrong game", m.Name)
			}
			for _, l := range langs {
				if f.Notes[m.Note][l] == "" {
					t.Error(m.Name, m.Note, l)
				}
			}
			if m.Pick != "" && m.On {
				picked[m.Pick]++
			}
		}
		for k, n := range picked {
			if n != 1 {
				t.Error(c.ID, k, n)
			}
		}
	}
	if len(seen) != 8 {
		t.Error(len(seen))
	}
}

const someCollections = `{"format":1,"notes":{"n":{"en":"Note","es":"Nota"}},"collections":[
 {"id":"x","game":"silksong","name":{"en":"Ex","es":"Equis"},"text":{"en":"T"},"saves":true,"mods":[{"name":"a-One","note":"n","on":true,"pick":"p"},{"name":"b-Two","pick":"p"},{"name":"c-Three","on":true},{"name":"z-Gone","on":true}]},
 {"id":"none","game":"silksong","name":{"en":"N"},"text":{"en":"T"},"mods":[{"name":"z-Gone"}]},
 {"id":"x","game":"hollowknight","name":{"en":"HK"},"text":{"en":"T"},"mods":[{"name":"a-One"}]}]}`

func TestCollections(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { asked++; _, _ = w.Write([]byte(someCollections)) }))
	defer srv.Close()
	old := collectionsURL
	defer func() { collectionsURL = old }()
	collectionsURL = srv.URL
	m := historyTest(t, GameSilksong, pkg("a-One", "One", nil, "1.0.0"), pkg("b-Two", "Two", nil, "1.0.0"), pkg("c-Three", "Three", []string{"d-Lib-1.0.0"}, "1.0.0"), pkg("d-Lib", "Lib", nil, "1.0.0"), pkg("e-Mine", "Mine", nil, "1.0.0"))
	m.settings.Language = "es"
	c := m.Collections(true)
	if len(c) != 1 || c[0].Name != "Equis" || c[0].Text != "T" || !c[0].Saves || len(c[0].Mods) != 3 || c[0].Mods[0].Note != "Nota" {
		t.Fatalf("%+v", c)
	}
	m.Collections(true)
	if asked != 1 {
		t.Error("asked again so soon", asked)
	}
	must(t, m.Install("e-Mine", ""))
	if _, err := m.UseCollection("x", "Equis", []string{"a-One", "b-Two"}, false); err == nil {
		t.Error("two that exclude each other")
	}
	if _, err := m.UseCollection("x", "Equis", []string{"e-Mine"}, false); err == nil {
		t.Error("not in the collection")
	}
	if _, err := m.UseCollection("x", "Equis", nil, false); err == nil {
		t.Error("nothing chosen")
	}
	name, err := m.UseCollection("x", "Equis", []string{"b-Two", "c-Three"}, false)
	must(t, err)
	if got := modsNow(m); name != "Equis" || got != "b-Two 1.0.0, c-Three 1.0.0, d-Lib 1.0.0 dep, e-Mine 1.0.0 off" {
		t.Error(name, got)
	}
	if m.settings.ActiveProfile != "Equis" || len(m.Profiles()) != 1 || len(m.Task().Warn) != 0 {
		t.Error(m.settings.ActiveProfile, m.Profiles(), m.Task().Warn)
	}
	if n, err := m.UseCollection("x", "Equis", []string{"a-One"}, false); err != nil || n != "Equis (2)" {
		t.Error(n, err)
	}
}

func TestCollectionsWithoutNetwork(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("<html>")) }))
	defer srv.Close()
	old := collectionsURL
	defer func() { collectionsURL = old }()
	collectionsURL = srv.URL
	m := historyTest(t, GameSilksong, pkg("SSMP-SSMP", "SSMP", nil, "1.0.0"))
	if c := m.Collections(true); len(c) != 1 || c[0].ID != "multiplayer" {
		t.Errorf("not the ones that come with Loomfly: %+v", c)
	}
	// a newer format than this Loomfly knows
	if _, err := readCollections([]byte(strings.Replace(someCollections, `"format":1`, `"format":2`, 1))); err == nil {
		t.Error("read")
	}
	var f savedCollections
	f.Asked = time.Now()
	f.File = json.RawMessage(someCollections)
	must(t, writeJSON(m.collectionsFile(), f))
	m = NewManager(m.dataDir)
	m.cat.byName = map[string]*TSPackage{"a-One": pkg("a-One", "One", nil, "1.0.0")}
	m.cat.packages = []*TSPackage{m.cat.byName["a-One"]}
	if c := m.Collections(false); len(c) != 1 || c[0].ID != "x" {
		t.Errorf("%+v", c)
	}
}

func TestCollectionAsksAboutBrokenMods(t *testing.T) {
	old := collectionsURL
	defer func() { collectionsURL = old }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(someCollections)) }))
	defer srv.Close()
	collectionsURL = srv.URL
	m, _ := waitingTest(t, GameSilksong, map[string]string{"a-One@1.0.0": oldDLL}, pkg("a-One", "One", nil, "1.0.0"))
	m.Collections(true)
	before := modsNowLoose(m)
	var e *BrokenError
	if _, err := m.UseCollection("x", "X", []string{"a-One"}, false); !errors.As(err, &e) || len(e.Mods) != 1 {
		t.Fatal(err)
	}
	if modsNowLoose(m) != before || len(m.Profiles()) != 0 {
		t.Error("something changed")
	}
	if _, err := m.UseCollection("x", "X", []string{"a-One"}, true); err != nil {
		t.Error(err)
	}
}

func modsNowLoose(m *Manager) string {
	out := ""
	for _, k := range sortedKeys(m.state.Mods) {
		if r := m.state.Mods[k]; r.Enabled {
			out += k + " " + r.Version + ","
		}
	}
	return out
}
