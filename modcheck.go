package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// checkVersion changes with the way mods are looked at, so that what was found before is looked at again.
const checkVersion = "3"

// Does a mod ask the game for something that the installed version doesn't have? A mod made for another version of
// the game usually does: it calls a method that has been renamed, or changes one that is gone.

type gameType struct {
	base, baseAsm string
	fields        map[string]string
	methods       map[string][]string
	hidden        map[string]string // how they are kept from mods, by name and signature
}

type gameTypes struct {
	asms    map[string]bool // the game's own: what mods are checked against
	types   map[string]*gameType
	managed string
	tried   map[string]bool // other assemblies, read when something inherits from them
}

func (g *gameTypes) add(c *clr) {
	next := func(t, i, col, table int) int { // rows of a list go up to where the next one begins
		if i < c.rows[t] {
			return c.row(t, i+1)[col]
		}
		return c.rows[table] + 1
	}
	for i := 1; i <= c.rows[tTypeDef]; i++ {
		r := c.row(tTypeDef, i)
		t := &gameType{fields: map[string]string{}, methods: map[string][]string{}, hidden: map[string]string{}}
		access := [8]string{"private", "private", "internal", "internal", "protected", "protected"}
		if r[3]>>2 != 0 {
			t.baseAsm, t.base = c.typeOf(r[3])
		}
		for f, end := r[4], next(tTypeDef, i, 4, tField); f < end; f++ {
			x := c.row(tField, f)
			n, sig := c.str(x[1]), c.sig(x[2])
			if t.fields[n] = sig; access[x[0]&7] != "" {
				t.hidden[n+sig] = access[x[0]&7]
			}
		}
		for f, end := r[5], next(tTypeDef, i, 5, tMethod); f < end; f++ {
			x := c.row(tMethod, f)
			n := c.str(x[3])
			sig := c.sig(x[4])
			if t.methods[n] = append(t.methods[n], sig); access[x[2]&7] != "" {
				t.hidden[n+sig] = access[x[2]&7]
			}
		}
		if n := c.typeNames[i]; g.types[n] == nil {
			g.types[n] = t
		}
	}
}

// load reads an assembly that isn't the game's own, such as Unity's.
func (g *gameTypes) load(asm string) {
	if g.tried[asm] || asm == "" || asm != filepath.Base(asm) {
		return
	}
	g.tried[asm] = true
	if b, err := os.ReadFile(filepath.Join(g.managed, asm+".dll")); err == nil {
		if c, err := openCLR(b); err == nil {
			func() {
				defer func() { _ = recover() }()
				g.add(c)
			}()
		}
	}
}

// has looks for a member in a type and in what it inherits. If part of that isn't there to be read, there is no
// telling, so it says yes.
func (g *gameTypes) has(typ, name, sig string, field bool) bool {
	for n := 0; n < 40; n++ {
		t := g.types[typ]
		if t == nil {
			return true
		}
		if field {
			if s, ok := t.fields[name]; ok && (sig == "" || s == sig) {
				return true
			}
		} else {
			for _, s := range t.methods[name] {
				if sig == "" || s == sig {
					return true
				}
			}
		}
		if t.base == "" {
			return false
		}
		if typ = t.base; typ == "System.Object" || typ == "System.ValueType" || typ == "System.Enum" {
			return false
		}
		if g.types[typ] == nil {
			g.load(t.baseAsm)
		}
	}
	return true
}

// missing lists what a mod uses that isn't in the game.
func (g *gameTypes) missing(c *clr) (out []string) {
	seen := map[string]bool{}
	say := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	show := func(n string) string { return strings.ReplaceAll(n, "/", ".") }
	for i := 1; i <= c.rows[tTypeRef]; i++ {
		if a, n := c.typeRef(i); g.asms[a] && g.types[n] == nil && c.uses(i) {
			say(show(n))
		}
	}
	for i := 1; i <= c.rows[tMemberRef]; i++ {
		r := c.row(tMemberRef, i)
		a, n := "", ""
		switch t, x := coded("MRP", r[0]); t {
		case tTypeRef:
			a, n = c.typeRef(x)
		case tTypeSpec:
			a, n = c.typeSpec(x)
		}
		if !g.asms[a] || g.types[n] == nil {
			continue
		}
		name, sig := c.str(r[1]), c.sig(r[2])
		if !g.has(n, name, sig, sig[0] == ':') {
			say(show(n) + "." + name)
		}
	}
	for _, p := range c.patches() {
		if g.types[p.typ] != nil && p.method != "" && !g.has(p.typ, p.method, "", false) {
			say(show(p.typ) + "." + p.method)
		}
	}
	sort.Strings(out)
	return out
}

