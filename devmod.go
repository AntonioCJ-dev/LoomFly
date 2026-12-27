package main

import (
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// For those who make mods: the DLL that their project builds is copied to the game each time it changes, and its
// part of the log can be read alone. The project's files are only read.

type devLink struct {
	ID     string    `json:"id"`   // the assembly's name
	Path   string    `json:"path"` // what was chosen: a DLL, a .csproj or a folder
	Sig    string    `json:"sig"`  // of the build that is in the game
	Copied time.Time `json:"copied"`
	Pub    *pubInfo  `json:"pub,omitempty"` // what was written to publish it (publish.go)
	Zip    string    `json:"zip,omitempty"` // the last one made
}

type devTools struct {
	mu       sync.Mutex
	seen     map[string]string // the build seen in the last look, by game and link
	bad      map[string]string // the last one that couldn't be read
	building sync.Mutex
	guid     map[string]string // plugin ids of the DLLs in the game, by path and signature
}

// DevMod is what the page shows of a linked mod.
type DevMod struct {
	ID        string    `json:"id"`
	FullName  string    `json:"fullName"`
	Name      string    `json:"name"`
	GUID      string    `json:"guid,omitempty"`
	Version   string    `json:"version,omitempty"`
	Path      string    `json:"path"`
	DLL       string    `json:"dll,omitempty"` // empty if there is no build to be found
	Built     time.Time `json:"built"`
	Copied    time.Time `json:"copied"`
	Waiting   bool      `json:"waiting,omitempty"` // for the game to be closed
	Bad       bool      `json:"bad,omitempty"`     // the last build isn't a .NET assembly
	Loads     bool      `json:"loads"`             // it has something that the loader starts
	Project   bool      `json:"project"`           // there are sources, and they can be built from here
	Open      bool      `json:"open"`              // the game is
	Installed bool      `json:"installed"`
	Enabled   bool      `json:"enabled"`
	Clash     string    `json:"clash,omitempty"` // another copy of the same mod
	Missing   []devNeed `json:"missing,omitempty"`
	Lacks     []string  `json:"lacks,omitempty"` // what it uses that the installed game doesn't have
}

type devNeed struct {
	ID  string `json:"id"`
	Mod string `json:"mod,omitempty"` // who has it, if known
}

var (
	errNoBuild  = errors.New("no build")
	errNotAMod  = errors.New("not a mod")
	devSkip     = map[string]bool{"obj": true, "ref": true, "refint": true, "publish": true, "node_modules": true, "packages": true, "library": true}
	csprojName  = regexp.MustCompile(`<AssemblyName>\s*([^<$]+?)\s*</AssemblyName>`)
	devMaxFiles = 400
)

// ---------------------------------------------------------------- what is inside a DLL

type aboutMod struct {
	Name, GUID, Version string
	Loads, Bad          bool
	Needs               []string        // plugins that have to be there
	refs                []string        // assemblies it uses
	names               map[string]bool // how it signs in the log
	spaces              map[string]bool // first part of its namespaces
	types               map[string]bool // its classes without a namespace
}

func aboutDLL(b []byte, hk bool) (a aboutMod) {
	a = aboutMod{names: map[string]bool{}, spaces: map[string]bool{}, types: map[string]bool{}}
	defer func() {
		if recover() != nil {
			a.Bad = true
		}
	}()
	c, err := openCLR(b)
	if err != nil {
		a.Bad = true
		return
	}
	a.Name = c.name
	if c.rows[tAssembly] > 0 {
		r := c.row(tAssembly, 1)
		v := []string{}
		for _, n := range r[1:5] {
			v = append(v, strconv.Itoa(n))
		}
		if a.Version = strings.Join(v, "."); a.Version == "0.0.0.0" { // it doesn't say
			a.Version = ""
		}
	}
	for i := 1; i <= c.rows[tAssemblyRef]; i++ {
		a.refs = append(a.refs, c.str(c.row(tAssemblyRef, i)[6]))
	}
	for i := 1; i <= c.rows[tTypeDef]; i++ {
		n := c.typeNames[i]
		if strings.ContainsAny(n, "<") || strings.Contains(n, "/") {
			continue
		}
		root, _, dotted := strings.Cut(n, ".")
		if !dotted {
			a.types[n] = true
		} else if !frameworkNS[strings.ToLower(root)] {
			a.spaces[root] = true
		}
	}
	if hk {
		a.hkMods(c)
	} else {
		a.plugins(c)
	}
	return
}

// plugins reads [BepInPlugin(id, name, version)] and [BepInDependency(id, …)].
func (a *aboutMod) plugins(c *clr) {
	for i := 1; i <= c.rows[tCustomAttribute]; i++ {
		r := c.row(tCustomAttribute, i)
		t, x := coded("CAT", r[1])
		if t != tMemberRef {
			continue
		}
		mr := c.row(tMemberRef, x)
		t, x = coded("MRP", mr[0])
		if t != tTypeRef {
			continue
		}
		_, n := c.typeRef(x)
		if n != "BepInEx.BepInPlugin" && n != "BepInEx.BepInDependency" {
			continue
		}
		v := c.bytes(r[2])[2:]
		text := func() string {
			if v[0] == 0xff {
				v = v[1:]
				return ""
			}
			k, rest := clrLen(v)
			v = rest[k:]
			return string(rest[:k])
		}
		id := text()
		if n == "BepInEx.BepInDependency" {
			if strings.Contains(c.sig(mr[2]), "DependencyFlags") && len(v) >= 4 && binary.LittleEndian.Uint32(v)&1 == 0 {
				continue // it can do without it
			}
			if !slices.Contains(a.Needs, id) {
				a.Needs = append(a.Needs, id)
			}
			continue
		}
		name, version := text(), text()
		a.names[name] = true
		if !a.Loads {
			a.Loads, a.GUID, a.Name, a.Version = true, id, name, version
		}
	}
}

// hkMods looks for the classes that inherit from the Modding API's Mod, directly or through others of its own.
func (a *aboutMod) hkMods(c *clr) {
	base := map[string]string{}
	for i := 1; i <= c.rows[tTypeDef]; i++ {
		if r := c.row(tTypeDef, i); r[3]>>2 != 0 {
			_, base[c.typeNames[i]] = c.typeOf(r[3])
		}
	}
	const abstract = 0x80
	for i := 1; i <= c.rows[tTypeDef]; i++ {
		n := c.typeNames[i]
		short := n[strings.LastIndexAny(n, "./")+1:]
		if !strings.Contains(n, "<") {
			a.names[short] = true // anything Loggable signs with the name of its class
		}
		if c.row(tTypeDef, i)[0]&abstract != 0 || a.Loads {
			continue
		}
		b := base[n]
		for k := 0; k < 10 && b != ""; k++ {
			if b == "Modding.Mod" || strings.HasPrefix(b, "Modding.Mod`") {
				a.Loads, a.Name = true, short
				break
			}
			b = base[b]
		}
	}
}

// ---------------------------------------------------------------- finding the build

// findBuild gives the DLL that a project has built last. p may also be the DLL itself.
func findBuild(p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), `"`)
	if p == "" {
		return "", errNotAMod
	}
	p = filepath.Clean(p)
	dir := p
	if !dirExists(p) {
		switch strings.ToLower(filepath.Ext(p)) {
		case ".dll":
			if fileExists(p) {
				return p, nil
			}
			return "", errNoBuild
		case ".csproj":
			dir = filepath.Dir(p)
		default:
			return "", errNotAMod
		}
	}
	names := map[string]bool{}
	project := func(f string) {
		b, err := os.ReadFile(f)
		if err != nil {
			return
		}
		names[strings.ToLower(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)))] = true
		if mm := csprojName.FindSubmatch(b); mm != nil {
			names[strings.ToLower(string(mm[1]))] = true
		}
	}
	dlls, seen := []string{}, 0
	_ = filepath.WalkDir(dir, func(f string, d fs.DirEntry, err error) error {
		if seen++; seen > 20000 {
			return filepath.SkipAll
		}
		if err != nil {
			return nil
		}
		if d.IsDir() {
			rel, _ := filepath.Rel(dir, f)
			if f != dir && (devSkip[strings.ToLower(d.Name())] || strings.HasPrefix(d.Name(), ".") || strings.Count(filepath.ToSlash(rel), "/") > 6) {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(f)) {
		case ".csproj":
			if dir == p { // a folder: any of its projects
				project(f)
			}
		case ".dll":
			dlls = append(dlls, f)
		}
		return nil
	})
	if dir != p {
		project(p)
	}
	best, when := "", time.Time{}
	for _, f := range dlls {
		if len(names) > 0 && !names[strings.ToLower(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)))] {
			continue
		}
		info, err := os.Stat(f)
		if err != nil || !info.ModTime().After(when) {
			continue
		}
		if len(names) == 0 && !isModDLL(f) { // no project here, just DLLs: the one that is a mod
			continue
		}
		best, when = f, info.ModTime()
	}
	if best == "" {
		return "", errNoBuild
	}
	return best, nil
}

