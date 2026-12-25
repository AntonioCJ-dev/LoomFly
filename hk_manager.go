package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func (m *Manager) isHK() bool {
	return m.activeGame().Backend == BackendModLinks
}

func (m *Manager) hkAssemblyPath() string {
	return filepath.Join(hkManagedDir(m.settings.GamePath), "Assembly-CSharp.dll")
}

func (m *Manager) hkVanillaBackupPath() string {
	return m.hkAssemblyPath() + ".v"
}

func (m *Manager) hkModdedBackupPath() string {
	return m.hkAssemblyPath() + ".m"
}

// hkHasLoader checks if the Modding API seems installed in Hollow Knight.
func (m *Manager) hkHasLoader() bool {
	g := m.settings.GamePath
	if g == "" {
		return false
	}
	return fileExists(filepath.Join(hkManagedDir(g), "MMHOOK_Assembly-CSharp.dll")) ||
		fileExists(filepath.Join(hkManagedDir(g), "Modding.dll")) ||
		(fileExists(m.hkVanillaBackupPath()) && dirExists(hkModsDir(g))) ||
		(fileExists(m.hkModdedBackupPath()) && dirExists(hkModsDir(g)))
}

// hkModsActive reports whether the Modding API Assembly-CSharp.dll is currently active (not vanilla backup).
func (m *Manager) hkModsActive() bool {
	if !m.hkHasLoader() {
		return false
	}
	// If .m backup exists, the modded DLL was swapped out for vanilla mode.
	if fileExists(m.hkModdedBackupPath()) {
		return false
	}
	return true
}

func (m *Manager) hkInstallLoader(force bool) error {
	if err := m.requireGame(); err != nil {
		return err
	}
	if !force && m.state.Loader != nil {
		return nil
	}
	api := m.cat.HKApi()
	if api == nil || api.URL == "" {
		if err := m.cat.RefreshHKApi(); err != nil {
			return m.Lerr(err, "loaderNotFound")
		}
		if api = m.cat.HKApi(); api == nil || api.URL == "" {
			return m.Lerr(nil, "loaderNotFound")
		}
	}
	if len(api.OSLinks) == 0 { // cached from an older Loomfly: fetch the per-build links once
		if m.cat.RefreshHKApi() == nil {
			if a := m.cat.HKApi(); a != nil {
				api = a
			}
		}
	}
	build := gameBuild(GameHollowKnight, m.settings.GamePath)
	url, sha := linkFor(api.OSLinks, build, api.URL, api.SHA256)
	zp := m.cachePath("HK-ModdingAPI-"+build, api.Version)
	if err := m.download(url, zp, "Modding API "+api.Version); err != nil {
		return err
	}
	if sha != "" && !verifyFileSHA256(zp, sha) {
		_ = os.Remove(zp)
		return m.Lerr(nil, "corruptDownload")
	}
	zrc, err := zip.OpenReader(zp)
	if err != nil {
		_ = os.Remove(zp)
		return m.Lerr(err, "corruptDownload")
	}
	defer zrc.Close()

	managed := hkManagedDir(m.settings.GamePath)
	_ = os.MkdirAll(managed, 0o755)
	_ = os.MkdirAll(hkModsDir(m.settings.GamePath), 0o755)

	// Back up original vanilla Assembly-CSharp.dll once (fail loudly on permission errors).
	asm := m.hkAssemblyPath()
	van := m.hkVanillaBackupPath()
	// If the Modding API is already in the DLL (installed by hand, without Scarab/Lumafly's .v copy), it
	// is not the original: don't save it as one, or Vanilla mode would still load mods.
	alreadyModded := hkIsModdedAssembly(asm)
	if alreadyModded && !fileExists(van) {
		m.taskLog("%s", m.L("hkNoVanillaBackup"))
	}
	if fileExists(asm) && !fileExists(van) && !alreadyModded {
		data, err := os.ReadFile(asm)
		if err != nil {
			return m.Lerr(err, "writeFailedGame", "Assembly-CSharp.dll.v")
		}
		if err := os.WriteFile(van, data, 0o644); err != nil {
			return m.Lerr(err, "writeFailedGame", "Assembly-CSharp.dll.v")
		}
	}

	var files []string
	for _, f := range zrc.File {
		p := cleanZipPath(f.Name)
		if p == "" || f.FileInfo().IsDir() {
			continue
		}
		rel := p
		// Strip leading "Managed/" or "hollow_knight_Data/Managed/" if present.
		low := strings.ToLower(rel)
		if idx := strings.Index(low, "managed/"); idx >= 0 {
			rel = rel[idx+len("managed/"):]
		}
		if rel == "" {
			continue
		}
		dest := filepath.Join(managed, filepath.FromSlash(rel))
		m.taskStep(m.L("copying", rel), -1)
		if err := extractFile(f, dest); err != nil {
			return m.Lerr(err, "writeFailedGame", rel)
		}
		files = append(files, rel)
	}
	// Fresh install of the loader means modded Assembly-CSharp.dll is active.
	_ = os.Remove(m.hkModdedBackupPath())

	m.state.Loader = &LoaderRecord{Version: api.Version, Files: files, InstalledAt: time.Now()}
	m.taskLog("%s", m.L("loaderInstalled", api.Version))
	return nil
}

