package main

import (
	"archive/zip"
	"bytes"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// A shared profile carries the mods' settings and nothing else of the player's.
func TestSharedProfileKeepsPrivateFiles(t *testing.T) {
	names := func(b []byte) string {
		zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, f := range zr.File {
			out = append(out, f.Name)
		}
		sort.Strings(out)
		return strings.Join(out, " ")
	}
	m := testManager(t, GameHollowKnight)
	d := m.configDir()
	for _, f := range []string{"user1.dat", "user1.dat.bak1", "user1.modded.json", "Player.log", "ModLog.txt", "output.json", "SomeMod.GlobalSettings.json", "SomeMod.GlobalSettings.json.bak", "Unity/x.GlobalSettings.json", "ModdingApi.GlobalSettings.json"} {
		put(t, filepath.Join(d, f), "mine")
	}
	b, err := m.buildProfileZip("")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := names(b), "BepInEx/config/ModdingApi.GlobalSettings.json BepInEx/config/SomeMod.GlobalSettings.json export.r2x"; got != want {
		t.Errorf("Hollow Knight shares: %s", got)
	}
	s := testManager(t, GameSilksong)
	put(t, filepath.Join(s.configDir(), "a.b.cfg"), "x")
	put(t, filepath.Join(s.configDir(), "a.b.cfg.bak"), "x")
	if b, _ = s.buildProfileZip(""); names(b) != "BepInEx/config/a.b.cfg export.r2x" {
		t.Errorf("Silksong shares: %s", names(b))
	}
	for rel, ok := range map[string]bool{"user1.dat": false, "../x.GlobalSettings.json": false, "A.GlobalSettings.json": true} {
		if m.isModSettings(rel) != ok {
			t.Errorf("%s: %v", rel, !ok)
		}
	}
}