// hasProject says if there is a .csproj to be built.
func hasProject(l devLink) bool {
	if strings.EqualFold(filepath.Ext(l.Path), ".csproj") {
		return fileExists(l.Path)
	}
	f, _ := filepath.Glob(filepath.Join(l.Path, "*.csproj"))
	return len(f) == 1
}

func isModDLL(f string) bool {
	b, err := os.ReadFile(f)
	return err == nil && (aboutDLL(b, false).Loads || aboutDLL(b, true).Loads)
}

// besides says if what is next to the DLL is part of the build. It is in a project's output folder, but not when
// the DLL is loose among other things.
func besides(link, dll string) bool {
	dir := filepath.Dir(dll)
	if l, _ := filepath.Glob(filepath.Join(dir, "*.csproj")); len(l) > 0 {
		return false
	}
	link = filepath.Clean(strings.Trim(strings.TrimSpace(link), `"`))
	if strings.EqualFold(filepath.Ext(link), ".csproj") || dirExists(link) && link != dir {
		return true
	}
	return slices.Contains(strings.Split(strings.ToLower(filepath.ToSlash(dir)), "/"), "bin")
}

type devFile struct{ from, rel string }

// buildFiles lists what goes to the game: the DLL, its symbols and what else the build has left, except what the
// game, the loader or other mods have already.
func (m *Manager) buildFiles(link devLink, dll string) (out []devFile, sig string) {
	dir, own := filepath.Dir(dll), filepath.Base(dll)
	add := func(f string) {
		rel, err := filepath.Rel(dir, f)
		if err == nil && len(out) < devMaxFiles {
			out = append(out, devFile{f, filepath.ToSlash(rel)})
			sig += filepath.ToSlash(rel) + ":" + fileSig(f) + ";"
		}
	}
	add(dll)
	stem := strings.TrimSuffix(own, filepath.Ext(own))
	if !besides(link.Path, dll) {
		if f := filepath.Join(dir, stem+".pdb"); fileExists(f) {
			add(f)
		}
		return
	}
	theirs := m.othersDLLs(link.ID)
	_ = filepath.WalkDir(dir, func(f string, d fs.DirEntry, err error) error {
		if err != nil || f == dir {
			return nil
		}
		low := strings.ToLower(d.Name())
		if d.IsDir() {
			if devSkip[low] || strings.HasPrefix(low, ".") || fileExists(filepath.Join(f, own)) { // another build
				return filepath.SkipDir
			}
			return nil
		}
		base := strings.TrimSuffix(low, filepath.Ext(low))
		switch {
		case f == dll, strings.HasSuffix(low, ".deps.json"), strings.HasSuffix(low, ".runtimeconfig.json"):
			return nil
		case strings.HasSuffix(low, ".dll"), strings.HasSuffix(low, ".pdb"), strings.HasSuffix(low, ".xml"):
			if theirs[base+".dll"] {
				return nil
			}
			if strings.HasSuffix(low, ".xml") && fileExists(strings.TrimSuffix(f, filepath.Ext(f))+".dll") { // documentation
				return nil
			}
		}
		add(f)
		return nil
	})
	return
}