type patch struct{ typ, method string }

// patches are the methods of the game that the mod changes with [HarmonyPatch(typeof(Type), "Method")]. The
// attributes of a class and those of its methods add up.
func (c *clr) patches() []patch {
	type got struct {
		typ, method string
		kind        int
	}
	on := map[int]*got{} // by HasCustomAttribute
	for i := 1; i <= c.rows[tCustomAttribute]; i++ {
		r := c.row(tCustomAttribute, i)
		t, x := coded("CAT", r[1])
		if t != tMemberRef {
			continue
		}
		mr := c.row(tMemberRef, x)
		if t, x := coded("MRP", mr[0]); t != tTypeRef {
			continue
		} else if _, n := c.typeRef(x); n != "HarmonyLib.HarmonyPatch" {
			continue
		}
		g := on[r[0]]
		if g == nil {
			g = &got{}
			on[r[0]] = g
		}
		sig := c.sig(mr[2])
		args := strings.Split(sig[strings.Index(sig, "(")+1:strings.LastIndex(sig, ")")], ",")
		v := c.bytes(r[2])
		if len(v) < 2 {
			continue
		}
		v = v[2:]
	read:
		for _, a := range args {
			switch a {
			case "System.Type", "string":
				if v[0] == 0xff {
					v = v[1:]
					continue
				}
				n, rest := clrLen(v)
				s := string(rest[:n])
				v = rest[n:]
				if a == "string" {
					g.method = s
				} else {
					s, _, _ = strings.Cut(s, ",")
					g.typ = strings.ReplaceAll(s, "+", "/")
				}
			case "HarmonyLib.MethodType":
				g.kind = int(int32(binary.LittleEndian.Uint32(v)))
				v = v[4:]
			default: // argument types: they come last
				break read
			}
		}
	}
	out := []patch{}
	name := func(g got) string {
		switch {
		case g.kind == 0:
			return g.method
		case g.method == "" || g.kind > 2:
			return "" // constructors, enumerators…
		case g.kind == 1:
			return "get_" + g.method
		}
		return "set_" + g.method
	}
	used := map[int]bool{}
	for i := 1; i <= c.rows[tTypeDef]; i++ {
		class := on[i<<5|3]
		r := c.row(tTypeDef, i)
		end := c.rows[tMethod] + 1
		if i < c.rows[tTypeDef] {
			end = c.row(tTypeDef, i+1)[5]
		}
		any := false
		for f := r[5]; f < end; f++ {
			m := on[f<<5]
			if m == nil {
				continue
			}
			used[f] = true
			any = true
			both := *m
			if class != nil {
				if both.typ == "" {
					both.typ = class.typ
				}
				if both.method == "" {
					both.method, both.kind = class.method, max(both.kind, class.kind)
				}
			}
			out = append(out, patch{both.typ, name(both)})
		}
		if class != nil && !any {
			out = append(out, patch{class.typ, name(*class)})
		}
	}
	return out
}

// readGameTypes reads the game's own assemblies. main is the file to read as Assembly-CSharp.dll, if it is another.
func readGameTypes(managed, main string) *gameTypes {
	g := &gameTypes{asms: map[string]bool{}, types: map[string]*gameType{}, managed: managed, tried: map[string]bool{}}
	if main == "" {
		main = filepath.Join(managed, "Assembly-CSharp.dll")
	}
	files := []string{main}
	for _, pat := range []string{"Assembly-CSharp-firstpass.dll", "PlayMaker.dll", "TeamCherry.*.dll", "MMHOOK_*.dll"} {
		l, _ := filepath.Glob(filepath.Join(managed, pat))
		files = append(files, l...)
	}
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil {
			if c, err := openCLR(b); err == nil {
				g.tryAdd(c)
			}
		}
	}
	return g
}

func (g *gameTypes) tryAdd(c *clr) {
	defer func() { _ = recover() }() // damaged: what could be read is kept, but it doesn't count as known
	g.add(c)
	g.asms[c.name] = true
}

// check looks at the assemblies of a mod. read is false if none could be read.
func (g *gameTypes) check(files [][]byte) (missing []string, read bool) {
	all := map[string]bool{}
	for _, b := range files {
		func() {
			defer func() { _ = recover() }()
			if c, err := openCLR(b); err == nil {
				for _, s := range g.missing(c) {
					all[s] = true
				}
				read = true
			}
		}()
	}
	return sortedKeys(all), read
}

