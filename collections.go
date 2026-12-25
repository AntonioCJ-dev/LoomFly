package main

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Collections: groups of mods to start from. The list is collections.json, in the repository: it can be put right
// without a new version of Loomfly. It only names mods of the catalog, and what comes with Loomfly is used until
// the current one has been read.

//go:embed collections.json
var ownCollections []byte

var collectionsURL = cmp.Or(os.Getenv("LOOMFLY_COLLECTIONS"), "https://raw.githubusercontent.com/AntonioCJ-dev/LoomFly/main/collections.json")

const collectionsLast = 12 * time.Hour

type texts map[string]string

func (t texts) in(lang string) string { return cmp.Or(t[lang], t["en"]) }

type collectionFile struct {
	Format      int              `json:"format"`
	Notes       map[string]texts `json:"notes"`
	Collections []struct {
		ID    string `json:"id"`
		Game  string `json:"game"`
		Name  texts  `json:"name"`
		Text  texts  `json:"text"`
		Saves bool   `json:"saves"` // better with saves of its own
		Mods  []struct {
			Name string `json:"name"`
			Note string `json:"note"`
			On   bool   `json:"on"`   // chosen to begin with
			Pick string `json:"pick"` // of those with the same word, only one
		} `json:"mods"`
	} `json:"collections"`
}

type savedCollections struct {
	Asked time.Time       `json:"asked"`
	File  json.RawMessage `json:"file"`
}

type Collection struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Text  string          `json:"text"`
	Saves bool            `json:"saves"`
	Mods  []CollectionMod `json:"mods"`
}

type CollectionMod struct {
	Name string `json:"name"`
	Note string `json:"note"`
	On   bool   `json:"on"`
	Pick string `json:"pick,omitempty"`
}

func readCollections(b []byte) (*collectionFile, error) {
	f := &collectionFile{}
	if err := json.Unmarshal(b, f); err != nil {
		return nil, err
	}
	if f.Format != 1 || len(f.Collections) == 0 {
		return nil, errors.New("collections: unknown format")
	}
	return f, nil
}

func (m *Manager) collectionsFile() string { return filepath.Join(m.dataDir, "collections.json") }

func (m *Manager) collectionList(ask bool) *collectionFile {
	m.colMu.Lock()
	defer m.colMu.Unlock()
	saved := savedCollections{}
	readJSON(m.collectionsFile(), &saved)
	if ask && time.Since(saved.Asked) > collectionsLast {
		c := *m.client
		c.Timeout = 12 * time.Second
		if resp, err := c.Get(collectionsURL); err == nil {
			b, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
			resp.Body.Close()
			if _, bad := readCollections(b); err == nil && bad == nil && resp.StatusCode == http.StatusOK {
				saved = savedCollections{Asked: time.Now(), File: b}
				_ = writeJSON(m.collectionsFile(), saved)
			}
		}
	}
	if f, err := readCollections(saved.File); err == nil {
		return f
	}
	f, _ := readCollections(ownCollections)
	return f
}

// Collections are those for the active game, with the mods that the catalog has.
func (m *Manager) Collections(ask bool) []Collection {
	f := m.collectionList(ask)
	m.mu.RLock()
	defer m.mu.RUnlock()
	out, lang := []Collection{}, m.settings.Language
	for _, c := range f.Collections {
		if c.Game != m.activeGameID() {
			continue
		}
		x := Collection{ID: c.ID, Name: c.Name.in(lang), Text: c.Text.in(lang), Saves: c.Saves}
		for _, md := range c.Mods {
			if p := m.cat.Find(md.Name); p != nil && p.Latest() != nil && !p.IsDeprecated {
				x.Mods = append(x.Mods, CollectionMod{Name: p.FullName, Note: cmp.Or(f.Notes[md.Note].in(lang), p.Latest().Description), On: md.On, Pick: md.Pick})
			}
		}
		if len(x.Mods) > 0 {
			out = append(out, x)
		}
	}
	return out
}

// UseCollection makes a profile with the chosen mods of a collection, and uses it. Without force it stops with a
// BrokenError if any of them was made for another version of the game.
func (m *Manager) UseCollection(id, name string, chosen []string, force bool) (string, error) {
	list := m.Collections(false)
	i := slices.IndexFunc(list, func(c Collection) bool { return c.ID == id })
	if i < 0 || len(chosen) == 0 {
		return "", m.Lerr(nil, "collectionGone")
	}
	picked := map[string]bool{}
	for _, n := range chosen {
		j := slices.IndexFunc(list[i].Mods, func(md CollectionMod) bool { return md.Name == n })
		if j < 0 {
			return "", m.Lerr(nil, "collectionGone")
		}
		if p := list[i].Mods[j].Pick; p != "" {
			if picked[p] {
				return "", m.Lerr(nil, "collectionGone")
			}
			picked[p] = true
		}
	}
	final := ""
	err := m.run(m.L("taskCollection", name), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		if err := m.installLoader(false); err != nil {
			return err
		}
		if !force {
			var plan []installStep
			seen := map[string]bool{}
			for _, n := range chosen {
				if m.findInstalled(n) == nil {
					if err := m.resolve(n, "", false, &plan, seen); err != nil {
						return err
					}
				}
			}
			m.dropWarnings() // they are given again when installing
			if err := m.lookBefore(plan); err != nil {
				return err
			}
		}
		_ = os.Remove(m.bisectFile(m.activeGameID()))
		if err := m.applyModSet(chosen, nil, nil); err != nil {
			return err // with no profile in use: none of them learns what was left halfway
		}
		final = m.uniqueProfileName(name)
		m.profiles = append(m.profiles, Profile{Name: final, Game: m.activeGameID(), Mods: m.enabledList(), Created: time.Now(), ID: newID()})
		m.setActiveProfileField(m.activeGameID(), final)
		m.saveSettings()
		m.saveProfiles()
		return nil
	})
	return final, err
}

func (m *Manager) dropWarnings() {
	m.taskMu.Lock()
	m.task.Warn = nil
	m.taskMu.Unlock()
}
