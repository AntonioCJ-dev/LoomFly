package main

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	GameSilksong     = "silksong"
	GameHollowKnight = "hollowknight"

	BackendBepInEx  = "bepinex"
	BackendModLinks = "modlinks"

	DefaultModLinksURL = "https://raw.githubusercontent.com/hk-modding/modlinks/main/ModLinks.xml"
	DefaultApiLinksURL = "https://raw.githubusercontent.com/hk-modding/modlinks/main/ApiLinks.xml"
)

// GameConfig describes a supported game so adding new games is declarative.
type GameConfig struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	ShortName      string   `json:"shortName"`
	Subtitle       string   `json:"subtitle"`
	Backend        string   `json:"backend"` // bepinex | modlinks
	SteamAppID     string   `json:"steamAppId"`
	ExeKeywords    []string `json:"-"`
	ExeExclude     []string `json:"-"`
	FolderNames    []string `json:"-"`
	GlobPattern    string   `json:"-"`
	GOGKeyword     string   `json:"-"`
	TeamCherryDir  string   `json:"-"`
	CatalogURL     string   `json:"catalogUrl"`
	ApiLinksURL    string   `json:"apiLinksUrl,omitempty"`
	LoaderFullName string   `json:"-"`
	LoaderName     string   `json:"loaderName"`
	SourceName     string   `json:"sourceName"`
	WebsiteURL     string   `json:"websiteUrl"`
	// The latest version that left many mods in doubt, if any
	Milestone *Milestone `json:"milestone,omitempty"`
}

var builtinGames = []GameConfig{
	{
		ID:             GameSilksong,
		Name:           "Hollow Knight: Silksong",
		ShortName:      "Silksong",
		Subtitle:       "Silksong",
		Backend:        BackendBepInEx,
		SteamAppID:     "1030300",
		ExeKeywords:    []string{"silksong"},
		FolderNames:    []string{"Hollow Knight Silksong", "Hollow Knight- Silksong"},
		GlobPattern:    "*Silksong*",
		GOGKeyword:     "silksong",
		TeamCherryDir:  "Hollow Knight Silksong",
		CatalogURL:     catalogURL,
		LoaderFullName: loaderFullName,
		LoaderName:     "BepInEx",
		SourceName:     "Thunderstore",
		WebsiteURL:     "https://thunderstore.io/c/hollow-knight-silksong/",
		Milestone:      &Milestone{Name: "Sea of Sorrow", Date: "2026-12-11"},
	},
	{
		ID:            GameHollowKnight,
		Name:          "Hollow Knight",
		ShortName:     "Hollow Knight",
		Subtitle:      "Hollow Knight",
		Backend:       BackendModLinks,
		SteamAppID:    "367520",
		ExeKeywords:   []string{"hollow knight", "hollow_knight"},
		ExeExclude:    []string{"silksong"},
		FolderNames:   []string{"Hollow Knight"},
		GlobPattern:   "Hollow Knight*",
		GOGKeyword:    "hollow knight",
		TeamCherryDir: "Hollow Knight",
		CatalogURL:    DefaultModLinksURL,
		ApiLinksURL:   DefaultApiLinksURL,
		LoaderName:    "Modding API",
		SourceName:    "ModLinks",
		WebsiteURL:    "https://github.com/hk-modding/modlinks",
	},
}

func AllGames() []GameConfig {
	out := make([]GameConfig, len(builtinGames))
	copy(out, builtinGames)
	return out
}

func GetGameConfig(id string) GameConfig {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, g := range builtinGames {
		if g.ID == id {
			return g
		}
	}
	return builtinGames[0]
}

func ValidGameID(id string) bool {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, g := range builtinGames {
		if g.ID == id {
			return true
		}
	}
	return false
}

// effectiveCatalogURL returns the configured catalog URL for a game, respecting user overrides.
func (m *Manager) effectiveCatalogURL(gameID string) string {
	cfg := GetGameConfig(gameID)
	if cfg.ID == GameHollowKnight && strings.TrimSpace(m.settings.ModLinksURL) != "" {
		return strings.TrimSpace(m.settings.ModLinksURL)
	}
	return cfg.CatalogURL
}

// effectiveApiLinksURL returns the configured ApiLinks.xml URL for Hollow Knight.
func (m *Manager) effectiveApiLinksURL(gameID string) string {
	cfg := GetGameConfig(gameID)
	if cfg.ID == GameHollowKnight && strings.TrimSpace(m.settings.ApiLinksURL) != "" {
		return strings.TrimSpace(m.settings.ApiLinksURL)
	}
	return cfg.ApiLinksURL
}

// activeGameID returns the normalized active game ID.
func (m *Manager) activeGameID() string {
	if ValidGameID(m.settings.ActiveGame) {
		return strings.ToLower(strings.TrimSpace(m.settings.ActiveGame))
	}
	return GameSilksong
}

func (m *Manager) activeGame() GameConfig {
	return GetGameConfig(m.activeGameID())
}

func (m *Manager) gamePathFor(gameID string) string {
	gameID = GetGameConfig(gameID).ID
	if m.settings.GamePaths != nil {
		if p := m.settings.GamePaths[gameID]; p != "" {
			return p
		}
	}
	if gameID == GameSilksong && m.settings.GamePath != "" {
		return m.settings.GamePath
	}
	return ""
}

func (m *Manager) launchModeFor(gameID string) string {
	gameID = GetGameConfig(gameID).ID
	if m.settings.LaunchModes != nil {
		if lm := m.settings.LaunchModes[gameID]; lm != "" {
			return lm
		}
	}
	if m.settings.LaunchMode != "" {
		return m.settings.LaunchMode
	}
	return "auto"
}

func (m *Manager) activeProfileFor(gameID string) string {
	gameID = GetGameConfig(gameID).ID
	if m.settings.ActiveProfiles != nil {
		if p := m.settings.ActiveProfiles[gameID]; p != "" {
			return p
		}
	}
	return ""
}

func (m *Manager) setGamePathField(gameID, p string) {
	gameID = GetGameConfig(gameID).ID
	if m.settings.GamePaths == nil {
		m.settings.GamePaths = map[string]string{}
	}
	m.settings.GamePaths[gameID] = p
	if gameID == m.activeGameID() {
		m.settings.GamePath = p
	}
}

func (m *Manager) setActiveProfileField(gameID, name string) {
	gameID = GetGameConfig(gameID).ID
	if m.settings.ActiveProfiles == nil {
		m.settings.ActiveProfiles = map[string]string{}
	}
	m.settings.ActiveProfiles[gameID] = name
	if gameID == m.activeGameID() {
		m.settings.ActiveProfile = name
	}
}

// hkManagedDir returns <game>/hollow_knight_Data/Managed (or any *_Data/Managed fallback).
func hkManagedDir(gameDir string) string {
	if app := macAppFor(GameHollowKnight, gameDir); app != "" { // macOS: inside the .app bundle
		return filepath.Join(app, "Contents", "Resources", "Data", "Managed")
	}
	p := filepath.Join(gameDir, "hollow_knight_Data", "Managed")
	if dirExists(p) {
		return p
	}
	entries, _ := os.ReadDir(gameDir)
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), "_Data") {
			cand := filepath.Join(gameDir, e.Name(), "Managed")
			if dirExists(cand) {
				return cand
			}
		}
	}
	return p
}

func hkModsDir(gameDir string) string {
	return filepath.Join(hkManagedDir(gameDir), "Mods")
}

func hkDisabledDir(gameDir string) string {
	return filepath.Join(hkModsDir(gameDir), "Disabled")
}