// othersDLLs are the assemblies that are there without this mod.
func (m *Manager) othersDLLs(id string) map[string]bool {
	out := map[string]bool{}
	list := func(dir string) {
		l, _ := os.ReadDir(dir)
		for _, e := range l {
			if n := strings.ToLower(e.Name()); strings.HasSuffix(n, ".dll") {
				out[n] = true
			}
		}
	}
	list(managedDir(m.activeGameID(), m.settings.GamePath))
	if !m.isHK() {
		list(filepath.Join(m.settings.GamePath, "BepInEx", "core"))
	}
	me := m.devName(id)
	for k, r := range m.state.Mods {
		if k == me {
			continue
		}
		for _, f := range r.Files {
			if n := strings.ToLower(path.Base(f)); strings.HasSuffix(n, ".dll") {
				out[n] = true
			}
		}
	}
	delete(out, strings.ToLower(id)+".dll")
	return out
}

// ---------------------------------------------------------------- the links

var devClean = regexp.MustCompile(`[^A-Za-z0-9_.]+`)

func (m *Manager) devName(id string) string { return "Local-" + devClean.ReplaceAllString(id, "_") }

func (m *Manager) devFile() string { return filepath.Join(m.dataDir, "devmods.json") }

func (m *Manager) devLinks() map[string][]devLink {
	all := map[string][]devLink{}
	readJSON(m.devFile(), &all)
	return all
}

