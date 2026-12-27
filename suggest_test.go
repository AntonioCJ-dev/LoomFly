package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWhatHasChangedInTheGame(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "Assembly-CSharp.dll"), fixture(t, "changed/Assembly-CSharp.dll"))
	g := readGameTypes(dir, "")
	got := map[string]gameChange{}
	for _, c := range g.changes([]byte(fixture(t, "changed/Mod.dll"))) {
		k := c.Name
		if strings.HasSuffix(c.Was, "{ set; }") {
			k += "="
		}
		if _, twice := got[k]; twice {
			t.Error("twice:", k)
		}
		got[k] = c
	}
	for name, want := range map[string][2]string{ // kind, first of what there is now
		"Lamp.Light":   {changeShape, "void Light(int, bool)"},
		"Lamp.reach":   {changeShape, "Range reach"},
		"Lamp.oilLeft": {changeName, "float oilTimeLeft"},
		"Lamp.Flame":   {changeName, "int GetFlame(bool)"},
		"Lamp.Flame=":  {changeGone, ""},                 // what gives it doesn't set it
		"Lamp.wick":    {changeName, "string GetWick()"}, // what mods can use goes before what is private
		"Lamp.size":    {changeName, "int LampSize { get; }"},
		"Lamp.glow":    {changeShape, "private float glow"},
		"Lamp.Find":    {changeName, "static Lamp FindLamp(string)"},
		"Lamp.Awake2":  {changeGone, ""},
		"Lamp.Snuff":   {changeGone, ""}, // Polish isn't it
		"OldMoth":      {changeGone, ""}, // NewMoth might be, but half a name isn't enough to say so
	} {
		c, ok := got[name]
		if !ok || c.Kind != want[0] || want[1] != "" && (len(c.Now) == 0 || c.Now[0] != want[1]) || want[1] == "" && len(c.Now) > 0 {
			t.Errorf("%s: %+v, not %v", name, c, want)
		}
	}
	if _, bad := got["LampPost"]; bad {
		t.Error("it is still there")
	}
	if c := got["Lamp.Light"]; c.Was != "void Light(int)" {
		t.Error(c.Was)
	}
	if len(g.changes([]byte("MZ"))) != 0 {
		t.Error("not an assembly")
	}
}

func TestDevChanges(t *testing.T) {
	m, dir, dll, _ := devGame(t)
	managed := managedDir(GameSilksong, m.settings.GamePath)
	put(t, dll, fixture(t, "changed/Mod.dll"))
	must(t, m.DevLink(dir))
	if l, err := m.DevChanges("LanternTools"); err == nil {
		t.Error("nothing to compare with:", l)
	}
	put(t, filepath.Join(managed, "Assembly-CSharp.dll"), fixture(t, "changed/Assembly-CSharp.dll"))
	l, err := m.DevChanges("LanternTools")
	if err != nil || len(l) < 9 {
		t.Fatal(l, err)
	}
	if _, err := m.DevChanges("Another"); err == nil {
		t.Error("it isn't one of the linked ones")
	}
	put(t, dll, fixture(t, "dev/LanternTools.dll")) // the build of now, even if it hasn't been copied
	if l, err := m.DevChanges("LanternTools"); err != nil || l == nil || len(l) != 0 {
		t.Error(l, err)
	}
}

func TestWordsOfAName(t *testing.T) {
	for in, want := range map[string]string{"get_CurrentElement": "current element", "_sceneMapEndScale": "scene map end scale", "xLimit": "x limit", "HP": "hp", "OnTriggerEnter2D": "on trigger enter 2 d"} {
		if got := strings.Join(nameWords(in), " "); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}
