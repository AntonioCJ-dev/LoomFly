package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// r2modman / Gale compatible profile format (export.r2x inside a zip, shared via Thunderstore).

type r2xVersion struct {
	Major int `yaml:"major"`
	Minor int `yaml:"minor"`
	Patch int `yaml:"patch"`
}

type r2xMod struct {
	Name    string     `yaml:"name"`
	Version r2xVersion `yaml:"version"`
	Enabled bool       `yaml:"enabled"`
}

type r2xProfile struct {
	ProfileName string   `yaml:"profileName"`
	Mods        []r2xMod `yaml:"mods"`
}

var profileAPI = cmp.Or(os.Getenv("LOOMFLY_CODES"), "https://thunderstore.io/api/experimental/legacyprofile/") // the other one, to try things out

func parseVer(v string) r2xVersion {
	p := strings.Split(v, ".")
	get := func(i int) int {
		if i < len(p) {
			n, _ := strconv.Atoi(p[i])
			return n
		}
		return 0
	}
	return r2xVersion{get(0), get(1), get(2)}
}

var hkModSettingsRe = regexp.MustCompile(`(?i)^[^/]+\.GlobalSettings\.json$`)

// isModSettings reports whether a file of configDir (relative, forward slashes) holds a mod's settings and may
// travel with a profile. Hollow Knight's folder is the game's whole data folder: the player's saves and logs
// are there too, and must never leave the computer.
func (m *Manager) isModSettings(rel string) bool {
	if m.isHK() {
		return hkModSettingsRe.MatchString(rel)
	}
	return !strings.HasSuffix(strings.ToLower(rel), ".bak")
}

// buildProfileZip creates an .r2z archive for the given profile (or the current state if name is "").
func (m *Manager) buildProfileZip(name string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	prof := r2xProfile{ProfileName: name}
	if prof.ProfileName == "" {
		prof.ProfileName = "Loomfly"
	}
	var mods []string
	if i := m.profileIndex(name); i >= 0 {
		mods = m.profiles[i].Mods
	} else {
		for k, r := range m.state.Mods {
			if !r.Local {
				mods = append(mods, k)
			}
		}
	}
	for _, k := range mods {
		r := m.findInstalled(k)
		ver := ""
		enabled := true
		if r != nil {
			ver = r.Version
			if m.profileIndex(name) < 0 {
				enabled = r.Enabled
			}
		} else if p := m.cat.Get(k); p != nil && p.Latest() != nil {
			ver = p.Latest().VersionNumber
		}
		if r != nil && r.Local {
			continue
		}
		prof.Mods = append(prof.Mods, r2xMod{Name: k, Version: parseVer(ver), Enabled: enabled})
	}
	// include the loader so r2modman/Gale install it too
	if lp := m.cat.Get(loaderFullName); lp != nil && lp.Latest() != nil {
		prof.Mods = append([]r2xMod{{Name: loaderFullName, Version: parseVer(lp.Latest().VersionNumber), Enabled: true}}, prof.Mods...)
	}
	y, err := yaml.Marshal(prof)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("export.r2x")
	_, _ = w.Write(y)
	root := m.configDir()
	if i := m.profileIndex(name); i >= 0 && m.profiles[i].OwnConfig && m.readSpaces()[spaceConfig].At != m.profiles[i].ID {
		root = m.spaceStore(m.profiles[i].ID, spaceConfig) // waiting its turn
	}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, _ := d.Info(); info != nil && info.Size() > 2<<20 {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if !m.isModSettings(filepath.ToSlash(rel)) {
			return nil
		}
		fw, err := zw.Create("BepInEx/config/" + filepath.ToSlash(rel))
		if err == nil {
			_, _ = fw.Write(mustRead(p))
		}
		return nil
	})
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ShareCode uploads the profile to Thunderstore and returns a code usable in r2modman, Gale or Loomfly.
func (m *Manager) ShareCode(name string) (string, error) {
	data, err := m.buildProfileZip(name)
	if err != nil {
		return "", err
	}
	body := "#r2modman\n" + base64.StdEncoding.EncodeToString(data)
	req, _ := http.NewRequest("POST", profileAPI+"create/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("User-Agent", userAgent)
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return "", m.Lerr(err, "uploadFailed")
	}
	defer resp.Body.Close()
	var out struct {
		Key string `json:"key"`
	}
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", m.Lerr(nil, "tsRejected", resp.Status)
	}
	if err := jsonUnmarshal(b, &out); err != nil || out.Key == "" {
		return "", m.Lerr(nil, "tsUnexpected")
	}
	return out.Key, nil
}