func (m *Manager) hkSetModsActive(on bool) error {
	if m.state.Loader == nil {
		if !on {
			return nil
		}
		if err := m.hkInstallLoader(false); err != nil {
			return err
		}
	}
	asm := m.hkAssemblyPath()
	van := m.hkVanillaBackupPath()
	mod := m.hkModdedBackupPath()
	if on {
		if fileExists(mod) {
			if err := os.Rename(mod, asm); err != nil {
				return err
			}
		}
		return nil
	}
	// Turning vanilla mode ON: require vanilla backup.
	if !fileExists(van) {
		return m.Lerr(nil, "hkNoVanillaBackup")
	}
	if !fileExists(mod) && fileExists(asm) {
		if err := os.Rename(asm, mod); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(van)
	if err != nil {
		return err
	}
	return os.WriteFile(asm, data, 0o644)
}

func (m *Manager) hkRemoveAllModding() error {
	g := m.settings.GamePath
	if err := m.requireGame(); err != nil {
		return err
	}
	asm := m.hkAssemblyPath()
	van := m.hkVanillaBackupPath()
	mod := m.hkModdedBackupPath()
	restored := false
	if fileExists(van) {
		data, err := os.ReadFile(van)
		if err == nil && os.WriteFile(asm, data, 0o644) == nil {
			restored = true
			_ = os.Remove(van) // keep the only original copy if it couldn't be put back
		}
	}
	_ = os.Remove(mod)
	// Hook assemblies only exist with the Modding API; once the original DLL is back, remove them too so
	// the game is detected as unmodded again. (Without the original, the patched DLL stays and needs them.)
	if restored {
		for _, f := range []string{"MMHOOK_Assembly-CSharp.dll", "MMHOOK_PlayMaker.dll"} {
			_ = os.Remove(filepath.Join(hkManagedDir(g), f))
		}
	}
	_ = os.RemoveAll(m.previousRoot())
	if err := os.RemoveAll(hkModsDir(g)); err != nil {
		return m.Lerr(err, "removeBepFailed")
	}
	m.state.Loader = nil
	m.state.Mods = map[string]*ModRecord{}
	_ = os.Remove(m.fallbackStateFile())
	return nil
}

// hkInstallModArchive installs a downloaded Hollow Knight mod (.zip or .dll).
func (m *Manager) hkInstallModArchive(pkg *TSPackage, ver *TSVersion, zp string, asDep bool) (err error) {
	modFolder := pkg.InternalID
	if modFolder == "" {
		modFolder = displayName(pkg.FullName)
	}
	if prev := m.state.Mods[pkg.FullName]; prev != nil && len(prev.Files) > 0 {
		// updates stay in the folder the mod already has
		if parts := strings.Split(prev.Files[0], "/"); len(parts) >= 3 && strings.EqualFold(parts[0], "Mods") && !strings.EqualFold(parts[1], "Disabled") {
			modFolder = parts[1]
		}
	} else {
		modFolder = m.hkExistingFolder(modFolder)
	}
	old := m.state.Mods[pkg.FullName]
	wasDisabled := false
	if old != nil {
		asDep = asDep && old.Dependency
		wasDisabled = !old.Enabled
		if err := m.keepPrevious(old, ver.VersionNumber); err != nil {
			return err
		}
		m.removeFiles(old, false)
		defer func() {
			if err != nil {
				m.undoUpdate(old)
			}
		}()
	}

	var files []string
	dlURL, _ := linkFor(ver.OSLinks, gameBuild(GameHollowKnight, m.settings.GamePath), ver.DownloadURL, ver.SHA256)
	if strings.HasSuffix(strings.ToLower(dlURL), ".dll") {
		base := path.Base(dlURL)
		if base == "" || base == "." {
			base = modFolder + ".dll"
		}
		data, err := os.ReadFile(zp)
		if err != nil {
			return err
		}
		rel := "Mods/" + modFolder + "/" + base
		dest := filepath.Join(hkManagedDir(m.settings.GamePath), filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(dest), 0o755)
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return m.Lerr(err, "writeFailed", rel)
		}
		files = append(files, rel)
	} else {
		zrc, err := zip.OpenReader(zp)
		if err != nil {
			_ = os.Remove(zp)
			return m.Lerr(err, "corruptPkg", pkg.Name)
		}
		defer zrc.Close()

		// Detect single top-level wrapper folder.
		top := ""
		single := true
		for _, f := range zrc.File {
			p := cleanZipPath(f.Name)
			if p == "" {
				continue
			}
			seg, _, has := strings.Cut(p, "/")
			if !has {
				single = false
				break
			}
			if top == "" {
				top = seg
			} else if top != seg {
				single = false
				break
			}
		}

		n := len(zrc.File)
		for i, f := range zrc.File {
			p := cleanZipPath(f.Name)
			if p == "" || f.FileInfo().IsDir() {
				continue
			}
			if single && top != "" {
				p = strings.TrimPrefix(p, top+"/")
			}
			if p == "" {
				continue
			}
			rel := "Mods/" + modFolder + "/" + p
			dest := filepath.Join(hkManagedDir(m.settings.GamePath), filepath.FromSlash(rel))
			m.taskStep(m.L("extracting", path.Base(p)), float64(i+1)/float64(n))
			if err := extractFile(f, dest); err != nil {
				return m.Lerr(err, "writeFailed", rel)
			}
			files = append(files, rel)
		}
	}

	rec := &ModRecord{
		FullName: pkg.FullName, Owner: pkg.Owner, Name: pkg.Name, Version: ver.VersionNumber,
		Description: ver.Description, Icon: ver.Icon, Files: files, Enabled: true,
		Dependency: asDep, Dependencies: ver.Dependencies, InstalledAt: time.Now(),
		ByHand: old != nil && old.ByHand,
	}
	m.state.Mods[pkg.FullName] = rec
	if wasDisabled {
		_ = m.moveFiles(rec, false)
	}
	if old != nil && old.Version != ver.VersionNumber {
		m.taskLog("%s", m.L("updatedLog", pkg.Name, old.Version, ver.VersionNumber))
	} else {
		m.taskLog("%s", m.L("installedLog", pkg.Name, ver.VersionNumber))
	}
	return nil
}

