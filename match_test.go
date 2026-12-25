package main

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const friendCode = "01234567-89ab-cdef-0123-456789abcdef"

// friendShares answers with a profile code that has these mods: "a-Map 1.2.3" or "a-Map 1.2.3 off".
func friendShares(t *testing.T, mods ...string) {
	t.Helper()
	y := "profileName: Friend\nmods:\n"
	for _, s := range mods {
		f := strings.Fields(s)
		v := strings.Split(f[1], ".")
		on := "true"
		if len(f) > 2 {
			on = "false"
		}
		y += "- name: " + f[0] + "\n  version: {major: " + v[0] + ", minor: " + v[1] + ", patch: " + v[2] + "}\n  enabled: " + on + "\n"
	}
	z := mustZip(t, map[string]string{"export.r2x": y, "BepInEx/config/a.cfg": "x = 1"})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, friendCode) {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("#r2modman\n" + base64.StdEncoding.EncodeToString(z)))
	}))
	old := profileAPI
	profileAPI = srv.URL + "/"
	t.Cleanup(func() { srv.Close(); profileAPI = old })
}

func TestMatchWithFriend(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		t.Run(game, func(t *testing.T) {
			m := historyTest(t, game, pkg("a-Same", "Same", nil, "1.0.0.7"), pkg("b-Lib", "Lib", nil, "1.0.0"), pkg("c-Boss", "Boss", []string{"b-Lib-1.0.0"}, "3.0.0"),
				pkg("d-Map", "Map", nil, "2.0.0", "1.5.0"), pkg("e-Mine", "Mine", nil, "1.0.0"), pkg("f-Off", "Off", nil, "1.0.0"), pkg("g-Gone", "Gone", nil, "9.0.0"), pkg("h-Idle", "Idle", nil, "1.0.0"))
			for _, n := range []string{"a-Same", "d-Map", "e-Mine", "f-Off", "g-Gone", "h-Idle"} {
				must(t, m.Install(n, ""))
			}
			must(t, m.SetEnabled("f-Off", false, false))
			must(t, m.SetEnabled("h-Idle", false, false))
			if _, err := m.CreateProfile("Mine", false); err != nil {
				t.Fatal(err)
			}
			must(t, m.ApplyProfile("Mine"))
			before := modsNow(m)
			friendShares(t, "a-Same 1.0.0", "c-Boss 3.0.0", "d-Map 1.5.0", "f-Off 1.0.0", "g-Gone 8.0.0", "z-Unknown 1.0.0", "h-Idle 1.0.0 off")
			c, err := m.CompareCode("the code: " + friendCode)
			must(t, err)
			want := Comparison{Name: "Friend", Profile: "Mine", Same: []string{"a-Same"},
				Changes: []Change{{Name: "c-Boss", What: "installed", To: "3.0.0"}, {Name: "d-Map", What: "updated", From: "2.0.0", To: "1.5.0"}, {Name: "f-Off", What: "enabled"}, {Name: "e-Mine", What: "disabled"}},
				Cannot:  []Cannot{{Name: "g-Gone", Have: "9.0.0", Want: "8.0.0"}, {Name: "z-Unknown", Want: "1.0.0"}}, ByHand: []string{}}
			if !reflect.DeepEqual(*c, want) {
				t.Fatalf("\n%+v\n%+v", *c, want)
			}
			if modsNow(m) != before {
				t.Error("comparing changed something")
			}
			must(t, m.MatchCode(friendCode))
			if got := modsNow(m); got != "a-Same 1.0.0.7, b-Lib 1.0.0 dep, c-Boss 3.0.0, d-Map 1.5.0, e-Mine 1.0.0 off, f-Off 1.0.0, g-Gone 9.0.0, h-Idle 1.0.0 off" {
				t.Error(got)
			}
			if m.settings.ActiveProfile != "Mine" || !m.state.Mods["d-Map"].Pinned || m.state.Mods["c-Boss"].Pinned {
				t.Error("profile or pins", m.settings.ActiveProfile)
			}
			if c, _ := m.CompareCode(friendCode); len(c.Changes) != 0 || len(c.Same) != 4 {
				t.Errorf("%+v", c)
			}
			must(t, m.GoBack(m.History()[0].ID))
			if got := modsNow(m); got != before {
				t.Errorf("\n%s\n%s", got, before)
			}
			if m.state.Mods["d-Map"].Pinned {
				t.Error("back to the newest version, but it would never be updated")
			}
		})
	}
}

func TestCompareBadCode(t *testing.T) {
	m := historyTest(t, GameSilksong)
	friendShares(t)
	if _, err := m.CompareCode("hello"); err == nil {
		t.Error("accepted")
	}
	if _, err := m.CompareCode(strings.Replace(friendCode, "0", "1", 1)); err == nil {
		t.Error("accepted")
	}
}
