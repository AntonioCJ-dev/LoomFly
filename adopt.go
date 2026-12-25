package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
)

// Adopting: mods that are already in the game folder, put there by hand or by another manager, become
// managed by Loomfly without touching a single file.

type Adoptable struct {
	Entry    string `json:"entry"`    // folder or file inside the mods folder
	FullName string `json:"fullName"` // package it was recognised as, or "" (kept as a local mod)
	Name     string `json:"name"`
	Owner    string `json:"owner"`
	Icon     string `json:"icon"`
	Version  string `json:"version"` // "" when it couldn't be read
	Latest   string `json:"latest"`
	Enabled  bool   `json:"enabled"`
}

// plainName compares names regardless of case, spaces and punctuation ("Arcade Knight" = "ArcadeKnight").
func plainName(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func (m *Manager) Adoptables() []Adoptable {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.adoptables()
}

func (m *Manager) adoptables() []Adoptable {
	out := []Adoptable{}
	if m.settings.GamePath == "" {
		return out
	}
	byPlain := map[string][]*TSPackage{}
	for _, p := range m.cat.All() {
		if hiddenPackages[p.FullName] || IsLoaderPackage(p.FullName) {
			continue
		}
		seen := map[string]bool{}
		for _, n := range []string{p.Name, p.InternalID, p.FullName} {
			if k := plainName(n); k != "" && !seen[k] {
				seen[k] = true
				byPlain[k] = append(byPlain[k], p)
			}
		}
	}
	add := func(entry string, enabled bool) {
		root := m.entryPath(entry, enabled)
		if !hasDLL(root) {
			return // loose text files, empty folders, asset packs of other mods…
		}
		a := Adoptable{Entry: entry, Name: strings.TrimSuffix(entry, filepath.Ext(entry)), Enabled: enabled}
		if dirExists(root) {
			a.Name = entry
		}
		names := []string{a.Name}
		if mf := readManifestFile(filepath.Join(root, "manifest.json")); mf != nil {
			a.Version = mf.VersionNumber
			names = append(names, mf.Name)
		}
		var pkg *TSPackage
		if p := m.cat.Find(entry); p != nil {
			pkg = p
		}
		for _, n := range names {
			// only when a single package has that name: guessing between two would update the wrong mod
			if c := byPlain[plainName(n)]; pkg == nil && len(c) == 1 {
				pkg = c[0]
			}
		}
		if pkg != nil && m.findInstalled(pkg.FullName) != nil {
			pkg = nil // already managed: this is a second copy
		}
		if a.Version == "" {
			a.Version = dllVersion(root, a.Name)
		}
		if pkg != nil {
			a.FullName, a.Name, a.Owner = pkg.FullName, pkg.Name, pkg.Owner
			if l := pkg.Latest(); l != nil {
				a.Icon, a.Latest = l.Icon, l.VersionNumber
			}
		}
		out = append(out, a)
	}
	for _, e := range m.unmanaged() {
		add(e, true)
	}
	if m.isHK() { // Scarab and others park disabled mods in Mods/Disabled
		known := map[string]bool{}
		for _, r := range m.state.Mods {
			for _, f := range r.Files {
				if parts := strings.Split(f, "/"); len(parts) >= 2 {
					known[strings.ToLower(parts[1])] = true
				}
			}
		}
		entries, _ := os.ReadDir(hkDisabledDir(m.settings.GamePath))
		for _, e := range entries {
			if !known[strings.ToLower(e.Name())] {
				add(e.Name(), false)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func (m *Manager) entryPath(entry string, enabled bool) string {
	if m.isHK() {
		if !enabled {
			return filepath.Join(hkDisabledDir(m.settings.GamePath), entry)
		}
		return filepath.Join(hkModsDir(m.settings.GamePath), entry)
	}
	return filepath.Join(m.settings.GamePath, "BepInEx", "plugins", entry)
}

// Adopt records the chosen entries (all of them if none is given) as installed mods.
func (m *Manager) Adopt(entries []string) (int, error) {
	n := 0
	err := m.run(m.L("taskAdopt"), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		want := map[string]bool{}
		for _, e := range entries {
			want[e] = true
		}
		list := m.adoptables()
		for i, a := range list {
			if len(want) > 0 && !want[a.Entry] {
				continue
			}
			m.taskStep(displayPretty(a.Name), float64(i+1)/float64(len(list)))
			files := m.entryFiles(a.Entry, a.Enabled)
			if len(files) == 0 {
				continue
			}
			rec := &ModRecord{Name: a.Name, Owner: a.Owner, FullName: a.FullName, Version: a.Version, Icon: a.Icon,
				Files: files, Enabled: a.Enabled, InstalledAt: time.Now()}
			if p := m.cat.Get(a.FullName); a.FullName != "" && p != nil && m.state.Mods[a.FullName] == nil {
				if v := p.Version(a.Version); v != nil {
					rec.Description, rec.Dependencies = v.Description, v.Dependencies
				} else if v := p.Latest(); v != nil {
					rec.Description, rec.Dependencies = v.Description, v.Dependencies
				}
				if rec.Version == "" {
					rec.Version = "0" // unknown: the current release is offered as an update
				}
			} else {
				rec.Local, rec.Owner, rec.Icon = true, "Local", ""
				rec.Description = "local:" + a.Entry
				if rec.Version == "" {
					rec.Version = "local"
				}
				rec.FullName = "Local-" + regexp.MustCompile(`[^A-Za-z0-9_.]+`).ReplaceAllString(a.Name, "_")
				for base, k := rec.FullName, 2; m.state.Mods[rec.FullName] != nil; k++ {
					rec.FullName = base + "_" + string(rune('0'+k%10))
				}
			}
			m.state.Mods[rec.FullName] = rec
			n++
		}
		// libraries that others need are dependencies, not something the user chose
		if n == 0 {
			return m.Lerr(nil, "adoptNothing")
		}
		m.taskLog("%s", m.L("adoptedLog", n))
		return nil
	})
	return n, err
}

func displayPretty(s string) string { return strings.ReplaceAll(s, "_", " ") }

// entryFiles lists an entry's files the way mod records keep them.
func (m *Manager) entryFiles(entry string, enabled bool) []string {
	var out []string
	walk := func(root, prefix string) {
		if fileExists(root) {
			out = append(out, prefix)
			return
		}
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				rel, _ := filepath.Rel(root, p)
				out = append(out, prefix+"/"+filepath.ToSlash(rel))
			}
			return nil
		})
	}
	if m.isHK() {
		walk(m.entryPath(entry, enabled), "Mods/"+entry)
		return out
	}
	for _, d := range []string{"plugins", "patchers", "monomod"} { // r2modman splits a package between these
		if d == "plugins" || dirExists(filepath.Join(m.settings.GamePath, "BepInEx", d, entry)) {
			walk(filepath.Join(m.settings.GamePath, "BepInEx", d, entry), "BepInEx/"+d+"/"+entry)
		}
	}
	return out
}

func hasDLL(root string) bool {
	if fileExists(root) {
		return strings.EqualFold(filepath.Ext(root), ".dll")
	}
	return len(dllsIn(root)) > 0
}

func dllsIn(root string) []string {
	var out []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && strings.EqualFold(filepath.Ext(p), ".dll") {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func readManifestFile(p string) *zipManifest {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var mf zipManifest
	if json.Unmarshal(bytes.TrimPrefix(b, []byte("\ufeff")), &mf) != nil || mf.Name == "" {
		return nil
	}
	return &mf
}

var versionRe = regexp.MustCompile(`^\d+(\.\d+){1,3}`)

// dllVersion reads the version from a mod's own DLL (the one named like the mod, or the only one).
func dllVersion(root, name string) string {
	files := []string{root}
	if !fileExists(root) {
		files = dllsIn(root)
	}
	pick := ""
	for _, f := range files {
		if plainName(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))) == plainName(name) {
			pick = f
		}
	}
	if pick == "" && len(files) == 1 {
		pick = files[0]
	}
	if pick == "" {
		return ""
	}
	b, err := os.ReadFile(pick)
	if err != nil {
		return ""
	}
	return versionInfo(b)
}

// versionInfo finds the file version in a DLL's VERSIONINFO resource, where strings are UTF-16.
func versionInfo(b []byte) string {
	for _, key := range []string{"Assembly Version", "FileVersion", "ProductVersion"} {
		var k []byte
		for _, u := range utf16.Encode([]rune(key)) {
			k = append(k, byte(u), byte(u>>8))
		}
		k = append(k, 0, 0)
		i := bytes.LastIndex(b, k)
		if i < 0 {
			continue
		}
		var s []uint16
		for j := i + len(k); j+1 < len(b) && len(s) < 40; j += 2 {
			u := uint16(b[j]) | uint16(b[j+1])<<8
			if u == 0 {
				if len(s) > 0 {
					break
				}
				continue // padding before the value
			}
			s = append(s, u)
		}
		v := versionRe.FindString(string(utf16.Decode(s)))
		if v != "" && strings.Trim(v, "0.") != "" && v != "1.0.0.0" { // the compiler's defaults say nothing
			return v
		}
	}
	return ""
}

// entryName is the mods-folder entry a recorded file belongs to.
func entryName(rel string) string {
	parts := strings.Split(path.Clean(rel), "/")
	switch {
	case len(parts) >= 2 && strings.EqualFold(parts[0], "Mods"):
		return parts[1]
	case len(parts) >= 3 && strings.EqualFold(parts[0], "BepInEx"):
		return parts[2]
	}
	return ""
}
