package main

import "testing"

// On Windows, Steam's Stop button may end the helper before the usual saves are back, and Steam Cloud then takes
// the profile's for them. Until that can't happen, such a profile isn't played at all: never with other saves.
func TestOwnSavesPausedWhereSteamCanCutThemShort(t *testing.T) {
	old := ownPaused
	defer func() { ownPaused = old }()
	ownPaused = func(*Manager) bool { return true }
	m := testManager(t, GameSilksong)
	m.running = func() bool { return false }
	if m.ownSavesPossible() {
		t.Error("still offered")
	}
	err := m.PlayOwn(&Profile{Name: "x", ID: "p1", OwnSaves: true})
	if err == nil || err.Error() != m.L("ownPaused") {
		t.Error(err)
	}
}