// ---------------------------------------------------------------- the installed mods

type checkCache struct {
	Game string                `json:"game"`
	Mods map[string]checkedMod `json:"mods"`
}

type checkedMod struct {
	Sig     string   `json:"sig"`
	Read    bool     `json:"read,omitempty"`
	Missing []string `json:"missing,omitempty"`
}

func fileSig(p string) string {
	info, err := os.Stat(p)
	if err != nil {
		return "-"
	}
	return strconv.FormatInt(info.Size(), 36) + "." + strconv.FormatInt(info.ModTime().UnixNano(), 36)
}

// BrokenMods tells what each installed mod uses that the installed game doesn't have. It reads the files again only
// when they, or the game, change.
func (m *Manager) BrokenMods() map[string][]string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.brokenMods()
}

// CheckedMods are those that could be read, and use nothing that the game lacks.
func (m *Manager) CheckedMods() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, fine := m.lookAtMods()
	sort.Strings(fine)
	return fine
}

func (m *Manager) brokenMods() map[string][]string {
	broken, _ := m.lookAtMods()
	return broken
}

// gameCode is where the game's code is, the file with what mods see of it, and a mark that changes with them.
// managed is empty if there is nothing to compare with.
func (m *Manager) gameCode() (managed, main, sig string) {
	id, g := m.activeGameID(), m.settings.GamePath
	managed = managedDir(id, g)
	if managed == "" || m.state.Loader == nil && !m.isHK() && !dirExists(filepath.Join(g, "BepInEx")) {
		return "", "", ""
	}
	main = filepath.Join(managed, "Assembly-CSharp.dll")
	if m.isHK() && fileExists(m.hkModdedBackupPath()) {
		main = m.hkModdedBackupPath() // the one that mods see
	}
	sig = checkVersion + "|" + fileSig(main)
	for _, f := range []string{"PlayMaker.dll", "MMHOOK_Assembly-CSharp.dll"} {
		sig += "|" + fileSig(filepath.Join(managed, f))
	}
	return managed, main, sig
}

// knownTypes is nil without the game's code, or without the Modding API in it: everything would seem to be missing.
func (m *Manager) knownTypes(managed, main string) *gameTypes {
	g := readGameTypes(managed, main)
	if !g.asms["Assembly-CSharp"] || m.isHK() && g.types["Modding.ModHooks"] == nil {
		return nil
	}
	return g
}

func (m *Manager) lookAtMods() (out map[string][]string, fine []string) {
	out, fine = map[string][]string{}, []string{}
	managed, main, game := m.gameCode()
	if managed == "" {
		return out, fine
	}
	m.checkMu.Lock()
	defer m.checkMu.Unlock()
	file := filepath.Join(m.dataDir, "modcheck", m.activeGameID()+".json")
	c := checkCache{}
	readJSON(file, &c)
	if c.Game != game || c.Mods == nil {
		c = checkCache{Game: game, Mods: map[string]checkedMod{}}
	}
	var types *gameTypes
	changed := false
	next := map[string]checkedMod{}
	for k, r := range m.state.Mods {
		dlls, sig := []string{}, ""
		for _, f := range r.Files {
			if strings.HasSuffix(strings.ToLower(f), ".dll") {
				p := m.modFilePath(r, f)
				dlls = append(dlls, p)
				sig += filepath.Base(p) + fileSig(p) + ";"
			}
		}
		done, ok := c.Mods[k]
		if !ok || done.Sig != sig {
			if types == nil {
				if types = m.knownTypes(managed, main); types == nil {
					return map[string][]string{}, []string{}
				}
			}
			files := [][]byte{}
			for _, p := range dlls {
				if info, err := os.Stat(p); err == nil && info.Size() <= 64<<20 {
					if b, err := os.ReadFile(p); err == nil {
						files = append(files, b)
					}
				}
			}
			missing, read := types.check(files)
			done, changed = checkedMod{Sig: sig, Read: read, Missing: missing}, true
		}
		next[k] = done
		if len(done.Missing) > 0 {
			out[k] = done.Missing
		} else if done.Read {
			fine = append(fine, k)
		}
	}
	if changed || len(next) != len(c.Mods) {
		c.Mods = next
		_ = os.MkdirAll(filepath.Dir(file), 0o755)
		_ = writeJSON(file, c)
	}
	return out, fine
}
