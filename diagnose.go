package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Reading the logs for the user: which mods failed in the last run, and why.

const (
	issueMissing   = "missing"   // didn't load: needs something that isn't there
	issueLoad      = "load"      // didn't load for another reason
	issueException = "exception" // broke while the game was running
	issueError     = "error"     // wrote an error itself
)

type Issue struct {
	Kind     string `json:"kind"`
	FullName string `json:"fullName"` // installed mod responsible, "" if unknown
	Name     string `json:"name"`     // the mod's name, or what the log calls it
	Needs    string `json:"needs,omitempty"`
	NeedsMod string `json:"needsMod,omitempty"` // package that provides it, installed or in the catalog
	Count    int    `json:"count"`
	Sample   string `json:"sample"`
}

type Diagnosis struct {
	Issues []Issue   `json:"issues"`
	When   time.Time `json:"when"` // when the log was written
	Empty  bool      `json:"empty"`
	Stale  bool      `json:"stale"` // mods changed since then
}

var (
	bepLine      = regexp.MustCompile(`^\[(Fatal|Error|Warning|Message|Info|Debug)\s*:\s*(.+?)\]\s?(.*)$`)
	bepLoading   = regexp.MustCompile(`^Loading \[(.+?) (\d[\w.\-+]*)\]`)
	bepMissing   = regexp.MustCompile(`Could not load \[(.+?)(?: \d[\w.\-+]*)?\] because it (?:has missing dependencies|is incompatible with): (.+)`)
	bepLoadErr   = regexp.MustCompile(`Error loading \[(.+?)(?: \d[\w.\-+]*)?\]\s*:?\s*(.*)`)
	hkLine       = regexp.MustCompile(`^(?:\[[\d:.\s/APMapm-]+\]:?)?\[(ERROR|WARN|INFO|DEBUG|FINE)\]:?\s?(?:\[([^\]]+)\])?\s*-?\s?(.*)$`)
	hkLoadErr    = regexp.MustCompile(`(?i)\b(?:fail|error|couldn.t|unable|cannot)\w*\b.*?\b(?:load|initiali[sz]|instantiat|construct)\w*\s*(.*)$`)
	hkException  = regexp.MustCompile(`^[\w.]+Exception\b`)
	exceptionRe  = regexp.MustCompile(`\b([A-Z]\w*Exception)\b`)
	stackLine    = regexp.MustCompile(`^\s*(?:at )?(?:\(wrapper [^)]*\)\s*)?([A-Za-z_][\w.+<>` + "`" + `/]*)[.:]([\w.<>|]+)\s*\(`)
	missingAsmRe = regexp.MustCompile(`Could not load file or assembly '([^,']+)`)
)

// Namespaces that belong to the game, Unity and the loaders: never a mod's fault by themselves.
var frameworkNS = map[string]bool{
	"system": true, "unityengine": true, "unity": true, "mono": true, "monomod": true, "bepinex": true, "harmonylib": true, "harmony": true,
	"hutonggames": true, "tmpro": true, "tmproold": true, "globalenums": true, "teamcherry": true, "modding": true, "mscorlib": true,
	"microsoft": true, "newtonsoft": true, "steamworks": true, "incontrol": true, "on": true, "il": true, "language": true, "galaxy": true, "dmd": true,
}

