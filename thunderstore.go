package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	community      = "hollow-knight-silksong"
	catalogURL     = "https://thunderstore.io/c/" + community + "/api/v1/package/"
	loaderFullName = "silksong_modding-BepInExPack_Silksong"
)

var userAgent = "Loomfly/" + appVersion + " (Silksong mod manager)"

// Packages that are not mods (other managers) and are hidden from the catalog.
var hiddenPackages = map[string]bool{
	"ebkr-r2modman":                         true,
	"Kesomannen-GaleModManager":             true,
	"Thunderstore-Thunderstore_Mod_Manager": true,
}

type TSVersion struct {
	Name          string   `json:"name"`
	FullName      string   `json:"full_name"`
	Description   string   `json:"description"`
	Icon          string   `json:"icon"`
	VersionNumber string   `json:"version_number"`
	Dependencies  []string `json:"dependencies"`
	DownloadURL   string   `json:"download_url"`
	SHA256        string   `json:"sha256,omitempty"`
	Downloads     int      `json:"downloads"`
	DateCreated   string   `json:"date_created"`
	WebsiteURL    string   `json:"website_url"`
	IsActive      bool     `json:"is_active"`
	FileSize      int64    `json:"file_size"`
	// ModLinks only: downloads per game build (see OSLink)
	OSLinks map[string]OSLink `json:"os_links,omitempty"`
}

type TSPackage struct {
	Name           string      `json:"name"`
	FullName       string      `json:"full_name"`
	Owner          string      `json:"owner"`
	PackageURL     string      `json:"package_url"`
	DonationLink   string      `json:"donation_link"`
	DateCreated    string      `json:"date_created"`
	DateUpdated    string      `json:"date_updated"`
	RatingScore    int         `json:"rating_score"`
	IsPinned       bool        `json:"is_pinned"`
	IsDeprecated   bool        `json:"is_deprecated"`
	HasNSFWContent bool        `json:"has_nsfw_content"`
	Categories     []string    `json:"categories"`
	Versions       []TSVersion `json:"versions"`
	InternalID     string      `json:"internal_id,omitempty"`
	HK             *hkExtra    `json:"hk,omitempty"`
}

func (p *TSPackage) Latest() *TSVersion {
	if len(p.Versions) == 0 {
		return nil
	}
	return &p.Versions[0]
}

func (p *TSPackage) Version(v string) *TSVersion {
	for i := range p.Versions {
		if p.Versions[i].VersionNumber == v {
			return &p.Versions[i]
		}
	}
	return nil
}

func (p *TSPackage) TotalDownloads() int {
	n := 0
	for _, v := range p.Versions {
		n += v.Downloads
	}
	return n
}

// Catalog is an in-memory copy of a game's package list, cached on disk.
type Catalog struct {
	mu          sync.RWMutex
	gameID      string
	backend     string
	catalogURL  string
	apiLinksURL string
	hkApi       *HKApiInfo
	ghChecked   map[string]bool
	packages    []*TSPackage
	byName      map[string]*TSPackage
	fetched     time.Time
	cacheDir    string
	client      *http.Client
	tr          func(cause error, key string, args ...any) error
}

func marshalJSON(v any) ([]byte, error) { return json.Marshal(v) }

func NewCatalog(cacheDir string) *Catalog {
	return NewCatalogForGame(cacheDir, GameSilksong, BackendBepInEx, catalogURL, "")
}

func NewCatalogForGame(cacheDir, gameID, backend, url, apiURL string) *Catalog {
	return &Catalog{
		gameID:      gameID,
		backend:     backend,
		catalogURL:  url,
		apiLinksURL: apiURL,
		cacheDir:    cacheDir,
		byName:      map[string]*TSPackage{},
		client:      &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: 60 * time.Second, IdleConnTimeout: 90 * time.Second}},
	}
}

func (c *Catalog) SetURLs(catURL, apiURL string) {
	c.mu.Lock()
	if catURL != "" {
		c.catalogURL = catURL
	}
	if apiURL != "" {
		c.apiLinksURL = apiURL
	}
	c.mu.Unlock()
}

