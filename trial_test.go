package main

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A mod of its author's, linked and published to a zip, next to another mod and one that is off.
func trialGame(t *testing.T, profile string) (m *Manager, zip string) {
	m, _ = pubGame(t)
	g := m.settings.GamePath
	put(t, filepath.Join(g, "BepInEx", "plugins", "o-Other", "Lib.dll"), strings.ReplaceAll(fixture(t, "dev/LanternTools.dll"), "org.example.lantern", "org.other.lib......"))
	put(t, filepath.Join(g, "BepInEx", "plugins", "x-Nice", "Nice.dll"), "nice")
	m.state.Mods["x-Nice"] = &ModRecord{FullName: "x-Nice", Name: "Nice", Owner: "x", Version: "1.0.0", Enabled: true, Files: []string{"BepInEx/plugins/x-Nice/Nice.dll"},
		Dependencies: []string{"x-Off-1.0.0", "x-Missing-1.0.0"}} // one is off and the other isn't there: it was so
	put(t, filepath.Join(m.disabledRoot(), "x-Off", "BepInEx", "plugins", "x-Off", "Off.dll"), "off")
	m.state.Mods["x-Off"] = &ModRecord{FullName: "x-Off", Name: "Off", Owner: "x", Version: "1.0.0", Files: []string{"BepInEx/plugins/x-Off/Off.dll"}}
	put(t, filepath.Join(g, "BepInEx", "config", "org.example.lantern.cfg"), "the author's")
	_ = m.cat.loadPackages(append(m.cat.All(), &TSPackage{FullName: "x-Missing", Owner: "x", Name: "Missing", Versions: []TSVersion{{VersionNumber: "1.0.0", DownloadURL: "http://127.0.0.1:1/no"}}}), time.Now())
	if profile != "" {
		if _, err := m.CreateProfile(profile, false); err != nil {
			t.Fatal(err)
		}
		m.setActiveProfileField(m.activeGameID(), profile)
	}
	d, _ := m.PubDraft("LanternTools", nil)
	p := d.Info
	p.Author, p.Version, p.Skip = "me", "1.5.0", []string{"org.other.lib"}
	r, err := m.PubZip("LanternTools", &p)
	if err != nil {
		t.Fatal(err)
	}
	return m, r.Path
}

func on(m *Manager) (out []string) {
	for _, k := range sortedMods(m.state.Mods) {
		if m.state.Mods[k].Enabled {
			out = append(out, k)
		}
	}
	return
}

func TestTrialIsLikeAUsersAndGoesBack(t *testing.T) {
	for _, profile := range []string{"", "Mine"} {
		m, _ := trialGame(t, profile)
		g := m.settings.GamePath
		before, profiles, all := on(m), len(m.profiles), sortedMods(m.state.Mods)
		saved := []string{}
		if i := m.profileIndex(profile); i >= 0 {
			saved = slices.Clone(m.profiles[i].Mods)
		}
		if err := m.TrialStart("LanternTools", []string{"o-Other-2.1.0"}); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(on(m), " "); got != "Trial-Lantern_Tools o-Other" {
			t.Errorf("on: %s", got)
		}
		if get(filepath.Join(g, "BepInEx", "plugins", "Trial-Lantern_Tools", "LanternTools.dll")) == "" || fileExists(filepath.Join(g, "BepInEx", "plugins", "Local-LanternTools", "LanternTools.dll")) {
			t.Error("the zip's copy, and only it")
		}
		if fileExists(filepath.Join(g, "BepInEx", "config", "org.example.lantern.cfg")) {
			t.Error("a new user has no settings yet")
		}
		if tr := m.Trial(); tr == nil || tr.Name != "Lantern_Tools" || tr.ID != "LanternTools" {
			t.Errorf("%+v", tr)
		}
		if err := m.TrialStart("LanternTools", nil); err == nil {
			t.Error("two at once")
		}
		// a new build during the trial doesn't get in
		dll := filepath.Join(m.devLinks()[GameSilksong][0].Path, "bin", "Debug", "netstandard2.1", "LanternTools.dll")
		put(t, dll, fixture(t, "dev/LanternTools.dll")+"new")
		_ = os.Chtimes(dll, time.Now().Add(time.Minute), time.Now().Add(time.Minute))
		m.devStep()
		m.devStep()
		if fileExists(filepath.Join(g, "BepInEx", "plugins", "Local-LanternTools", "LanternTools.dll")) {
			t.Error("the author's copy is on")
		}
		if err := m.TrialEnd(); err != nil {
			t.Fatal(err)
		}
		if got := on(m); !slices.Equal(got, before) || m.Trial() != nil || len(m.profiles) != profiles || m.settings.ActiveProfile != profile {
			t.Errorf("%v, not %v; %d profiles, %q", got, before, len(m.profiles), m.settings.ActiveProfile)
		}
		if now := sortedMods(m.state.Mods); !slices.Equal(now, all) {
			t.Errorf("installed: %v, not %v", now, all)
		}
		if i := m.profileIndex(profile); i >= 0 && !slices.Equal(m.profiles[i].Mods, saved) {
			t.Error("the profile has changed", m.profiles[i].Mods)
		}
		if get(filepath.Join(g, "BepInEx", "config", "org.example.lantern.cfg")) != "the author's" || dirExists(filepath.Join(g, "BepInEx", "plugins", "Trial-Lantern_Tools")) || get(filepath.Join(g, "BepInEx", "plugins", "x-Nice", "Nice.dll")) != "nice" {
			t.Error("something isn't as it was")
		}
	}
}

