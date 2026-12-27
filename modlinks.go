package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// ModLinksXML matches hk-modding/modlinks ModLinks.xml.
type ModLinksXML struct {
	XMLName   xml.Name           `xml:"ModLinks"`
	Manifests []ModLinksManifest `xml:"Manifest"`
}

type ModLinksManifest struct {
	Name         string        `xml:"Name"`
	DisplayName  string        `xml:"DisplayName"`
	Description  string        `xml:"Description"`
	Version      string        `xml:"Version"`
	Link         *ModLinksLink `xml:"Link"`
	Links        *ModLinksOS   `xml:"Links"`
	Dependencies []string      `xml:"Dependencies>Dependency"`
	Repository   string        `xml:"Repository"`
	ReadMe       string        `xml:"ReadMe"`
	Issues       string        `xml:"Issues"`
	Integrations []string      `xml:"Integrations>Integration"`
	Tags         []string      `xml:"Tags>Tag"`
	Authors      []string      `xml:"Authors>Author"`
}

// hkExtra is what ModLinks says of a mod that is only needed to write its entry again (publish.go).
type hkExtra struct {
	DisplayName  string   `json:"display,omitempty"`
	ReadMe       string   `json:"readme,omitempty"`
	Issues       string   `json:"issues,omitempty"`
	Integrations []string `json:"integrations,omitempty"`
	Authors      []string `json:"authors,omitempty"`
}

type ModLinksLink struct {
	SHA256 string `xml:"SHA256,attr"`
	URL    string `xml:",chardata"`
}

type ModLinksOS struct {
	Linux   *ModLinksLink `xml:"Linux"`
	Mac     *ModLinksLink `xml:"Mac"`
	Windows *ModLinksLink `xml:"Windows"`
}

// ApiLinksXML matches hk-modding/modlinks ApiLinks.xml.
type ApiLinksXML struct {
	XMLName  xml.Name         `xml:"ApiLinks"`
	Manifest ApiLinksManifest `xml:"Manifest"`
}

type ApiLinksManifest struct {
	Version int         `xml:"Version"`
	Links   *ModLinksOS `xml:"Links"`
	Files   []string    `xml:"Files>File"`
}

// HKApiInfo holds the latest Hollow Knight Modding API download info.
type HKApiInfo struct {
	Version string            `json:"version"`
	URL     string            `json:"url"`
	SHA256  string            `json:"sha256"`
	OSLinks map[string]OSLink `json:"osLinks,omitempty"` // per game build: windows / mac / linux
}

// OSLink is a download for one build of the game. ModLinks lists Windows, Mac and Linux files for the
// API and some mods; Loomfly picks by the build that is installed (the Windows build under Proton).
type OSLink struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256,omitempty"`
}

func (osLinks *ModLinksOS) all() map[string]OSLink {
	if osLinks == nil {
		return nil
	}
	out := map[string]OSLink{}
	for k, l := range map[string]*ModLinksLink{BuildWindows: osLinks.Windows, BuildMac: osLinks.Mac, BuildLinux: osLinks.Linux} {
		if l != nil && strings.TrimSpace(l.URL) != "" {
			out[k] = OSLink{URL: strings.TrimSpace(l.URL), SHA256: strings.ToUpper(strings.TrimSpace(l.SHA256))}
		}
	}
	return out
}

// linkFor picks the download for a game build, falling back to the default link.
func linkFor(links map[string]OSLink, build, url, sha string) (string, string) {
	if l, ok := links[build]; ok && l.URL != "" {
		return l.URL, l.SHA256
	}
	return url, sha
}

func (osLinks *ModLinksOS) pick() *ModLinksLink {
	if osLinks == nil {
		return nil
	}
	switch runtime.GOOS {
	case "windows":
		if osLinks.Windows != nil {
			return osLinks.Windows
		}
	case "darwin":
		if osLinks.Mac != nil {
			return osLinks.Mac
		}
	default:
		if osLinks.Linux != nil {
			return osLinks.Linux
		}
	}
	if osLinks.Windows != nil {
		return osLinks.Windows
	}
	if osLinks.Linux != nil {
		return osLinks.Linux
	}
	return osLinks.Mac
}

func hkSafeFullName(name string) string {
	// Keep fullName compatible with Owner-Name format used across Loomfly.
	re := regexp.MustCompile(`[^A-Za-z0-9_.\-]+`)
	clean := strings.TrimSpace(re.ReplaceAllString(strings.ReplaceAll(name, " ", "_"), "_"))
	if clean == "" {
		clean = "Mod"
	}
	return "HK-" + clean
}