var codeRe = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

func (m *Manager) fetchProfileCode(code string) ([]byte, error) {
	key := codeRe.FindString(code)
	if key == "" {
		return nil, m.Lerr(nil, "codeInvalid")
	}
	req, _ := http.NewRequest("GET", profileAPI+"get/"+key+"/", nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return nil, m.Lerr(err, "profileDownloadFailed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, m.Lerr(nil, "codeNotFound")
	}
	b, _ := io.ReadAll(resp.Body)
	s := strings.TrimSpace(string(b))
	s = strings.TrimPrefix(s, "#r2modman")
	data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, m.Lerr(nil, "profileInvalid")
	}
	return data, nil
}

// profileIn reads the list of mods of a shared profile.
func (m *Manager) profileIn(zr *zip.Reader) (*r2xProfile, error) {
	for _, f := range zr.File {
		if !strings.EqualFold(path.Base(cleanZipPath(f.Name)), "export.r2x") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, m.Lerr(err, "r2xInvalid")
		}
		b, _ := io.ReadAll(io.LimitReader(rc, 8<<20))
		rc.Close()
		prof := &r2xProfile{}
		if err := yaml.Unmarshal(b, prof); err != nil {
			return nil, m.Lerr(err, "r2xInvalid")
		}
		return prof, nil
	}
	return nil, m.Lerr(nil, "r2xMissing")
}

func (m *Manager) ImportCode(code string) (string, error) {
	m.beginTask(m.L("taskDownloadProfile"))
	data, err := m.fetchProfileCode(code)
	if err != nil {
		m.endTask(err)
		return "", err
	}
	return m.ImportProfileZip(data, "")
}

// ImportProfileZip installs an .r2z profile (from a code or a file), creating a Loomfly profile.
func (m *Manager) ImportProfileZip(data []byte, fallbackName string) (string, error) {
	zr, prof, err := m.readProfileZip(data)
	if err != nil {
		m.endTask(err)
		return "", err
	}
	if prof.ProfileName == "" {
		prof.ProfileName = fallbackName
	}
	var finalName string
	err = m.run(m.L("taskImportProfile", prof.ProfileName), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		if len(m.cat.All()) == 0 {
			if err := m.cat.Refresh(); err != nil {
				return err
			}
		}
		if err := m.installLoader(false); err != nil {
			return err
		}
		var wanted, disabled []string
		versions := map[string]string{}
		for _, md := range prof.Mods {
			if IsLoaderPackage(md.Name) {
				continue
			}
			v := fmt.Sprintf("%d.%d.%d", md.Version.Major, md.Version.Minor, md.Version.Patch)
			if p := m.cat.Find(md.Name); p != nil {
				if p.Version(v) != nil {
					versions[p.FullName] = v
				}
				if md.Enabled {
					wanted = append(wanted, p.FullName)
				} else {
					disabled = append(disabled, p.FullName)
				}
			} else {
				m.taskWarn("warnNotOnTS", md.Name)
			}
		}
		// install disabled ones too, then switch them off
		for _, d := range disabled {
			if m.findInstalled(d) == nil {
				if err := m.install(d, versions[d], false); err != nil {
					return err
				}
			}
		}
		name := m.uniqueProfileName(prof.ProfileName)
		if err := m.applyModSet(wanted, versions, nil); err != nil {
			return err
		}
		// The settings that come with a profile are for that profile: the player's own stay as they were.
		prof := Profile{Name: name, Game: m.activeGameID(), Mods: m.enabledList(), Created: time.Now(), ID: newID()}
		store := m.spaceStore(prof.ID, spaceConfig)
		for _, f := range zr.File {
			p := cleanZipPath(f.Name)
			if p == "" || !strings.HasPrefix(strings.ToLower(p), "bepinex/config/") {
				continue
			}
			rel := p[len("bepinex/config/"):]
			if m.configDir() == "" || !m.isModSettings(rel) {
				continue
			}
			if !prof.OwnConfig {
				if err := m.copyCommon(spaceConfig, store); err != nil {
					return m.Lerr(err, "spaceConfigFailed")
				}
				prof.OwnConfig = true
			}
			_ = extractFile(f, filepath.Join(store, filepath.FromSlash(rel)))
		}
		m.profiles = append(m.profiles, prof)
		m.setActiveProfileField(m.activeGameID(), name)
		m.saveSettings()
		m.saveProfiles()
		finalName = name
		m.taskLog("%s", m.L("importedLog", name))
		return nil
	})
	return finalName, err
}
