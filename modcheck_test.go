package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readFixture(t *testing.T, name string) *clr {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "modcheck", name))
	if err != nil {
		t.Fatal(err)
	}
	c, err := openCLR(b)
	if err != nil {
		t.Fatal(name, err)
	}
	return c
}

func TestModMadeForAnotherVersionOfTheGame(t *testing.T) {
	g := readGameTypes(filepath.Join("testdata", "modcheck", "Managed"), "")
	if got := strings.Join(g.missing(readFixture(t, "for-old-game.dll")), " "); got != "Candle Moth.Flutter Moth.Glide Moth.Hover Moth.Sleep Moth.lantern Moth.set_Dim" {
		t.Errorf("%q", got)
	}
	if got := g.missing(readFixture(t, "for-this-game.dll")); len(got) != 0 {
		t.Errorf("blamed for nothing: %v", got)
	}
}

func TestDamagedAssembliesAreNotRead(t *testing.T) {
	b, _ := os.ReadFile(filepath.Join("testdata", "modcheck", "for-old-game.dll"))
	g := readGameTypes(filepath.Join("testdata", "modcheck", "Managed"), "")
	for n := 0; n < len(b); n += 7 {
		cut := append([]byte{}, b[:n]...)
		_, _ = g.check([][]byte{cut})
		odd := append([]byte{}, b...)
		odd[n] ^= 0xff
		_, _ = g.check([][]byte{odd}) // it must come back, whatever it says
	}
	if got, _ := g.check([][]byte{[]byte("MZ"), nil, []byte(strings.Repeat("x", 500))}); len(got) != 0 {
		t.Error(got)
	}
}

// checkGame is a game made of the test assemblies, with a mod for the old version and one for this one.
func checkGame(t *testing.T, game string) *Manager {
	t.Helper()
	m := testManager(t, game)
	m.running = func() bool { return false }
	managed := managedDir(game, m.settings.GamePath)
	for _, f := range []string{"Assembly-CSharp.dll", "Engine.dll"} {
		b, _ := os.ReadFile(filepath.Join("testdata", "modcheck", "Managed", f))
		put(t, filepath.Join(managed, f), string(b))
	}
	for name, f := range map[string]string{"a-Old": "for-old-game.dll", "b-New": "for-this-game.dll"} {
		b, _ := os.ReadFile(filepath.Join("testdata", "modcheck", f))
		rel := "BepInEx/plugins/" + name + "/m.dll"
		if game == GameHollowKnight {
			rel = "Mods/" + name + "/m.dll"
		}
		r := &ModRecord{FullName: name, Name: name, Version: "1.0.0", Files: []string{rel}, Enabled: true}
		put(t, m.modFilePath(r, rel), string(b))
		m.state.Mods[name] = r
	}
	m.saveState()
	return m
}

func TestBrokenMods(t *testing.T) {
	for _, game := range []string{GameSilksong, GameHollowKnight} {
		t.Run(game, func(t *testing.T) {
			m := checkGame(t, game)
			got := m.BrokenMods()
			if len(got) != 1 || len(got["a-Old"]) != 7 {
				t.Fatalf("%v", got)
			}
			if p := m.Preflight(); len(p.Broken) != 1 || p.Broken[0].Name != "a-Old" || len(p.Broken[0].Missing) != 7 {
				t.Errorf("%+v", p.Broken)
			}
			m.IgnoreNeeds()
			if p := m.Preflight(); len(p.Broken) != 0 {
				t.Error("asked again after being told not to")
			}
			if !strings.Contains(m.Report(), "Moth.Flutter") {
				t.Error("not in the report")
			}
			must(t, m.SetEnabled("a-Old", false, false))
			if len(m.BrokenMods()) != 1 {
				t.Error("turned off, but still made for another version")
			}
			// the author updates it
			b, _ := os.ReadFile(filepath.Join("testdata", "modcheck", "for-this-game.dll"))
			r := m.state.Mods["a-Old"]
			put(t, m.modFilePath(r, r.Files[0]), string(b)+"\x00")
			if got := m.BrokenMods(); len(got) != 0 {
				t.Errorf("%v", got)
			}
		})
	}
}