func githubAvatarURL(repoURL string) string {
	u, err := url.Parse(strings.TrimSpace(repoURL))
	if err != nil || !strings.EqualFold(u.Host, "github.com") {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 1 || parts[0] == "" {
		return ""
	}
	return fmt.Sprintf("https://github.com/%s.png?size=128", url.PathEscape(parts[0]))
}

func modLinksToPackages(raw []byte) ([]*TSPackage, error) {
	var doc ModLinksXML
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	// First pass: map internal mod names to their generated FullName so dependencies resolve cleanly.
	nameToFull := make(map[string]string, len(doc.Manifests))
	for _, mf := range doc.Manifests {
		name := strings.TrimSpace(mf.Name)
		if name == "" {
			continue
		}
		nameToFull[strings.ToLower(name)] = hkSafeFullName(name)
	}

	pkgs := make([]*TSPackage, 0, len(doc.Manifests))
	for _, mf := range doc.Manifests {
		name := strings.TrimSpace(mf.Name)
		if name == "" {
			continue
		}
		link := mf.Link
		if link == nil {
			link = mf.Links.pick()
		}
		if link == nil {
			continue
		}
		dlURL := strings.TrimSpace(link.URL)
		if dlURL == "" {
			continue
		}
		fullName := nameToFull[strings.ToLower(name)]
		disp := strings.TrimSpace(mf.DisplayName)
		if disp == "" {
			disp = name
		}
		owner := "HK Modding"
		if len(mf.Authors) > 0 && strings.TrimSpace(mf.Authors[0]) != "" {
			owner = strings.TrimSpace(mf.Authors[0])
		}
		ver := strings.TrimSpace(mf.Version)
		if ver == "" {
			ver = "0.0.0.0"
		}
		repo := strings.TrimSpace(mf.Repository)
		cats := make([]string, 0, len(mf.Tags))
		for _, tg := range mf.Tags {
			if t := strings.TrimSpace(tg); t != "" {
				cats = append(cats, t)
			}
		}
		if len(cats) == 0 {
			cats = []string{"Mods"}
		}
		deps := make([]string, 0, len(mf.Dependencies))
		for _, d := range mf.Dependencies {
			dn := strings.TrimSpace(d)
			if dn == "" {
				continue
			}
			if df, ok := nameToFull[strings.ToLower(dn)]; ok {
				deps = append(deps, df+"-")
			} else {
				deps = append(deps, hkSafeFullName(dn)+"-")
			}
		}
		tsv := TSVersion{
			Name:          disp,
			FullName:      fullName,
			Description:   strings.TrimSpace(mf.Description),
			Icon:          githubAvatarURL(repo),
			VersionNumber: ver,
			Dependencies:  deps,
			DownloadURL:   dlURL,
			SHA256:        strings.ToUpper(strings.TrimSpace(link.SHA256)),
			WebsiteURL:    repo,
			IsActive:      true,
			OSLinks:       mf.Links.all(),
		}
		pkg := &TSPackage{
			Name:       disp,
			FullName:   fullName,
			Owner:      owner,
			PackageURL: repo,
			Categories: cats,
			Versions:   []TSVersion{tsv},
			InternalID: name,
			HK:         &hkExtra{DisplayName: strings.TrimSpace(mf.DisplayName), ReadMe: strings.TrimSpace(mf.ReadMe), Issues: strings.TrimSpace(mf.Issues), Integrations: mf.Integrations, Authors: mf.Authors},
		}
		pkgs = append(pkgs, pkg)
	}
	return pkgs, nil
}

func parseApiLinks(raw []byte) (*HKApiInfo, error) {
	var doc ApiLinksXML
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	link := doc.Manifest.Links.pick()
	if link == nil || strings.TrimSpace(link.URL) == "" {
		return nil, fmt.Errorf("ApiLinks.xml has no download link for %s", runtime.GOOS)
	}
	return &HKApiInfo{
		Version: fmt.Sprintf("%d", doc.Manifest.Version),
		URL:     strings.TrimSpace(link.URL),
		SHA256:  strings.ToUpper(strings.TrimSpace(link.SHA256)),
		OSLinks: doc.Manifest.Links.all(),
	}, nil
}

func (c *Catalog) apiCacheFile() string {
	return filepath.Join(c.cacheDir, "hk-api.json")
}

func (c *Catalog) refreshModLinks() error {
	req, _ := http.NewRequest("GET", c.catalogURL, nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.client.Do(req)
	if err != nil {
		return c.tr(err, "tsUnreachable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return c.tr(nil, "tsStatus", resp.Status)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	pkgs, err := modLinksToPackages(raw)
	if err != nil {
		return c.tr(err, "tsInvalid")
	}
	if err := c.loadPackages(pkgs, time.Now()); err != nil {
		return c.tr(err, "tsInvalid")
	}
	_ = os.MkdirAll(c.cacheDir, 0o755)
	if data, err := marshalJSON(pkgs); err == nil {
		_ = os.WriteFile(c.cacheFile(), data, 0o644)
	}
	// Best-effort refresh of ApiLinks.xml
	if c.apiLinksURL != "" {
		_ = c.RefreshHKApi()
	}
	return nil
}

func (c *Catalog) RefreshHKApi() error {
	if c.apiLinksURL == "" {
		return nil
	}
	req, _ := http.NewRequest("GET", c.apiLinksURL, nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("ApiLinks HTTP %s", resp.Status)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	info, err := parseApiLinks(raw)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.hkApi = info
	c.mu.Unlock()
	_ = os.MkdirAll(c.cacheDir, 0o755)
	_ = writeJSON(c.apiCacheFile(), info)
	return nil
}

func (c *Catalog) HKApi() *HKApiInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.hkApi == nil {
		return nil
	}
	cp := *c.hkApi
	return &cp
}

type ghRepoResp struct {
	StargazersCount int    `json:"stargazers_count"`
	CreatedAt       string `json:"created_at"`
	PushedAt        string `json:"pushed_at"`
}

type ghReleaseResp struct {
	PublishedAt string `json:"published_at"`
	Body        string `json:"body"`
	Assets      []struct {
		DownloadCount int   `json:"download_count"`
		Size          int64 `json:"size"`
	} `json:"assets"`
}

func githubOwnerRepo(repoURL string) (string, string, bool) {
	u, err := url.Parse(strings.TrimSpace(repoURL))
	if err != nil || !strings.EqualFold(u.Host, "github.com") {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], strings.TrimSuffix(parts[1], ".git"), true
}

// enrichFromGitHub fetches real stars, downloads, size and dates on demand for a single ModLinks package.
// Results are cached in memory per package to respect GitHub's unauthenticated 60 req/hr rate limit.
func (c *Catalog) enrichFromGitHub(p *TSPackage) {
	if c.backend != BackendModLinks || p == nil || p.PackageURL == "" {
		return
	}
	c.mu.RLock()
	already := p.RatingScore > 0 || (len(p.Versions) > 0 && (p.Versions[0].Downloads > 0 || p.Versions[0].FileSize > 0))
	c.mu.RUnlock()
	if already {
		return
	}
	owner, repo, ok := githubOwnerRepo(p.PackageURL)
	if !ok {
		return
	}
	// Mark in-flight / checked using a lightweight map if present
	c.mu.Lock()
	if c.ghChecked == nil {
		c.ghChecked = map[string]bool{}
	}
	if c.ghChecked[p.FullName] {
		c.mu.Unlock()
		return
	}
	c.ghChecked[p.FullName] = true
	c.mu.Unlock()

	client := &http.Client{Timeout: 6 * time.Second}

	// 1. Repo metadata (stars, created/pushed)
	req1, _ := http.NewRequest("GET", fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo), nil)
	req1.Header.Set("User-Agent", userAgent)
	req1.Header.Set("Accept", "application/vnd.github+json")
	if resp, err := client.Do(req1); err == nil {
		if resp.StatusCode == 200 {
			var r ghRepoResp
			if json.NewDecoder(resp.Body).Decode(&r) == nil {
				c.mu.Lock()
				p.RatingScore = r.StargazersCount
				if r.CreatedAt != "" {
					p.DateCreated = r.CreatedAt
				}
				if r.PushedAt != "" {
					p.DateUpdated = r.PushedAt
				}
				c.mu.Unlock()
			}
		}
		resp.Body.Close()
	}

	// 2. Latest release (download count, size, published date)
	req2, _ := http.NewRequest("GET", fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", owner, repo), nil)
	req2.Header.Set("User-Agent", userAgent)
	req2.Header.Set("Accept", "application/vnd.github+json")
	if resp, err := client.Do(req2); err == nil {
		if resp.StatusCode == 200 {
			var rel ghReleaseResp
			if json.NewDecoder(resp.Body).Decode(&rel) == nil {
				dl := 0
				var sz int64
				for _, a := range rel.Assets {
					dl += a.DownloadCount
					if a.Size > sz {
						sz = a.Size
					}
				}
				c.mu.Lock()
				if len(p.Versions) > 0 {
					if dl > 0 {
						p.Versions[0].Downloads = dl
					}
					if sz > 0 {
						p.Versions[0].FileSize = sz
					}
					if rel.PublishedAt != "" {
						p.Versions[0].DateCreated = rel.PublishedAt
					}
				}
				c.mu.Unlock()
			}
		}
		resp.Body.Close()
	}
}

func (c *Catalog) fetchGitHubReadme(repoURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(repoURL))
	if err != nil || !strings.EqualFold(u.Host, "github.com") {
		return "", nil
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return "", nil
	}
	owner, repo := parts[0], strings.TrimSuffix(parts[1], ".git")
	for _, branch := range []string{"main", "master"} {
		for _, fname := range []string{"README.md", "readme.md", "Readme.md"} {
			rawURL := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", owner, repo, branch, fname)
			req, _ := http.NewRequest("GET", rawURL, nil)
			req.Header.Set("User-Agent", userAgent)
			resp, err := c.client.Do(req)
			if err != nil {
				return "", err
			}
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
			resp.Body.Close()
			if resp.StatusCode == 200 && len(body) > 0 {
				return string(body), nil
			}
		}
	}
	return "", nil
}

func verifyFileSHA256(path, expected string) bool {
	expected = strings.ToUpper(strings.TrimSpace(expected))
	if expected == "" {
		return true
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	got := strings.ToUpper(hex.EncodeToString(h.Sum(nil)))
	return got == expected
}