func (m *Manager) Diagnose() Diagnosis {
	m.mu.RLock()
	defer m.mu.RUnlock()
	main, mainPath := m.ReadLog("bepinex", 60000)
	player, _ := m.ReadLog("player", 60000)
	d := Diagnosis{Issues: []Issue{}, Empty: main == "" && player == ""}
	if fi, err := os.Stat(mainPath); err == nil {
		d.When = fi.ModTime()
		for _, r := range m.state.Mods {
			if r.InstalledAt.After(d.When) {
				d.Stale = true
			}
		}
	}
	ow := m.newOwnerIndex()
	found := map[string]*Issue{}
	order := []string{}
	report := func(kind, token, needs, sample string, r *ModRecord) {
		is := Issue{Kind: kind, Name: token, Needs: needs, Sample: strings.TrimSpace(sample)}
		if needs != "" {
			is.NeedsMod = ow.provider(needs)
		}
		if r != nil {
			is.FullName, is.Name = r.FullName, r.Name
		}
		key := kind + "|" + is.FullName + "|" + is.Name
		if is.FullName != "" && (kind == issueException || kind == issueError) {
			key = "run|" + is.FullName // one entry per mod for whatever happened while playing
		}
		if f := found[key]; f != nil {
			f.Count++
			if kind == issueException {
				f.Kind = kind
			}
			return
		}
		is.Count = 1
		if len(is.Sample) > 400 {
			is.Sample = is.Sample[:400] + "…"
		}
		is.Sample = strings.ToValidUTF8(is.Sample, "")
		found[key] = &is
		order = append(order, key)
	}
	scan := func(text string, parse func(line string) (level, src, msg string, ok bool)) {
		lines := strings.Split(text, "\n")
		for i := 0; i < len(lines); i++ {
			level, src, msg, ok := parse(lines[i])
			if !ok {
				if !exceptionRe.MatchString(lines[i]) {
					continue
				}
				level, msg = "Error", lines[i] // Player.log has no prefixes
			}
			if level != "Error" && level != "Fatal" {
				if mm := bepMissing.FindStringSubmatch(msg); mm != nil {
					report(issueMissing, mm[1], cleanNeeds(mm[2]), msg, ow.byName(mm[1]))
				}
				continue
			}
			// the stack trace that follows, up to the next log entry
			j := i + 1
			for ; j < len(lines) && j < i+60; j++ {
				if _, _, _, next := parse(lines[j]); next {
					break
				}
				if strings.TrimSpace(lines[j]) == "" && !ok {
					break
				}
			}
			block := lines[i:j]
			i = j - 1
			full := strings.Join(block, "\n")
			switch {
			case bepMissing.MatchString(msg):
				mm := bepMissing.FindStringSubmatch(msg)
				report(issueMissing, mm[1], cleanNeeds(mm[2]), msg, ow.byName(mm[1]))
				continue
			case bepLoadErr.MatchString(msg):
				mm := bepLoadErr.FindStringSubmatch(msg)
				kind, needs := issueLoad, ""
				if a := missingAsmRe.FindStringSubmatch(full); a != nil {
					kind, needs = issueMissing, a[1]
				}
				report(kind, mm[1], needs, full, ow.byName(mm[1]))
				continue
			}
			var r *ModRecord
			if m.isHK() {
				if mm := hkLoadErr.FindStringSubmatch(msg); mm != nil {
					if r = ow.named(mm[1]); r != nil {
						kind, needs := issueLoad, ""
						if a := missingAsmRe.FindStringSubmatch(full); a != nil {
							kind, needs = issueMissing, a[1]
						}
						report(kind, r.Name, needs, full, r)
						continue
					}
				}
			}
			isExc := exceptionRe.MatchString(full)
			if r = ow.byStack(block[1:]); r == nil {
				r = ow.byName(src)
			}
			kind := issueError
			if isExc {
				kind = issueException
			}
			if r != nil {
				report(kind, src, "", full, r)
			}
		}
	}
	if m.isHK() {
		scan(joinHK(main), parseHKLine)
		scan(player, parseHKLine)
	} else {
		scan(main, parseBepLine)
		switch {
		case len(found) == 0:
			scan(player, parseBepLine)
		case !unityInBep.MatchString(main): // BepInEx copies Unity's errors only when told to, and sometimes it can't
			scan(player, func(l string) (string, string, string, bool) {
				_, _, _, ok := parseBepLine(l) // what the loader wrote there has been read already
				return "Info", "", "", ok
			})
		}
	}
	rank := map[string]int{issueMissing: 0, issueLoad: 1, issueException: 2, issueError: 3}
	for _, k := range order {
		d.Issues = append(d.Issues, *found[k])
	}
	sort.SliceStable(d.Issues, func(i, j int) bool {
		a, b := d.Issues[i], d.Issues[j]
		if rank[a.Kind] != rank[b.Kind] {
			return rank[a.Kind] < rank[b.Kind]
		}
		return a.Count > b.Count
	})
	return d
}