func (m *Manager) saveDevLink(l devLink) {
	all, g := m.devLinks(), m.activeGameID()
	if i := slices.IndexFunc(all[g], func(x devLink) bool { return strings.EqualFold(x.ID, l.ID) }); i >= 0 {
		all[g][i] = l
	} else {
		all[g] = append(all[g], l)
	}
	_ = writeJSON(m.devFile(), all)
}

func (m *Manager) devLink(id string) (devLink, bool) {
	for _, l := range m.devLinks()[m.activeGameID()] {
		if strings.EqualFold(l.ID, id) {
			return l, true
		}
	}
	return devLink{}, false
}

// DevLink starts to follow a mod's project and copies what it has built.
func (m *Manager) DevLink(p string) error {
	p = strings.Trim(strings.TrimSpace(p), `"`)
	return m.run(m.L("devLinking"), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		dll, err := findBuild(p)
		if errors.Is(err, errNoBuild) {
			return m.Lerr(nil, "devNoBuild")
		} else if err != nil {
			return m.Lerr(nil, "devNotAMod")
		}
		if rel, err := filepath.Rel(m.settings.GamePath, dll); err == nil && filepath.IsLocal(rel) {
			return m.Lerr(nil, "devInGame")
		}
		id := strings.TrimSuffix(filepath.Base(dll), filepath.Ext(dll))
		if _, ok := m.devLink(id); ok {
			return m.Lerr(nil, "devTwice", id)
		}
		if m.gameOpen() {
			return m.Lerr(nil, "closeGameFirst")
		}
		if err := m.installLoader(false); err != nil {
			return err
		}
		return m.devCopy(devLink{ID: id, Path: filepath.Clean(p)}, dll)
	})
}

// DevUnlink stops following it and takes its copy out of the game.
func (m *Manager) DevUnlink(id string) error {
	return m.run(m.L("taskUninstall", id), func() error {
		if m.Trial() != nil {
			return m.Lerr(nil, "trialAlready")
		}
		l, ok := m.devLink(id)
		if !ok {
			return nil
		}
		if m.gameOpen() {
			return m.Lerr(nil, "closeGameFirst")
		}
		if m.state.Mods[m.devName(l.ID)] != nil { // it may have never been built
			if err := m.uninstall(m.devName(l.ID), false); err != nil {
				return err
			}
		}
		all, g := m.devLinks(), m.activeGameID()
		all[g] = slices.DeleteFunc(all[g], func(x devLink) bool { return x.ID == l.ID })
		return writeJSON(m.devFile(), all)
	})
}

// lockOp waits for its turn: what follows a build or the game's closing comes at the same time as the watcher.
func (m *Manager) lockOp(wait time.Duration) bool {
	for end := time.Now().Add(wait); !m.op.TryLock(); time.Sleep(40 * time.Millisecond) {
		if time.Now().After(end) {
			return false
		}
	}
	return true
}

// DevSync copies the last build now, and turns the mod on, for the game to be started right after.
func (m *Manager) DevSync(id string) error {
	if !m.lockOp(15 * time.Second) {
		return m.Lerr(nil, "busy")
	}
	defer m.op.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.devLink(id)
	if !ok {
		return nil
	}
	if m.Trial() != nil {
		return m.Lerr(nil, "trialAlready")
	}
	if m.gameOpen() {
		return m.Lerr(nil, "closeGameFirst")
	}
	dll, err := findBuild(l.Path)
	if err != nil {
		return m.Lerr(nil, "devNoBuild")
	}
	name := m.devName(l.ID)
	if _, sig := m.buildFiles(l, dll); sig != l.Sig || m.state.Mods[name] == nil {
		if err := m.devCopy(l, dll); err != nil {
			return err
		}
	}
	if r := m.state.Mods[name]; r != nil && !r.Enabled {
		if err := m.setEnabled(name, true); err != nil {
			return err
		}
	}
	m.saveState()
	m.syncActiveProfile()
	return nil
}

