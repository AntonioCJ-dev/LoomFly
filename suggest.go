package main

import (
	"os"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// What the game has now instead of what a mod uses and isn't there (modcheck.go). Tried with mods of Silksong that
// broke and were mended: most of the times the same name is there with other parameters, or in the same class there
// is one that says nearly the same. When neither is so, nothing is proposed: a wrong hint costs more than none.

const (
	changeShape = "shape" // the same name, used in another way
	changeName  = "name"  // one that is alike
	changeGone  = "gone"
)

type gameChange struct {
	Name string   `json:"name"`          // Type.member, or Type
	Was  string   `json:"was,omitempty"` // as the mod uses it, if it says so
	Kind string   `json:"kind"`
	Now  []string `json:"now,omitempty"`
}

const (
	likeEnough = .75 // of its words, or
	likeTyped  = .62 // if it also gives the same kind of thing
	maxHints   = 3
)

// nameWords splits a member's name, without what compilers put before it.
func nameWords(s string) (w []string) {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "get_"), "set_")
	cur := ""
	cut := func() {
		if cur != "" {
			w, cur = append(w, strings.ToLower(cur)), ""
		}
	}
	var last rune
	for _, r := range s {
		if r == '_' {
			cut()
		} else {
			if unicode.IsUpper(r) && !unicode.IsUpper(last) || unicode.IsDigit(r) != unicode.IsDigit(last) {
				cut()
			}
			cur += string(r)
		}
		last = r
	}
	cut()
	return
}

// likeness goes from 0 to 1: the words that both names have. What only says how it is reached doesn't count.
func likeness(a, b []string) float64 {
	n := 0
	left := slices.Clone(b)
	for _, x := range a {
		if i := slices.Index(left, x); i >= 0 {
			left = slices.Delete(left, i, i+1)
			n++
		}
	}
	if n < len(b) && len(left) == 1 && (left[0] == "get" || left[0] == "set") {
		return float64(n) / float64(len(a))
	}
	return 2 * float64(n) / float64(len(a)+len(b))
}

func isField(sig string) bool { return strings.HasPrefix(sig, ":") }

// sigValue is a field's type or what a method gives back.
func sigValue(sig string) string {
	if isField(sig) {
		return sig[1:]
	}
	return sig[strings.LastIndex(sig, ")")+1:]
}

func reads(name string) bool  { return strings.HasPrefix(strings.ToLower(name), "get") }
func writes(name string) bool { return strings.HasPrefix(strings.ToLower(name), "set") }

var plainTypes = map[string]string{"i1": "sbyte", "u1": "byte", "i2": "short", "u2": "ushort", "i4": "int", "u4": "uint", "i8": "long", "u8": "ulong", "r4": "float", "r8": "double"}

// readable writes a type without its namespaces, as one would in C#.
func readable(typ string) string {
	var b strings.Builder
	word := func(w string) {
		if v, ok := plainTypes[w]; ok {
			w = v
		} else if strings.HasPrefix(w, "!") { // of the class or of the method
			w = "T" + strings.TrimLeft(w, "!0")
		}
		b.WriteString(w[strings.LastIndexAny(w, "./")+1:])
	}
	from := 0
	for i, r := range typ {
		if strings.ContainsRune("<>,()[]&* ", r) {
			word(typ[from:i])
			b.WriteRune(r)
			from = i + len(string(r))
		}
	}
	word(typ[from:])
	s := b.String()
	for i := strings.IndexByte(s, '`'); i >= 0; i = strings.IndexByte(s, '`') { // List`1<int>
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		s = s[:i] + s[j:]
	}
	return strings.ReplaceAll(s, ",", ", ")
}

func showMember(name, sig string) string {
	if isField(sig) {
		return readable(sig[1:]) + " " + name
	}
	if sig == "" {
		return name
	}
	open, end := strings.Index(sig, "("), strings.LastIndex(sig, ")")
	if open < 0 || end < open {
		return name
	}
	pre := ""
	if strings.HasPrefix(sig, "static ") {
		pre = "static "
	}
	if args := sig[open+1 : end]; strings.HasPrefix(name, "get_") && args == "" {
		return pre + readable(sig[end+1:]) + " " + name[4:] + " { get; }"
	} else if strings.HasPrefix(name, "set_") && !strings.Contains(args, ",") {
		return pre + readable(args) + " " + name[4:] + " { set; }"
	}
	return pre + readable(sig[end+1:]) + " " + name + readable(sig[open:end+1])
}

type goneMember struct{ typ, name, sig string } // sig is empty for the target of a patch

