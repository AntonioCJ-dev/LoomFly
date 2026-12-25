package main

import (
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// What changed in the catalog since the last visit: mods that weren't there and favourites with a new version.

const visitGap = 6 * time.Hour // opening Loomfly again sooner is the same visit

type visit struct {
	When time.Time         `json:"when"`
	Mods map[string]string `json:"mods"` // full name -> version
}

type visitLog struct {
	Before *visit `json:"before,omitempty"` // what the news are compared with
	Now    *visit `json:"now"`
}

type News struct {
	Since time.Time  `json:"since"`
	New   []string   `json:"new"`
	Favs  []NewsItem `json:"favs"`
}

type NewsItem struct {
	Name string `json:"name"`
	From string `json:"from"`
	To   string `json:"to"`
}

func (m *Manager) visitFile(game string) string {
	return filepath.Join(m.dataDir, "visit-"+game+".json")
}

func (m *Manager) catalogNow() *visit {
	v := &visit{When: time.Now(), Mods: map[string]string{}}
	for _, p := range m.cat.All() {
		if l := p.Latest(); l != nil && !p.IsDeprecated && !hiddenPackages[p.FullName] && !IsLoaderPackage(p.FullName) {
			v.Mods[p.FullName] = l.VersionNumber
		}
	}
	return v
}

// CatalogNews compares the catalog with the previous visit's. With seen it starts again from now.
func (m *Manager) CatalogNews(seen bool) News {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.visitMu.Lock()
	defer m.visitMu.Unlock()
	game := m.activeGameID()
	out := News{New: []string{}, Favs: []NewsItem{}}
	now := m.catalogNow()
	if len(now.Mods) == 0 {
		return out
	}
	var l visitLog
	readJSON(m.visitFile(game), &l)
	switch {
	case l.Now == nil || l.Now.Mods == nil:
		l = visitLog{Now: now}
	case seen:
		l = visitLog{Before: now, Now: now}
	case time.Since(l.Now.When) > visitGap:
		l = visitLog{Before: l.Now, Now: now}
	default: // the same visit goes on
		l.Now = now
	}
	_ = writeJSON(m.visitFile(game), l)
	if l.Before == nil || l.Before.Mods == nil {
		return out
	}
	out.Since = l.Before.When
	created := map[string]string{}
	for _, p := range m.cat.All() {
		created[p.FullName] = p.DateCreated
	}
	for k := range now.Mods {
		if _, ok := l.Before.Mods[k]; !ok {
			out.New = append(out.New, k)
		}
	}
	sort.Slice(out.New, func(i, j int) bool {
		a, b := out.New[i], out.New[j]
		if created[a] != created[b] {
			return created[a] > created[b]
		}
		return strings.ToLower(a) < strings.ToLower(b)
	})
	for _, f := range m.settings.Favorites[game] {
		for k, v := range now.Mods {
			if old := l.Before.Mods[k]; strings.EqualFold(k, f) && old != "" && CompareVersions(v, old) > 0 {
				out.Favs = append(out.Favs, NewsItem{k, old, v})
			}
		}
	}
	return out
}