func (m *Manager) devCopy(l devLink, dll string) error {
	files, sig := m.buildFiles(l, dll)
	data := make([][]byte, len(files)) // everything is read before anything in the game changes
	for i, f := range files {
		b, err := os.ReadFile(f.from)
		if err != nil {
			return m.Lerr(err, "devCantRead", f.rel)
		}
		data[i] = b
	}
	a := aboutDLL(data[0], m.isHK())
	if a.Bad {
		return m.Lerr(nil, "devBad", filepath.Base(dll))
	}
	name := m.devName(l.ID)
	folder := "BepInEx/plugins/" + name
	if m.isHK() {
		folder = "Mods/" + strings.TrimPrefix(name, "Local-")
	}
	old := m.state.Mods[name]
	r := &ModRecord{FullName: name, Owner: "Local", Name: l.ID, Version: a.Version, Description: "local:" + filepath.Base(dll),
		Enabled: true, Local: true, InstalledAt: time.Now()}
	if r.Version == "" {
		r.Version = "local"
	}
	if old != nil {
		r.Enabled, r.Pinned = old.Enabled, old.Pinned
	}
	for i, f := range files {
		rel := folder + "/" + f.rel
		to := m.modFilePath(r, rel)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return m.Lerr(err, "writeFailed", rel)
		}
		if err := os.WriteFile(to, data[i], 0o644); err != nil {
			return m.Lerr(err, "writeFailed", rel)
		}
		r.Files = append(r.Files, rel)
	}
	if old != nil { // what isn't built any more. removeFiles isn't for this: it takes the whole folder
		root := filepath.Dir(m.modFilePath(r, folder+"/x"))
		for _, f := range old.Files {
			if !slices.Contains(r.Files, f) {
				p := m.modFilePath(old, f)
				_ = os.Remove(p)
				removeEmptyDirs(filepath.Dir(p), root)
			}
		}
	}
	m.state.Mods[name] = r
	l.Sig, l.Copied = sig, r.InstalledAt
	m.saveDevLink(l)
	return nil
}

// devStep looks at the projects once. A build is copied when it hasn't changed since the last look, as it may
// still be being written, and with the game closed.
func (m *Manager) devStep() {
	if !m.op.TryLock() {
		return
	}
	defer m.op.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.settings.DevTools || m.settings.GamePath == "" {
		return
	}
	g := m.activeGameID()
	copied := false
	for _, l := range m.devLinks()[g] {
		dll, err := findBuild(l.Path)
		if err != nil {
			continue
		}
		_, sig := m.buildFiles(l, dll)
		k := g + "|" + l.ID
		m.dev.mu.Lock()
		if m.dev.seen == nil {
			m.dev.seen, m.dev.bad = map[string]string{}, map[string]string{}
		}
		still, bad := m.dev.seen[k] == sig, m.dev.bad[k] == sig
		m.dev.seen[k] = sig
		m.dev.mu.Unlock()
		if sig == l.Sig || !still || bad || m.gameOpen() {
			continue
		}
		if err := m.devCopy(l, dll); err == nil {
			copied = true
		} else if b, rerr := os.ReadFile(dll); rerr == nil && aboutDLL(b, m.isHK()).Bad {
			m.dev.mu.Lock()
			m.dev.bad[k] = sig
			m.dev.mu.Unlock()
		}
	}
	if copied {
		m.saveState()
		m.syncActiveProfile()
	}
}

func (m *Manager) watchDev(stop <-chan struct{}) {
	tk := time.NewTicker(1500 * time.Millisecond)
	defer tk.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
			m.devStep()
		}
	}
}

// ---------------------------------------------------------------- how it is