func TestBrokenModsSaysNothingWithoutKnowingTheGame(t *testing.T) {
	m := checkGame(t, GameHollowKnight)
	managed := hkManagedDir(m.settings.GamePath)
	// in Vanilla the file in use isn't the one mods see
	must(t, os.Rename(filepath.Join(managed, "Assembly-CSharp.dll"), m.hkModdedBackupPath()))
	put(t, filepath.Join(managed, "Assembly-CSharp.dll"), "MZ vanilla")
	if got := m.BrokenMods(); len(got) != 1 {
		t.Errorf("%v", got)
	}
	must(t, os.Remove(m.hkModdedBackupPath()))
	if got := m.BrokenMods(); len(got) != 0 {
		t.Errorf("%v", got)
	}
}

func TestOnlyWhatWasReadCountsAsChecked(t *testing.T) {
	m := checkGame(t, GameSilksong)
	r := &ModRecord{FullName: "c-Odd", Name: "c-Odd", Version: "1", Files: []string{"BepInEx/plugins/c-Odd/m.dll"}, Enabled: true}
	put(t, m.modFilePath(r, r.Files[0]), "MZ something else")
	m.state.Mods["c-Odd"] = r
	m.state.Mods["d-Skin"] = &ModRecord{FullName: "d-Skin", Name: "d-Skin", Version: "1", Files: []string{"BepInEx/plugins/d/x.png"}, Enabled: true}
	for i := 0; i < 2; i++ { // read, and then remembered
		if got := strings.Join(m.CheckedMods(), " "); got != "b-New" {
			t.Errorf("%q", got)
		}
	}
	put(t, filepath.Join(managedDir(GameSilksong, m.settings.GamePath), "Assembly-CSharp.dll"), "MZ")
	if got := m.CheckedMods(); len(got) != 0 {
		t.Errorf("without the game's code: %v", got)
	}
}

// Some build tools leave behind the name of a type that nothing uses (Osmi for Hollow Knight, which many mods
// need, is like that): the game never looks for it.
func TestNamesThatNothingUsesDontCount(t *testing.T) {
	g := readGameTypes(filepath.Join("testdata", "modcheck", "Managed"), "")
	b, _ := os.ReadFile(filepath.Join("testdata", "modcheck", "for-this-game.dll"))
	c, err := openCLR(b)
	if err != nil {
		t.Fatal(err)
	}
	left, object, scope := 0, 0, 0
	for i := 1; i <= c.rows[tTypeRef]; i++ {
		switch a, n := c.typeRef(i); {
		case strings.HasSuffix(n, "RuntimeCompatibilityAttribute"):
			left = i
		case n == "System.Object":
			object = i
		case a == "Assembly-CSharp":
			scope = c.row(tTypeRef, i)[0]
		}
	}
	if left == 0 || object == 0 || scope == 0 {
		t.Fatal(left, object, scope)
	}
	put16 := func(table, row, v int) { // the first column
		at := c.at[table] + (row-1)*c.size[table]
		b[at], b[at+1] = byte(v), byte(v>>8)
	}
	put16(tTypeRef, left, scope) // now it says that it is in the game
	if m := g.missing(c); len(m) != 1 || !strings.HasSuffix(m[0], "RuntimeCompatibilityAttribute") {
		t.Fatalf("%v", m)
	}
	for i := 1; i <= c.rows[tMemberRef]; i++ {
		if k, x := coded("MRP", c.row(tMemberRef, i)[0]); k == tTypeRef && x == left {
			put16(tMemberRef, i, object<<3|1)
		}
	}
	if m := g.missing(c); len(m) != 0 {
		t.Errorf("%v", m)
	}
}