// hkExistingFolder finds the folder of a mod that was put there by hand under a slightly different name
// ("Arcade Knight" for "ArcadeKnight"), so installing takes it over instead of leaving two copies.
func (m *Manager) hkExistingFolder(want string) string {
	key := plainName(want)
	if key == "" {
		return want
	}
	found := want
	for _, name := range m.hkUnmanaged() {
		if strings.EqualFold(name, want) {
			return name
		}
		if fi, err := os.Stat(filepath.Join(hkModsDir(m.settings.GamePath), name)); err == nil && fi.IsDir() && plainName(name) == key {
			found = name
		}
	}
	return found
}

func (m *Manager) hkUnmanaged() []string {
	known := map[string]bool{"disabled": true, "loomfly-state.json": true}
	for _, r := range m.state.Mods {
		for _, f := range r.Files {
			parts := strings.Split(f, "/")
			if len(parts) >= 2 && strings.EqualFold(parts[0], "Mods") {
				known[strings.ToLower(parts[1])] = true
			}
		}
	}
	out := []string{}
	entries, _ := os.ReadDir(hkModsDir(m.settings.GamePath))
	for _, e := range entries {
		if !known[strings.ToLower(e.Name())] {
			out = append(out, e.Name())
		}
	}
	return out
}

func (m *Manager) hkInstallLocal(fileName string, data []byte) error {
	base := strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
	cleanBase := strings.ReplaceAll(base, " ", "_")
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".dll":
		fullName := "Local-" + cleanBase
		rel := "Mods/" + cleanBase + "/" + filepath.Base(fileName)
		dest := filepath.Join(hkManagedDir(m.settings.GamePath), filepath.FromSlash(rel))
		if old := m.state.Mods[fullName]; old != nil {
			m.removeFiles(old, false)
		}
		_ = os.MkdirAll(filepath.Dir(dest), 0o755)
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return err
		}
		m.state.Mods[fullName] = &ModRecord{
			FullName: fullName, Owner: "Local", Name: base, Version: "local",
			Description: "local:" + filepath.Base(fileName), Files: []string{rel},
			Enabled: true, Local: true, InstalledAt: time.Now(),
		}
		m.taskLog("%s", m.L("installedFileLog", fileName))
		return nil
	case ".zip":
		zr, err := zip.NewReader(strings.NewReader(string(data)), int64(len(data)))
		if err != nil {
			return m.Lerr(err, "badZip")
		}
		fullName := "Local-" + cleanBase
		var files []string
		for _, f := range zr.File {
			p := cleanZipPath(f.Name)
			if p == "" || f.FileInfo().IsDir() {
				continue
			}
			rel := "Mods/" + cleanBase + "/" + p
			dest := filepath.Join(hkManagedDir(m.settings.GamePath), filepath.FromSlash(rel))
			if err := extractFile(f, dest); err != nil {
				return m.Lerr(err, "writeFailed", rel)
			}
			files = append(files, rel)
		}
		m.state.Mods[fullName] = &ModRecord{
			FullName: fullName, Owner: "Local", Name: base, Version: "local",
			Description: "local:" + filepath.Base(fileName), Files: files,
			Enabled: true, Local: true, InstalledAt: time.Now(),
		}
		m.taskLog("%s", m.L("installedFileLog", fileName))
		return nil
	}
	return m.Lerr(nil, "unsupportedFormat")
}

func (m *Manager) hkLoaderUpdate() string {
	if m.state.Loader == nil || m.state.Loader.External {
		return ""
	}
	api := m.cat.HKApi()
	if api != nil && api.Version != "" && CompareVersions(api.Version, m.state.Loader.Version) > 0 {
		return api.Version
	}
	return ""
}

func (m *Manager) hkDumpDebug(msg string, args ...any) {
	m.taskLog("%s", fmt.Sprintf(msg, args...))
}

// hkIsModdedAssembly reports whether Assembly-CSharp.dll is the Modding API's patched build: only that
// build contains the ModHooks type, so after "verify game files" the original is recognised again.
func hkIsModdedAssembly(p string) bool {
	b, err := os.ReadFile(p)
	return err == nil && bytes.Contains(b, []byte("ModHooks"))
}