// DevMods tells how the linked mods of the active game are.
func (m *Manager) DevMods() []DevMod {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []DevMod{}
	links := m.devLinks()[m.activeGameID()]
	if len(links) == 0 || m.settings.GamePath == "" {
		return out
	}
	open, broken := m.gameOpen(), m.brokenMods()
	guids := m.pluginIDs()
	for _, l := range links {
		d := DevMod{ID: l.ID, Name: l.ID, FullName: m.devName(l.ID), Path: l.Path, Copied: l.Copied, Project: hasProject(l), Open: open}
		r := m.state.Mods[d.FullName]
		var b []byte
		if dll, err := findBuild(l.Path); err == nil {
			d.DLL = dll
			if fi, err := os.Stat(dll); err == nil {
				d.Built = fi.ModTime()
			}
			_, sig := m.buildFiles(l, dll)
			m.dev.mu.Lock()
			d.Bad = m.dev.bad[m.activeGameID()+"|"+l.ID] == sig
			m.dev.mu.Unlock()
			d.Waiting = sig != l.Sig && !d.Bad && open
		}
		folder := ""
		if r != nil {
			d.Installed, d.Enabled, d.Lacks = true, r.Enabled, broken[d.FullName]
			if len(r.Files) > 0 {
				p := m.modFilePath(r, r.Files[0])
				folder = filepath.Dir(p)
				b, _ = os.ReadFile(p)
			}
		}
		if b == nil && d.DLL != "" {
			b, _ = os.ReadFile(d.DLL)
		}
		if b != nil {
			a := aboutDLL(b, m.isHK())
			d.Name, d.GUID, d.Version, d.Loads = a.Name, a.GUID, a.Version, a.Loads
			d.Missing = m.devMissing(a, folder, guids)
			d.Clash = m.devClash(l, a, guids)
		}
		out = append(out, d)
	}
	return out
}

func (m *Manager) pluginsDir() string {
	if m.isHK() {
		return hkModsDir(m.settings.GamePath)
	}
	return filepath.Join(m.settings.GamePath, "BepInEx", "plugins")
}

// pluginIDs gives the plugin id of each DLL that the loader will find ("" if it has none), by path.
func (m *Manager) pluginIDs() map[string]string {
	out := map[string]string{}
	root := m.pluginsDir()
	m.dev.mu.Lock()
	defer m.dev.mu.Unlock()
	next := map[string]string{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if m.isHK() && p == hkDisabledDir(m.settings.GamePath) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(p), ".dll") {
			return nil
		}
		k := p + "|" + fileSig(p)
		id, ok := m.dev.guid[k]
		if !ok && !m.isHK() {
			if b, err := os.ReadFile(p); err == nil {
				id = aboutDLL(b, false).GUID
			}
		}
		next[k], out[p] = id, id
		return nil
	})
	m.dev.guid = next
	return out
}

// devMissing lists the plugins and the assemblies that it needs and nobody has.
func (m *Manager) devMissing(a aboutMod, folder string, guids map[string]string) (out []devNeed) {
	have := m.othersDLLs("")
	ids := map[string]bool{}
	for p, id := range guids {
		have[strings.ToLower(filepath.Base(p))] = true
		ids[strings.ToLower(id)] = true
	}
	if folder != "" {
		l, _ := filepath.Glob(filepath.Join(folder, "*.dll"))
		for _, f := range l {
			have[strings.ToLower(filepath.Base(f))] = true
		}
	}
	ow := m.newOwnerIndex()
	for _, id := range a.Needs {
		if !ids[strings.ToLower(id)] {
			out = append(out, devNeed{id, ow.provider(id)})
		}
	}
	for _, r := range a.refs {
		low := strings.ToLower(r)
		if low == "mscorlib" || low == "netstandard" || strings.HasPrefix(low, "system") || have[low+".dll"] {
			continue
		}
		out = append(out, devNeed{r, ow.provider(r)})
	}
	return
}

// devClash finds another copy of the same mod: with two, the loader starts only one.
func (m *Manager) devClash(l devLink, a aboutMod, guids map[string]string) string {
	me := m.devName(l.ID)
	names := sortedMods(m.state.Mods)
	for _, k := range names {
		r := m.state.Mods[k]
		if k == me || !r.Enabled {
			continue
		}
		for _, f := range r.Files {
			if strings.EqualFold(path.Base(f), l.ID+".dll") || a.GUID != "" && guids[m.modFilePath(r, f)] == a.GUID {
				return k
			}
		}
	}
	return ""
}

