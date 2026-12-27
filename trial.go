package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Trying a mod as a user would have it: the zip that was made (publish.go) and what it says it needs, alone and
// with new settings, instead of the author's copy among everything else. Then all is put back as it was.

type trialState struct {
	ID      string   `json:"id"` // the linked mod
	Name    string   `json:"name"`
	Record  string   `json:"record"`
	Profile string   `json:"profile"`         // made for this, with its own settings
	Prev    string   `json:"prev"`            // the profile there was
	Was     []string `json:"was"`             // what was on
	Added   []string `json:"added,omitempty"` // what wasn't installed
	Loose   []string `json:"loose,omitempty"` // put by hand: they can't be turned off
	Zip     string   `json:"zip"`
}

func (m *Manager) trialFile() string {
	return filepath.Join(m.dataDir, "trial-"+m.activeGameID()+".json")
}

// Trial tells if one is under way in the active game.
func (m *Manager) Trial() *trialState {
	var t trialState
	if !readJSON(m.trialFile(), &t) || t.Record == "" {
		return nil
	}
	return &t
}

// TrialStart leaves only the mod's zip and deps (as in its manifest) in the game.
func (m *Manager) TrialStart(id string, deps []string) error {
	return m.run(m.L("trialStarting"), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		l, ok := m.devLink(id)
		if !ok || l.Zip == "" || !fileExists(l.Zip) {
			return m.Lerr(nil, "trialNoZip")
		}
		if m.Trial() != nil {
			return m.Lerr(nil, "trialAlready")
		}
		if m.isRunning() {
			return m.Lerr(nil, "closeGameFirst")
		}
		data, err := os.ReadFile(l.Zip)
		if err != nil {
			return m.Lerr(err, "trialNoZip")
		}
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return m.Lerr(err, "badZip")
		}
		name := l.ID
		if l.Pub != nil && l.Pub.Name != "" {
			name = l.Pub.Name
		}
		if err := m.settleSpaces(); err != nil { // the settings of now, in their place
			return err
		}
		t := trialState{ID: l.ID, Name: name, Record: "Trial-" + devClean.ReplaceAllString(name, "_"), Prev: m.settings.ActiveProfile, Zip: l.Zip, Loose: m.unmanaged()}
		had := map[string]bool{}
		for _, k := range sortedMods(m.state.Mods) {
			had[k] = true
			if m.state.Mods[k].Enabled {
				t.Was = append(t.Was, k)
			}
		}
		p := Profile{Name: m.uniqueProfileName(m.L("trialProfile", name)), Game: m.activeGameID(), Created: time.Now(), Mods: []string{}, ID: newID(), OwnConfig: true}
		if err := storeFiles("", nil, m.spaceStore(p.ID, spaceConfig)); err != nil {
			return m.Lerr(err, "spaceConfigFailed")
		}
		t.Profile = p.Name
		if err := writeJSON(m.trialFile(), t); err != nil { // from here on it can be undone, whatever happens
			return err
		}
		m.profiles = append(m.profiles, p)
		m.saveProfiles()
		if err := m.trialSet(&t, zr, deps, had); err != nil {
			if back := m.trialBack(&t); back != nil {
				m.taskLog("%v", back)
			}
			return err
		}
		return nil
	})
}

func (m *Manager) trialSet(t *trialState, zr *zip.Reader, deps []string, had map[string]bool) error {
	m.trying = true
	defer func() { m.trying = false }()
	m.setActiveProfileField(m.activeGameID(), "")
	for _, k := range t.Was {
		if err := m.flip(m.state.Mods[k], false); err != nil {
			return err
		}
	}
	full := []string{}
	for _, d := range deps {
		if m.isHK() {
			if k := m.pubKnown(pubInfo{Name: d}); k != nil {
				full = append(full, k.FullName)
			}
		} else if n, _ := ParseDep(d); !IsLoaderPackage(n) {
			full = append(full, n)
		}
	}
	defer func() { // also if it fails halfway
		for _, k := range sortedMods(m.state.Mods) {
			if !had[k] && k != t.Record && !slices.Contains(t.Added, k) {
				t.Added = append(t.Added, k)
			}
		}
		_ = writeJSON(m.trialFile(), t)
	}()
	for _, n := range full {
		if m.findInstalled(n) != nil {
			if err := m.setEnabled(n, true); err != nil {
				return err
			}
		} else if err := m.install(n, "", false); err != nil {
			return err
		}
	}
	r := &ModRecord{FullName: t.Record, Owner: "Trial", Name: t.Name, Version: "local", Description: "local:" + filepath.Base(t.Zip), Enabled: true, Local: true, InstalledAt: time.Now()}
	m.state.Mods[t.Record] = r
	if m.isHK() {
		for _, f := range zr.File {
			in := cleanZipPath(f.Name)
			if in == "" || f.FileInfo().IsDir() {
				continue
			}
			rel := path.Join("Mods", strings.ReplaceAll(t.Name, " ", "_"), in)
			if err := extractFile(f, m.modFilePath(r, rel)); err != nil {
				return m.Lerr(err, "writeFailed", rel)
			}
			r.Files = append(r.Files, rel)
		}
	} else {
		files, err := m.installLocalZip(zr, t.Record)
		r.Files = files
		if err != nil {
			return err
		}
	}
	m.setActiveProfileField(m.activeGameID(), t.Profile)
	m.saveSettings()
	return nil
}

// TrialEnd puts back what there was.
func (m *Manager) TrialEnd() error {
	return m.run(m.L("trialEnding"), func() error {
		t := m.Trial()
		if t == nil {
			return nil
		}
		if m.isRunning() {
			return m.Lerr(nil, "closeGameFirst")
		}
		return m.trialBack(t)
	})
}

// flip turns a mod on or off and nothing else: setEnabled also brings what it needs, even from the internet.
func (m *Manager) flip(r *ModRecord, on bool) error {
	if r == nil || r.Enabled == on {
		return nil
	}
	if err := m.moveFiles(r, on); err != nil {
		return err
	}
	r.Enabled = on
	return nil
}

func (m *Manager) trialBack(t *trialState) error {
	m.setActiveProfileField(m.activeGameID(), "") // nothing of this is written in a profile
	for _, k := range append([]string{t.Record}, t.Added...) {
		if r := m.state.Mods[k]; r != nil && r.ByHand {
			delete(m.state.Mods, k) // its files were there before
			continue
		}
		if err := m.uninstall(k, false); err != nil {
			return err
		}
	}
	for _, on := range []bool{false, true} { // first off: two copies of a mod may share a folder
		for _, k := range sortedMods(m.state.Mods) {
			if slices.Contains(t.Was, k) == on {
				if err := m.flip(m.state.Mods[k], on); err != nil {
					return err
				}
			}
		}
	}
	prev := t.Prev
	if m.profileIndex(prev) < 0 {
		prev = ""
	}
	m.setActiveProfileField(m.activeGameID(), prev)
	if err := m.settleSpaces(); err != nil {
		return err
	}
	if i := m.profileIndex(t.Profile); i >= 0 && t.Profile != "" {
		p := m.profiles[i]
		if err := m.dropSpace(&p, spaceConfig); err != nil {
			return err
		}
		m.renamePlaytime(m.activeGameID(), p.Name, "")
		m.profiles = slices.Delete(m.profiles, i, i+1)
		m.saveProfiles()
	}
	m.saveSettings()
	return os.Remove(m.trialFile())
}

// TrialNow is Trial for the page.
func (m *Manager) TrialNow() *trialState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.Trial()
}