// changes tells, for each thing that the mod uses and the game doesn't have, what there is now.
func (g *gameTypes) changes(dll []byte) (out []gameChange) {
	defer func() { _ = recover() }()
	c, err := openCLR(dll)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	show := func(n string) string { return strings.ReplaceAll(n, "/", ".") }
	add := func(x gameChange) {
		if k := x.Name + "|" + x.Was; !seen[k] {
			seen[k] = true
			out = append(out, x)
		}
	}
	for i := 1; i <= c.rows[tTypeRef]; i++ {
		if a, n := c.typeRef(i); g.asms[a] && g.types[n] == nil && c.uses(i) {
			x := gameChange{Name: show(n), Kind: changeGone}
			short := func(n string) string { return n[strings.LastIndexAny(n, "./")+1:] }
			for k := range g.types {
				if short(k) == short(n) { // moved to another namespace or class
					x.Kind, x.Now = changeName, append(x.Now, show(k))
				}
			}
			sort.Strings(x.Now)
			if len(x.Now) > maxHints {
				x.Kind, x.Now = changeGone, nil
			}
			add(x)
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
		if name, sig := c.str(r[1]), c.sig(r[2]); !g.has(n, name, sig, isField(sig)) {
			add(g.instead(goneMember{n, name, sig}))
		}
	}
	for _, p := range c.patches() {
		if g.types[p.typ] != nil && p.method != "" && !g.has(p.typ, p.method, "", false) {
			add(g.instead(goneMember{p.typ, p.method, ""}))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (g *gameTypes) instead(x goneMember) gameChange {
	out := gameChange{Name: strings.ReplaceAll(x.typ, "/", ".") + "." + strings.TrimPrefix(strings.TrimPrefix(x.name, "get_"), "set_"), Kind: changeGone}
	if x.sig != "" {
		out.Was = showMember(x.name, x.sig)
	}
	type option struct {
		text  string
		score float64
		rank  int
	}
	var same, alike []option
	words, value := nameWords(x.name), ""
	if x.sig != "" {
		value = sigValue(x.sig)
	}
	for typ, n := x.typ, 0; g.types[typ] != nil && n < 40; typ, n = g.types[typ].base, n+1 { // also what it inherits
		t := g.types[typ]
		look := func(name, sig string) {
			o := option{text: showMember(name, sig)}
			if how := t.hidden[name+sig]; how != "" {
				o.rank, o.text = 1, how+" "+o.text
			}
			if name == x.name {
				if isField(sig) != isField(x.sig) {
					o.rank++
				}
				same = append(same, o)
				return
			}
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "<") || n > 0 || strings.HasPrefix(x.name, "set_") && reads(name) || strings.HasPrefix(x.name, "get_") && writes(name) {
				return
			}
			o.score = likeness(words, nameWords(name))
			typed := value != "" && value != "void" && sigValue(sig) == value
			if o.score < likeTyped || o.score < likeEnough && !typed {
				return
			}
			if typed {
				o.score += .2
			}
			alike = append(alike, o)
		}
		if x.sig != "" { // a patch is always of a method
			for name, sig := range t.fields {
				look(name, sig)
			}
		}
		for name, l := range t.methods {
			for _, sig := range l {
				look(name, sig)
			}
		}
	}
	l := same
	if out.Kind = changeShape; len(l) == 0 {
		l, out.Kind = alike, changeName
	}
	if len(l) == 0 {
		out.Kind = changeGone
		return out
	}
	sort.Slice(l, func(i, j int) bool {
		if l[i].rank != l[j].rank {
			return l[i].rank < l[j].rank
		}
		if l[i].score != l[j].score {
			return l[i].score > l[j].score
		}
		return l[i].text < l[j].text
	})
	for _, o := range l[:min(len(l), maxHints)] {
		if !slices.Contains(out.Now, o.text) {
			out.Now = append(out.Now, o.text)
		}
	}
	return out
}

// DevChanges looks at the last build of a linked mod, even if it still hasn't been copied to the game.
func (m *Manager) DevChanges(id string) ([]gameChange, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	l, ok := m.devLink(id)
	if !ok {
		return nil, m.Lerr(nil, "devNoBuild")
	}
	dll, err := findBuild(l.Path)
	if err != nil {
		return nil, m.Lerr(nil, "devNoBuild")
	}
	b, err := os.ReadFile(dll)
	if err != nil {
		return nil, err
	}
	managed, main, _ := m.gameCode()
	if managed == "" {
		return nil, m.Lerr(nil, "devNoGameCode")
	}
	g := m.knownTypes(managed, main)
	if g == nil {
		return nil, m.Lerr(nil, "devNoGameCode")
	}
	return append([]gameChange{}, g.changes(b)...), nil
}