func sortedMods(mods map[string]*ModRecord) []string {
	out := make([]string, 0, len(mods))
	for k := range mods {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------- its log

type devLine struct {
	Level string `json:"level"`
	Text  string `json:"text"`
	Count int    `json:"count"` // the same, several times in a row
}

type DevLog struct {
	Lines []devLine `json:"lines"`
	Path  string    `json:"path"`
	When  time.Time `json:"when"`
	Old   bool      `json:"old"` // from before the build that is in the game
}

// DevLog is the part of the log that is about a linked mod: what it writes, how it loads and its exceptions.
func (m *Manager) DevLog(id string) DevLog {
	m.mu.RLock()
	defer m.mu.RUnlock()
	main, p := m.ReadLog("bepinex", 60000)
	out := DevLog{Lines: []devLine{}, Path: p}
	l, ok := m.devLink(id)
	r := m.state.Mods[m.devName(l.ID)]
	if !ok || r == nil || len(r.Files) == 0 {
		return out
	}
	if fi, err := os.Stat(p); err == nil {
		out.When = fi.ModTime()
		out.Old = out.When.Before(l.Copied)
	}
	b, err := os.ReadFile(m.modFilePath(r, r.Files[0]))
	if err != nil {
		return out
	}
	a := aboutDLL(b, m.isHK())
	out.Lines = append(out.Lines, ownLines(main, a, m.isHK())...)
	// Unity's own log has the exceptions that the loader doesn't copy
	player, _ := m.ReadLog("player", 60000)
	known := map[string]bool{}
	for _, e := range out.Lines {
		if e.Level == "Error" {
			known[excKey(e.Text)] = true
		}
	}
	for _, e := range ownExceptions(player, a) {
		if !known[excKey(e.Text)] {
			out.Lines = append(out.Lines, e)
		}
	}
	if n := len(out.Lines); n > 1500 {
		out.Lines = out.Lines[n-1500:]
	}
	return out
}

// excKey is an exception's first lines, without what each log adds.
func excKey(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if mm := stackLine.FindStringSubmatch(l); mm != nil {
			return exceptionRe.FindString(s) + mm[1] + mm[2]
		}
	}
	return s
}

func (a aboutMod) mine(typ string) bool {
	root, _, dotted := strings.Cut(typ, ".")
	if !dotted {
		root, _, _ = strings.Cut(root, "+")
		root, _, _ = strings.Cut(root, "/")
		return a.types[root]
	}
	return a.spaces[root]
}

func (a aboutMod) inStack(lines []string) bool {
	for _, l := range lines {
		if mm := stackLine.FindStringSubmatch(l); mm != nil && a.mine(mm[1]) {
			return true
		}
	}
	return false
}

// addLine puts an entry at the end, or counts it if it is the last one again.
func addLine(out []devLine, level, text string) []devLine {
	text = strings.ToValidUTF8(strings.TrimRight(text, "\n \t"), "")
	if n := len(out); n > 0 && out[n-1].Text == text && out[n-1].Level == level {
		out[n-1].Count++
		return out
	}
	return append(out, devLine{level, text, 1})
}

func ownLines(text string, a aboutMod, hk bool) (out []devLine) {
	parse := parseBepLine
	if hk {
		parse, text = parseHKLine, joinHK(text)
	}
	named := func(msg string) bool {
		for n := range a.names {
			if a.Loads && len(n) > 3 && strings.Contains(msg, n) {
				return true
			}
		}
		return a.GUID != "" && strings.Contains(msg, a.GUID)
	}
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); {
		level, src, msg, ok := parse(lines[i])
		j := i + 1
		for ; j < len(lines); j++ {
			if _, _, _, next := parse(lines[j]); next {
				break
			}
		}
		block := lines[i:j]
		i = j
		if !ok {
			continue
		}
		loader := src == "BepInEx" || src == "API" || src == ""
		if a.names[src] || a.inStack(block[1:]) || loader && named(msg) && (!hk || level != "Info") {
			out = addLine(out, level, strings.Join(append([]string{msg}, block[1:]...), "\n"))
		}
	}
	return
}

// ownExceptions looks in Unity's log, which has no marks: an exception and its stack go up to an empty line.
func ownExceptions(text string, a aboutMod) (out []devLine) {
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		if !exceptionRe.MatchString(lines[i]) || stackLine.MatchString(lines[i]) {
			continue
		}
		j := i + 1
		for j < len(lines) && j < i+80 && strings.TrimSpace(lines[j]) != "" && !exceptionRe.MatchString(lines[j]) {
			j++
		}
		if a.inStack(lines[i+1 : j]) {
			out = addLine(out, "Error", strings.Join(lines[i:j], "\n"))
		}
		i = j - 1
	}
	return
}
