package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHKExistingFolder(t *testing.T) {
	g := t.TempDir()
	m := &Manager{}
	m.settings.GamePath = g
	dir := hkModsDir(g)
	for _, d := range []string{"Arcade Knight", "SFCore", "Disabled"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	m.state.Mods = map[string]*ModRecord{}
	for want, exp := range map[string]string{"ArcadeKnight": "Arcade Knight", "SFCore": "SFCore", "Satchel": "Satchel"} {
		if got := m.hkExistingFolder(want); got != exp {
			t.Errorf("%s: got %q, want %q", want, got, exp)
		}
	}
	// a folder that already belongs to an installed mod is never taken over
	m.state.Mods["x-Arcade"] = &ModRecord{Files: []string{"Mods/Arcade Knight/a.dll"}}
	if got := m.hkExistingFolder("ArcadeKnight"); got != "ArcadeKnight" {
		t.Errorf("took over a managed folder: %q", got)
	}
}