func TestTrialNeedsTheGameClosed(t *testing.T) {
	m, _ := trialGame(t, "")
	open := true
	m.running = func() bool { return open }
	if m.TrialStart("LanternTools", nil) == nil || m.Trial() != nil {
		t.Error("started with the game open")
	}
	open = false
	if err := m.TrialStart("LanternTools", nil); err != nil {
		t.Fatal(err)
	}
	open = true
	if m.TrialEnd() == nil || m.Trial() == nil {
		t.Error("ended with the game open")
	}
}

func TestTrialThatFailsGoesBack(t *testing.T) {
	m, zip := trialGame(t, "Mine")
	before := on(m)
	put(t, zip, "broken")
	if err := m.TrialStart("LanternTools", nil); err == nil {
		t.Error("a broken zip")
	}
	if !slices.Equal(on(m), before) || m.Trial() != nil || m.settings.ActiveProfile != "Mine" || len(m.profiles) != 1 {
		t.Error(on(m), m.settings.ActiveProfile, len(m.profiles))
	}
}

func TestTrialHollowKnight(t *testing.T) {
	m := testManager(t, GameHollowKnight)
	m.settings.DevTools = true
	m.running = func() bool { return false }
	dir := t.TempDir()
	put(t, filepath.Join(dir, "MothKnight.csproj"), "<Project><PropertyGroup><Description>x</Description><RepositoryUrl>https://github.com/a/b</RepositoryUrl></PropertyGroup></Project>")
	put(t, filepath.Join(dir, "bin", "Release", "MothKnight.dll"), fixture(t, "dev/MothKnight.dll"))
	if err := m.DevLink(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := m.PubZip("MothKnight", nil); err != nil {
		t.Fatal(err)
	}
	if err := m.TrialStart("MothKnight", nil); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(on(m), " "); got != "Trial-MothKnight" {
		t.Error(got)
	}
	p := filepath.Join(hkModsDir(m.settings.GamePath), "MothKnight", "MothKnight.dll")
	if !fileExists(p) {
		t.Error("not where the installers put it")
	}
	if err := m.TrialEnd(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(on(m), " "); got != "Local-MothKnight" || !fileExists(p) {
		t.Error(got)
	}
}

// What was put there by hand isn't the trial's: it is neither written over nor taken away.
func TestTrialLeavesWhatIsByHand(t *testing.T) {
	m, _ := trialGame(t, "Mine")
	zips := map[string][]byte{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(zips[r.URL.Path]) }))
	defer srv.Close()
	mk := func(name, version, needs string) *TSPackage {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		f, _ := z.Create("plugins/" + name + ".dll")
		_, _ = f.Write([]byte("from the net"))
		_ = z.Close()
		zips["/"+name] = b.Bytes()
		v := TSVersion{VersionNumber: version, DownloadURL: srv.URL + "/" + name}
		if needs != "" {
			v.Dependencies = strings.Split(needs, " ")
		}
		return &TSPackage{FullName: "x-" + name, Owner: "x", Name: name, Versions: []TSVersion{v}}
	}
	_ = m.cat.loadPackages(append(m.cat.All(), mk("Hand", "2.0.0", ""), mk("Far", "1.0.0", "x-Hand-2.0.0 x-Off-9.0.0"), mk("Off", "9.0.0", "")), time.Now())
	hand := filepath.Join(m.settings.GamePath, "BepInEx", "plugins", "x-Hand")
	off := filepath.Join(m.disabledRoot(), "x-Off", "BepInEx", "plugins", "x-Off", "Off.dll")
	put(t, filepath.Join(hand, "Hand.dll"), "mine")
	put(t, filepath.Join(hand, "manifest.json"), `{"name":"Hand","version_number":"1.0.0","author":"x"}`)
	for _, deps := range [][]string{{"x-Hand-2.0.0"}, {"x-Far-1.0.0"}} {
		if err := m.TrialStart("LanternTools", deps); err != nil {
			t.Fatal(err)
		}
		if get(filepath.Join(hand, "Hand.dll")) != "mine" {
			t.Error("written over during the trial", deps)
		}
		must(t, m.TrialEnd())
		if get(filepath.Join(hand, "Hand.dll")) != "mine" || m.state.Mods["x-Hand"] != nil || m.state.Mods["x-Far"] != nil {
			t.Error("not as it was", deps, sortedMods(m.state.Mods))
		}
		if get(off) != "off" || m.state.Mods["x-Off"].Enabled || m.state.Mods["x-Off"].Version != "1.0.0" {
			t.Error("the trial has updated what there was")
		}
	}
	// one that had already taken it: it is forgotten, not deleted
	must(t, m.TrialStart("LanternTools", nil))
	tr := m.Trial()
	tr.Added = []string{"x-Hand"}
	must(t, writeJSON(m.trialFile(), tr))
	m.state.Mods["x-Hand"] = &ModRecord{FullName: "x-Hand", Name: "Hand", Owner: "x", Version: "2.0.0", Enabled: true, ByHand: true, Files: []string{"BepInEx/plugins/x-Hand/Hand.dll"}}
	must(t, m.TrialEnd())
	if get(filepath.Join(hand, "Hand.dll")) != "mine" || m.state.Mods["x-Hand"] != nil {
		t.Error("deleted")
	}
}