var unityInBep = regexp.MustCompile(`(?m)^\[\w+\s*:\s*Unity Log\]`)

func parseBepLine(l string) (level, src, msg string, ok bool) {
	if mm := bepLine.FindStringSubmatch(l); mm != nil {
		return mm[1], strings.TrimSpace(mm[2]), mm[3], true
	}
	return "", "", "", false
}

func parseHKLine(l string) (level, src, msg string, ok bool) {
	if mm := hkLine.FindStringSubmatch(l); mm != nil {
		return map[string]string{"ERROR": "Error", "WARN": "Warning", "INFO": "Info", "DEBUG": "Debug", "FINE": "Debug"}[mm[1]], mm[2], mm[3], true
	}
	return "", "", "", false
}

// joinHK puts back together what the Modding API splits: it marks every line of an exception as an entry of its own.
func joinHK(text string) string {
	lines := strings.Split(text, "\n")
	level, src := "", ""
	for i, l := range lines {
		lv, sr, msg, ok := parseHKLine(l)
		if !ok {
			continue
		}
		if lv == "Error" && level == lv && src == sr && (strings.HasPrefix(strings.TrimSpace(msg), "at ") && stackLine.MatchString(msg) || hkException.MatchString(msg)) {
			lines[i] = msg
			continue
		}
		level, src = lv, sr
	}
	return strings.Join(lines, "\n")
}

func cleanNeeds(s string) string {
	s = strings.TrimSpace(s)
	return regexp.MustCompile(`\s*\(v?[\d.]+ or newer\)`).ReplaceAllString(s, "")
}

// ownerIndex answers "whose is this name?" for names that appear in logs.
type ownerIndex struct {
	m        *Manager
	names    map[string][]*ModRecord
	dlls     map[*ModRecord][][]byte
	dllsGame [][]byte
	cache    map[string]*ModRecord
}

func (m *Manager) newOwnerIndex() *ownerIndex {
	o := &ownerIndex{m: m, names: map[string][]*ModRecord{}, cache: map[string]*ModRecord{}}
	for _, r := range m.state.Mods {
		seen := map[string]bool{}
		add := func(n string) {
			if k := plainName(n); k != "" && !seen[k] {
				seen[k] = true
				o.names[k] = append(o.names[k], r)
			}
		}
		add(r.Name)
		add(r.FullName)
		for _, f := range r.Files {
			if strings.EqualFold(filepath.Ext(f), ".dll") {
				add(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)))
			}
		}
	}
	return o
}

func (o *ownerIndex) load() {
	if o.dlls != nil {
		return
	}
	o.dlls = map[*ModRecord][][]byte{}
	for _, r := range o.m.state.Mods {
		for _, f := range r.Files {
			if !strings.EqualFold(filepath.Ext(f), ".dll") {
				continue
			}
			p := o.m.modFilePath(r, f)
			if fi, err := os.Stat(p); err == nil && fi.Size() < 24<<20 {
				if b, err := os.ReadFile(p); err == nil {
					o.dlls[r] = append(o.dlls[r], b)
				}
			}
		}
	}
}

func (o *ownerIndex) byName(n string) *ModRecord {
	k := plainName(n)
	if k == "" || frameworkNS[k] || k == "unitylog" || k == "api" || k == "preloader" {
		return nil
	}
	if r, ok := o.cache["n:"+k]; ok {
		return r
	}
	var r *ModRecord
	if c := o.names[k]; len(c) == 1 {
		r = c[0]
	} else if len(n) >= 4 {
		r = o.containing([]byte(n)) // a plugin's display name or id is stored inside its DLL
	}
	o.cache["n:"+k] = r
	return r
}

// named returns the first mod called like one of the words of a message.
func (o *ownerIndex) named(msg string) *ModRecord {
	for _, w := range strings.FieldsFunc(msg, func(r rune) bool { return strings.ContainsRune(" '\"[](){}:,;=", r) }) {
		if k := plainName(w); len(k) > 2 && !frameworkNS[k] {
			if c := o.names[k]; len(c) == 1 {
				return c[0]
			}
		}
	}
	return nil
}

