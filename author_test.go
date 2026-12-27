package main

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func brokenGame(t *testing.T, web string) *Manager {
	a := pkg("ann-Lamp", "", nil, "1.2.0", "1.0.0")
	a.Versions[0].WebsiteURL, a.PackageURL = web, "https://thunderstore.io/c/hollow-knight-silksong/p/ann/Lamp/"
	m := testManager(t, GameSilksong, a)
	_ = m.cat.loadPackages([]*TSPackage{a}, time.Now())
	g := m.settings.GamePath
	for n, v := range map[string]string{"ann-Lamp": "1.0.0", "bob-Quiet": "3.0.0", "bob-Off": "1.0.0"} {
		rel := "BepInEx/plugins/" + n + "/" + n[4:] + ".dll"
		put(t, filepath.Join(g, filepath.FromSlash(rel)), fakeDLL("1.0.0", n[4:]))
		m.state.Mods[n] = &ModRecord{FullName: n, Name: n[4:], Version: v, Files: []string{rel}, Enabled: n != "bob-Off"}
	}
	put(t, filepath.Join(g, "BepInEx", "LogOutput.log"), "[Message:   BepInEx] BepInEx 5.4.23.4 - Game (1/2/2026)\n[Error  :      Lamp] IOException: C:\\Users\\Jane Doe\\x\nLamp.Main.Go () (at /home/jane/src/Lamp.cs:3)\n[Error  :     Quiet] nothing to do with it\n")
	return m
}

func TestAuthorReport(t *testing.T) {
	m := brokenGame(t, "https://github.com/ann/Lamp.git")
	r, err := m.AuthorReport("ann-Lamp", "Opening the map\n in the first town")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Lamp 1.0.0", "Opening the map", "IOException", "Lamp.Main.Go", "BepInEx: 5.4.23.4", "bob-Quiet 3.0.0"} {
		if !strings.Contains(r.Text, s) {
			t.Errorf("missing %q in\n%s", s, r.Text)
		}
	}
	for _, s := range []string{"jane", "nothing to do", "bob-Off"} {
		if strings.Contains(strings.ToLower(r.Text), strings.ToLower(s)) {
			t.Errorf("%q in\n%s", s, r.Text)
		}
	}
	if r.Latest != "1.2.0" || r.Where != "github" { // it may be mended already
		t.Errorf("%+v", r)
	}
	u, err := url.Parse(r.URL)
	if err != nil || u.Host != "github.com" || u.Path != "/ann/Lamp/issues/new" || !strings.Contains(u.Query().Get("title"), "IOException") || u.Query().Get("body") != r.Text {
		t.Error(r.URL)
	}
}

func TestAuthorReportLongOne(t *testing.T) {
	m := brokenGame(t, "https://github.com/ann/Lamp/tree/main/src")
	r, err := m.AuthorReport("ann-Lamp", strings.Repeat("ñandú ", 3000))
	if err != nil || len(r.URL) > maxIssueURL || !strings.HasPrefix(r.URL, "https://github.com/ann/Lamp/issues/new?") || !r.Paste {
		t.Error(len(r.URL), r.Paste, err)
	}
}

func TestAuthorReportWithoutARepository(t *testing.T) {
	for _, web := range []string{"", "https://discord.gg/x", "https://github.com/ann", "javascript:alert(1)"} {
		r, err := brokenGame(t, web).AuthorReport("ann-Lamp", "")
		if err != nil || r.URL != "https://thunderstore.io/c/hollow-knight-silksong/p/ann/Lamp/" || r.Where != "page" || !r.Paste {
			t.Errorf("%q: %+v %v", web, r.URL, err)
		}
		if strings.Contains(r.Text, "What I was doing") {
			t.Error("an empty part")
		}
	}
	m := brokenGame(t, "")
	if _, err := m.AuthorReport("no-One", ""); err == nil {
		t.Error("a mod that isn't there")
	}
}

func TestAuthorReportTitleSaysTheError(t *testing.T) {
	for line, want := range map[string]string{
		"[Error  :      Lamp] Cannot hook: failed to match IL instructions.": "Cannot hook: failed to match IL instructions. (1.0.0)",
		"[Error  :      Lamp] No file in C:\\Users\\Jane Doe\\lamps":         "",
		"[Error  :   BepInEx] Error loading [Lamp 1.0.0] : broken":           "Didn’t load (1.0.0)",
	} {
		m := brokenGame(t, "https://github.com/ann/Lamp")
		put(t, filepath.Join(m.settings.GamePath, "BepInEx", "LogOutput.log"), line+"\n")
		r, _ := m.AuthorReport("ann-Lamp", "")
		u, _ := url.Parse(r.URL)
		got := u.Query().Get("title")
		if want != "" && got != want || strings.Contains(got, "Jane") {
			t.Errorf("%q", got)
		}
	}
}