func (c *Catalog) cacheFile() string {
	if c.gameID == "" || c.gameID == GameSilksong {
		return filepath.Join(c.cacheDir, "catalog.json")
	}
	return filepath.Join(c.cacheDir, "catalog-"+c.gameID+".json")
}

func (c *Catalog) loadPackages(pkgs []*TSPackage, when time.Time) error {
	by := make(map[string]*TSPackage, len(pkgs))
	for _, p := range pkgs {
		by[p.FullName] = p
	}
	c.mu.Lock()
	c.packages, c.byName, c.fetched = pkgs, by, when
	c.mu.Unlock()
	return nil
}

func (c *Catalog) load(data []byte, when time.Time) error {
	var pkgs []*TSPackage
	if err := json.Unmarshal(data, &pkgs); err != nil {
		return err
	}
	return c.loadPackages(pkgs, when)
}

// LoadCache loads the on-disk copy so the app works offline.
func (c *Catalog) LoadCache() error {
	if c.backend == BackendModLinks {
		var api HKApiInfo
		if readJSON(c.apiCacheFile(), &api) && api.URL != "" {
			c.mu.Lock()
			c.hkApi = &api
			c.mu.Unlock()
		}
	}
	st, err := os.Stat(c.cacheFile())
	if err != nil {
		return err
	}
	data, err := os.ReadFile(c.cacheFile())
	if err != nil {
		return err
	}
	return c.load(data, st.ModTime())
}

func (c *Catalog) Refresh() error {
	if c.backend == BackendModLinks {
		return c.refreshModLinks()
	}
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
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if err := c.load(data, time.Now()); err != nil {
		return c.tr(err, "tsInvalid")
	}
	_ = os.MkdirAll(c.cacheDir, 0o755)
	_ = os.WriteFile(c.cacheFile(), data, 0o644)
	return nil
}

func (c *Catalog) Get(fullName string) *TSPackage {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.byName[fullName]
}

// Find is case-insensitive lookup (dependency strings sometimes differ in case).
func (c *Catalog) Find(fullName string) *TSPackage {
	if p := c.Get(fullName); p != nil {
		return p
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	for k, p := range c.byName {
		if strings.EqualFold(k, fullName) {
			return p
		}
	}
	return nil
}

func (c *Catalog) All() []*TSPackage {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.packages
}

func (c *Catalog) Fetched() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.fetched
}

func (c *Catalog) Categories() []string {
	set := map[string]bool{}
	for _, p := range c.All() {
		for _, cat := range p.Categories {
			if !strings.HasPrefix(cat, "(Deprecated") {
				set[cat] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (c *Catalog) fetchText(kind, fullName, version string) (string, error) {
	if c.backend == BackendModLinks {
		if kind == "changelog" {
			return "", nil
		}
		if p := c.Find(fullName); p != nil && p.PackageURL != "" {
			return c.fetchGitHubReadme(p.PackageURL)
		}
		return "", nil
	}
	owner, name, ok := strings.Cut(fullName, "-")
	if !ok {
		return "", c.tr(nil, "invalidName")
	}
	url := fmt.Sprintf("https://thunderstore.io/api/experimental/package/%s/%s/%s/%s/", owner, name, version, kind)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return "", nil
	}
	var out struct {
		Markdown string `json:"markdown"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.Markdown, nil
}

// ---- dependency strings & versions ----

// ParseDep splits "Owner-Name-1.2.3" into ("Owner-Name", "1.2.3").
func ParseDep(dep string) (string, string) {
	i := strings.LastIndex(dep, "-")
	if i < 0 {
		return dep, ""
	}
	return dep[:i], dep[i+1:]
}

func IsLoaderPackage(fullName string) bool {
	_, name, _ := strings.Cut(fullName, "-")
	return strings.HasPrefix(strings.ToLower(name), "bepinexpack")
}

// CompareVersions compares dotted numeric versions. Returns -1, 0 or 1.
func CompareVersions(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}
