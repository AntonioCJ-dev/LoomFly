package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Loomfly itself: is there a newer release on GitHub? It only tells the user;
// installing it (selfupdate.go) needs a press of a button.

const (
	releasesAPI  = "https://api.github.com/repos/AntonioCJ-dev/LoomFly/releases/latest"
	releasesPage = "https://github.com/AntonioCJ-dev/LoomFly/releases/latest"
	releaseEvery = 6 * time.Hour
)

type AppRelease struct {
	Version   string    `json:"version"`
	URL       string    `json:"url"`
	Notes     string    `json:"notes"`
	Published time.Time `json:"published"`
	Available bool      `json:"available"`
	// CanInstall: Loomfly can replace itself here; otherwise the release page is opened.
	CanInstall bool `json:"canInstall"`
	assets     map[string]string
}

type appUpdater struct {
	mu   sync.Mutex
	at   time.Time
	last AppRelease
}

// AppUpdate returns the latest release, asking GitHub at most every few hours unless force is set.
func (m *Manager) AppUpdate(force bool) (AppRelease, error) {
	u := &m.appUpd
	u.mu.Lock()
	defer u.mu.Unlock()
	if !force && !u.at.IsZero() && time.Since(u.at) < releaseEvery {
		return u.last, nil
	}
	api := releasesAPI
	if v := os.Getenv("LOOMFLY_RELEASES"); v != "" {
		api = v
	}
	req, err := http.NewRequest("GET", api, nil)
	if err != nil {
		return u.last, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := (&http.Client{Transport: m.client.Transport, Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return u.last, m.Lerr(err, "updateCheckFailed")
	}
	defer resp.Body.Close()
	var doc struct {
		Tag        string    `json:"tag_name"`
		URL        string    `json:"html_url"`
		Body       string    `json:"body"`
		Published  time.Time `json:"published_at"`
		Draft      bool      `json:"draft"`
		Prerelease bool      `json:"prerelease"`
		Assets     []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if resp.StatusCode != 200 {
		return u.last, m.Lerr(nil, "updateCheckFailed")
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return u.last, m.Lerr(err, "updateCheckFailed")
	}
	r := AppRelease{Version: strings.TrimPrefix(doc.Tag, "v"), URL: doc.URL, Notes: doc.Body, Published: doc.Published}
	if !strings.HasPrefix(r.URL, "https://github.com/") {
		r.URL = releasesPage
	}
	r.Available = !doc.Draft && !doc.Prerelease && isRelease(appVersion) && isRelease(r.Version) && CompareVersions(r.Version, appVersion) > 0
	r.assets = map[string]string{}
	for _, a := range doc.Assets {
		r.assets[a.Name] = a.URL
	}
	r.CanInstall = r.Available && m.canInstallUpdate(r.assets)
	u.last, u.at = r, time.Now()
	return r, nil
}

// isRelease is false for development builds ("dev"), which never announce updates.
func isRelease(v string) bool { return v != "" && v[0] >= '0' && v[0] <= '9' }
