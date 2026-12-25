package main

import "testing"

// The active profile must survive a restart and never leak from one game into the other.
func TestActiveProfilePerGame(t *testing.T) {
	d := t.TempDir()
	writeJSON(d+"/settings.json", map[string]any{"activeGame": GameSilksong, "activeProfile": "Story", "activeProfiles": map[string]string{GameSilksong: "Story", GameHollowKnight: "Rando"}})
	writeJSON(d+"/profiles.json", []Profile{{Name: "Story"}, {Name: "Boss rush"}, {Name: "Rando", Game: GameHollowKnight}})
	m := NewManager(d)
	if err := m.ApplyProfile("Boss rush"); err != nil {
		t.Fatal(err)
	}
	check := func(m *Manager, game, want string) {
		t.Helper()
		if got := m.activeProfileFor(game); got != want {
			t.Errorf("%s: active profile %q, want %q", game, got, want)
		}
	}
	check(m, GameSilksong, "Boss rush")
	m = NewManager(d)
	check(m, GameSilksong, "Boss rush")
	check(m, GameHollowKnight, "Rando")
	if err := m.RenameProfile("Boss rush", "Bosses"); err != nil {
		t.Fatal(err)
	}
	check(NewManager(d), GameSilksong, "Bosses")
	if err := m.DeleteProfile("Bosses"); err != nil {
		t.Fatal(err)
	}
	check(NewManager(d), GameSilksong, "")
	check(NewManager(d), GameHollowKnight, "Rando")
}