// provider finds which package offers a plugin id ("org.author.thing") or library a mod asked for.
func (o *ownerIndex) provider(needs string) string {
	id, _, _ := strings.Cut(needs, ",") // the first of the list is enough to act on
	id = strings.TrimSpace(id)
	last := id[strings.LastIndex(id, ".")+1:]
	for _, n := range []string{id, last} {
		if c := o.names[plainName(n)]; plainName(n) != "" && len(c) == 1 {
			return c[0].FullName
		}
	}
	hit := ""
	for _, p := range o.m.cat.All() {
		if k := plainName(p.Name); k != "" && !p.IsDeprecated && (k == plainName(id) || k == plainName(last)) {
			if hit != "" {
				return ""
			}
			hit = p.FullName
		}
	}
	return hit
}

// containing finds the only mod whose DLLs hold this text, as metadata names or as UTF-16 strings.
func (o *ownerIndex) containing(s []byte) *ModRecord {
	o.load()
	var hit *ModRecord
	for r, list := range o.dlls {
		for _, b := range list {
			if bytes.Contains(b, s) {
				if hit != nil && hit != r {
					return nil // several mention it: can't tell
				}
				hit = r
				break
			}
		}
	}
	return hit
}

// byStack walks a stack trace from the top and returns the first mod in it.
func (o *ownerIndex) byStack(lines []string) *ModRecord {
	for _, l := range lines {
		mm := stackLine.FindStringSubmatch(l)
		if mm == nil {
			continue
		}
		typ := mm[1]
		root, rest, dotted := strings.Cut(typ, ".")
		if frameworkNS[strings.ToLower(root)] {
			continue
		}
		if !dotted {
			if c := o.names[plainName(root)]; len(c) == 1 {
				return c[0]
			}
			// no namespace: the game's own classes look the same, so the class must be inside exactly one mod
			if r := o.byType("", root); r != nil {
				return r
			}
			continue
		}
		if c := o.names[plainName(root)]; len(c) == 1 {
			return c[0]
		}
		ns, class := root, rest
		if i := strings.LastIndex(typ, "."); i > 0 {
			ns, class = typ[:i], typ[i+1:]
		}
		if r := o.byType(ns, class); r != nil {
			return r
		}
	}
	return nil
}

// byType looks a type up in the DLLs' metadata, where names are zero-terminated.
func (o *ownerIndex) byType(ns, class string) *ModRecord {
	if i := strings.IndexAny(class, "+/<>`"); i >= 0 {
		class = class[:i]
	}
	if class == "" {
		return nil
	}
	key := "t:" + ns + "." + class
	if r, ok := o.cache[key]; ok {
		return r
	}
	o.load()
	z := func(s string) []byte { return append(append([]byte{0}, s...), 0) }
	var hits []*ModRecord
	for r, list := range o.dlls {
		for _, b := range list {
			if ns != "" && !bytes.Contains(b, z(ns)) || !bytes.Contains(b, z(class)) {
				continue
			}
			hits = append(hits, r)
			break
		}
	}
	var r *ModRecord
	if len(hits) == 1 {
		r = hits[0]
	}
	if ns == "" && r != nil && o.gameHas(class) {
		r = nil // the mod only refers to a class of the game
	}
	o.cache[key] = r
	return r
}

func (o *ownerIndex) gameHas(class string) bool {
	k := "g:"
	if o.m.state.GamePath == "" {
		return true
	}
	if _, ok := o.cache[k]; !ok {
		o.cache[k] = nil
		dir := managedDir(o.m.activeGameID(), o.m.settings.GamePath)
		for _, f := range []string{"Assembly-CSharp.dll", "Assembly-CSharp-firstpass.dll", "PlayMaker.dll"} {
			if b, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
				o.dllsGame = append(o.dllsGame, b)
			}
		}
	}
	if len(o.dllsGame) == 0 {
		return true // can't tell: better to say nothing than to blame the wrong mod
	}
	for _, b := range o.dllsGame {
		if bytes.Contains(b, append(append([]byte{0}, class...), 0)) {
			return true
		}
	}
	return false
}
