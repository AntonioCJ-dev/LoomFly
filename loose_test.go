package main

import (
	"path/filepath"
	"testing"
)

// A mod put there by hand stays when the profile changes, so what it needs has to stay too.
func TestProfilesKeepWhatModsByHandNeed(t *testing.T) {
	m := testManager(t, GameHollowKnight,
		pkg("dev-Skins", "Skins", []string{"dev-Library-1.0"}, "1.0.0.0"), pkg("dev-Library", "Library", nil, "1.0.0.0"),
		pkg("dev-Other", "Other", nil, "1.0.0.0"))
	m.running = func() bool { return false }
	mods := hkModsDir(m.settings.GamePath)
	put(t, filepath.Join(mods, "Skins", "Skins.dll"), fakeDLL("1.0.0.0"))
	for _, n := range []string{"Library", "Other"} {
		put(t, filepath.Join(mods, n, n+".dll"), fakeDLL("1.0.0.0"))
		m.state.Mods["dev-"+n] = &ModRecord{FullName: "dev-" + n, Name: n, Owner: "dev", Version: "1.0.0.0", Enabled: true, Dependency: true, Files: []string{"Mods/" + n + "/" + n + ".dll"}}
	}
	if o := m.Orphans(); len(o) != 1 || o[0] != "dev-Other" {
		t.Errorf("unused: %v", o)
	}
	if _, err := m.CreateProfile("Empty", true); err != nil {
		t.Fatal(err)
	}
	if err := m.ApplyProfile("Empty"); err != nil {
		t.Fatal(err)
	}
	if !m.state.Mods["dev-Library"].Enabled || !fileExists(filepath.Join(mods, "Library", "Library.dll")) {
		t.Error("the mod put by hand is left without what it needs")
	}
	if m.state.Mods["dev-Other"].Enabled {
		t.Error("the rest should be off")
	}
	// and if it was off, it comes back
	if err := m.SetEnabled("dev-Library", false, true); err != nil {
		t.Fatal(err)
	}
	if err := m.ApplyProfile("Empty"); err != nil || !m.state.Mods["dev-Library"].Enabled {
		t.Error("still off", err)
	}
}

// Installing something that was already there by hand takes it over: going back leaves it, and it isn't something
// to clean up.
func TestGoingBackLeavesWhatWasThereByHand(t *testing.T) {
	m := historyTest(t, GameHollowKnight, pkg("a-First", "First", nil, "1.0.0"), pkg("b-Library", "Library", nil, "2.0.0"),
		pkg("c-Main", "Main", []string{"b-Library-2.0.0"}, "1.0.0"))
	lib := filepath.Join(hkModsDir(m.settings.GamePath), "Library", "Library.dll")
	put(t, lib, fakeDLL("1.0.0.0"))
	must(t, m.Install("a-First", ""))
	must(t, m.Install("c-Main", ""))
	if o := m.Orphans(); len(o) != 0 {
		t.Errorf("to clean up: %v", o)
	}
	if err := m.UpdateAll(); err == nil && !m.state.Mods["b-Library"].ByHand {
		t.Error("forgotten")
	}
	h := m.History()
	first := h[len(h)-1].ID // from before anything of this
	if p := m.PlanBack(first); len(p.Changes) != 2 {
		t.Errorf("%+v", p)
	}
	must(t, m.GoBack(first))
	if got := modsNow(m); got != "b-Library 2.0.0" || !fileExists(lib) {
		t.Errorf("%q", got)
	}
	// what the user removes is removed
	must(t, m.Uninstall("b-Library", false))
	if got := modsNow(m); got != "" {
		t.Errorf("%q", got)
	}
}
