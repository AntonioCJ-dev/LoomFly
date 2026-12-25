package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The keys each mod listens to, read from the mods' own settings files.

type KeyBind struct {
	File     string   `json:"file"`
	Section  string   `json:"section"`
	Name     string   `json:"name"`
	Desc     string   `json:"desc,omitempty"`
	Keys     []string `json:"keys"` // Unity's names; the main key first. Empty: not assigned
	Shortcut bool     `json:"shortcut"`
	Mod      string   `json:"mod"`
	FullName string   `json:"fullName,omitempty"`
	Edit     bool     `json:"edit"`
	Clash    []string `json:"clash,omitempty"` // other mods that use the same
}

var (
	cfgPluginRe  = regexp.MustCompile(`(?m)^## Settings file was created by plugin (.+?) v\d\S*\s*$`)
	cfgGUIDRe    = regexp.MustCompile(`(?m)^## Plugin GUID: (\S+)\s*$`)
	cfgSectionRe = regexp.MustCompile(`^\[(.+)\]$`)
	cfgEntryRe   = regexp.MustCompile(`^(\s*)([^=#]+?)\s*=\s?(.*)$`)
	keySplitRe   = regexp.MustCompile(`[ +,;|]+`)
	keyHintRe    = regexp.MustCompile(`(?i)key|bind|shortcut`)
)

// Unity's KeyCode: the names mods write, and the numbers some write instead.
var keyCodes = func() map[string]int {
	k := map[string]int{"None": 0, "Backspace": 8, "Tab": 9, "Clear": 12, "Return": 13, "Pause": 19, "Escape": 27, "Space": 32,
		"Exclaim": 33, "DoubleQuote": 34, "Hash": 35, "Dollar": 36, "Percent": 37, "Ampersand": 38, "Quote": 39, "LeftParen": 40, "RightParen": 41, "Asterisk": 42, "Plus": 43, "Comma": 44, "Minus": 45, "Period": 46, "Slash": 47,
		"Colon": 58, "Semicolon": 59, "Less": 60, "Equals": 61, "Greater": 62, "Question": 63, "At": 64, "LeftBracket": 91, "Backslash": 92, "RightBracket": 93, "Caret": 94, "Underscore": 95, "BackQuote": 96,
		"LeftCurlyBracket": 123, "Pipe": 124, "RightCurlyBracket": 125, "Tilde": 126, "Delete": 127,
		"KeypadPeriod": 266, "KeypadDivide": 267, "KeypadMultiply": 268, "KeypadMinus": 269, "KeypadPlus": 270, "KeypadEnter": 271, "KeypadEquals": 272,
		"UpArrow": 273, "DownArrow": 274, "RightArrow": 275, "LeftArrow": 276, "Insert": 277, "Home": 278, "End": 279, "PageUp": 280, "PageDown": 281,
		"Numlock": 300, "CapsLock": 301, "ScrollLock": 302, "RightShift": 303, "LeftShift": 304, "RightControl": 305, "LeftControl": 306, "RightAlt": 307, "LeftAlt": 308,
		"RightCommand": 309, "RightApple": 309, "RightMeta": 309, "LeftCommand": 310, "LeftApple": 310, "LeftMeta": 310, "LeftWindows": 311, "RightWindows": 312, "AltGr": 313, "Help": 315, "Print": 316, "SysReq": 317, "Break": 318, "Menu": 319}
	for i := 0; i < 10; i++ {
		k["Alpha"+strconv.Itoa(i)], k["Keypad"+strconv.Itoa(i)] = 48+i, 256+i
	}
	for c := 'A'; c <= 'Z'; c++ {
		k[string(c)] = int(c) + 32
	}
	for i := 1; i <= 15; i++ {
		k["F"+strconv.Itoa(i)] = 281 + i
	}
	for i := 0; i < 7; i++ {
		k["Mouse"+strconv.Itoa(i)] = 323 + i
	}
	for i := 0; i < 20; i++ {
		k["JoystickButton"+strconv.Itoa(i)] = 330 + i
	}
	return k
}()

var keyNames = func() map[int]string {
	n := map[int]string{}
	for k, v := range keyCodes {
		if o := n[v]; o == "" || k < o {
			n[v] = k
		}
	}
	return n
}()

var keyFold = func() map[string]string {
	f := map[string]string{}
	for k := range keyCodes {
		f[strings.ToLower(k)] = k
	}
	return f
}()

// Names that some mods write in their own kind of setting ("Ctrl+Shift+L").
var keyAliases = map[string]string{"ctrl": "LeftControl", "control": "LeftControl", "shift": "LeftShift", "alt": "LeftAlt", "enter": "Return", "esc": "Escape"}

func isModifier(k string) bool { c := keyCodes[k]; return c >= 303 && c <= 313 }

// parseKeys reads "F5" or BepInEx's "F + LeftControl" (main key first). ok is false if it isn't a key.
func parseKeys(s string) (keys []string, ok bool) {
	if s = strings.TrimSpace(s); s == "" {
		return []string{}, true
	}
	keys = []string{}
	for _, p := range keySplitRe.Split(s, -1) {
		if p == "" {
			continue
		}
		low := strings.ToLower(p)
		k, known := keyFold[low]
		if !known {
			k, known = keyAliases[low]
		}
		if !known && len(p) == 1 && p[0] >= '0' && p[0] <= '9' {
			k, known = "Alpha"+p, true
		}
		if !known {
			return nil, false
		}
		if k != "None" {
			keys = append(keys, k)
		}
	}
	for i, k := range keys { // whatever the order in the file, the key itself goes first
		if !isModifier(k) {
			copy(keys[1:i+1], keys[:i])
			keys[0] = k
			break
		}
	}
	return keys, true
}

// Other kinds are a mod's own, and only it knows how they are written.
func editableKey(kind string) bool { return kind == "KeyCode" || kind == "KeyboardShortcut" }

func cfgKeys(text string) []KeyBind {
	out := []KeyBind{}
	section, kind, desc := "", "", []string{}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		tr := strings.TrimSpace(line)
		switch {
		case tr == "":
			continue
		case cfgSectionRe.MatchString(tr):
			section, kind, desc = tr[1:len(tr)-1], "", nil
		case strings.HasPrefix(tr, "## "):
			desc = append(desc, tr[3:])
		case strings.HasPrefix(tr, "# Setting type:"):
			kind = strings.TrimSpace(strings.TrimPrefix(tr, "# Setting type:"))
		case strings.HasPrefix(tr, "#"):
		default:
			if e := cfgEntryRe.FindStringSubmatch(line); e != nil && strings.HasPrefix(kind, "Key") {
				if keys, ok := parseKeys(e[3]); ok {
					out = append(out, KeyBind{Section: section, Name: e[2], Desc: strings.Join(desc, "\n"), Keys: keys, Shortcut: kind != "KeyCode", Edit: editableKey(kind)})
				}
			}
			kind, desc = "", nil
		}
	}
	return out
}

// jsonKeys looks for keys in settings that have no fixed shape: something called "key…" or "bind…" that holds
// the name (or, inside such a group, the number) of a key.
func jsonKeys(b []byte) []KeyBind {
	var root any
	if json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &root) != nil {
		return nil
	}
	out := []KeyBind{}
	var walk func(v any, path []string, hint bool)
	walk = func(v any, path []string, hint bool) {
		name, section := "", ""
		if n := len(path); n > 0 {
			name, section = path[n-1], strings.Join(path[:n-1], " · ")
		}
		add := func(keys []string) {
			out = append(out, KeyBind{Section: section, Name: name, Keys: keys})
		}
		switch x := v.(type) {
		case map[string]any:
			ks := make([]string, 0, len(x))
			for k := range x {
				ks = append(ks, k)
			}
			sort.Strings(ks)
			for _, k := range ks {
				if !strings.HasPrefix(k, "$") {
					walk(x[k], append(path[:len(path):len(path)], k), hint || keyHintRe.MatchString(k))
				}
			}
		case string:
			if hint && x != "" {
				if keys, ok := parseKeys(x); ok && len(keys) > 0 {
					add(keys)
				}
			}
		case float64:
			if n := keyNames[int(x)]; hint && len(path) > 1 && x >= 8 && x == float64(int(x)) && n != "" {
				add([]string{n})
			}
		}
	}
	walk(root, nil, false)
	return out
}

// Keys lists the keys of the enabled mods.
func (m *Manager) Keys() []KeyBind {
	files := m.ConfigFiles()
	m.mu.RLock()
	defer m.mu.RUnlock()
	ow := m.newOwnerIndex()
	loose := len(m.unmanaged()) > 0
	out := []KeyBind{}
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f.Name))
		if ext != ".cfg" && ext != ".json" || f.Size > 2<<20 || m.isHK() && !m.isModSettings(f.Path) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(m.configDir(), filepath.FromSlash(f.Path)))
		if err != nil {
			continue
		}
		var binds []KeyBind
		title := strings.TrimSuffix(strings.TrimSuffix(f.Name, filepath.Ext(f.Name)), ".GlobalSettings")
		ids := []string{f.Owner, title}
		if dir := strings.Split(f.Path, "/"); len(dir) > 1 {
			ids = append(ids, dir[0])
		}
		if ext == ".cfg" {
			binds = cfgKeys(string(b))
			if g := cfgGUIDRe.FindSubmatch(b); g != nil {
				ids = append([]string{string(g[1])}, ids...)
			}
			if p := cfgPluginRe.FindSubmatch(b); p != nil {
				title = string(p[1])
				ids = append([]string{title}, ids...)
			}
		} else {
			binds = jsonKeys(b)
		}
		if len(binds) == 0 {
			continue
		}
		var r *ModRecord
		for _, id := range ids {
			if r = ow.byName(id); r != nil {
				break
			}
		}
		if r == nil && !loose && !ow.enabledMention(ids) {
			continue // left behind by a mod that is gone
		}
		if r != nil && !r.Enabled {
			continue
		}
		for _, k := range binds {
			k.File, k.Mod = f.Path, title
			if r != nil {
				k.Mod, k.FullName = r.Name, r.FullName
			}
			out = append(out, k)
		}
	}
	markClashes(out)
	return out
}

// enabledMention: some enabled mod has one of these ids inside, though it can't be told which one owns it.
func (o *ownerIndex) enabledMention(ids []string) bool {
	o.load()
	for r, list := range o.dlls {
		for _, b := range list {
			for _, id := range ids {
				if r.Enabled && len(id) > 5 && strings.Contains(string(b), id) {
					return true
				}
			}
		}
	}
	return false
}

func markClashes(list []KeyBind) {
	same := func(a, b KeyBind) bool {
		if len(a.Keys) == 0 || len(b.Keys) == 0 || a.Keys[0] != b.Keys[0] || isModifier(a.Keys[0]) {
			return false
		}
		if !a.Shortcut || !b.Shortcut { // a plain key also answers when Ctrl or Shift are held
			return true
		}
		if len(a.Keys) != len(b.Keys) {
			return false
		}
		x, y := append([]string{}, a.Keys[1:]...), append([]string{}, b.Keys[1:]...)
		sort.Strings(x)
		sort.Strings(y)
		return strings.Join(x, "+") == strings.Join(y, "+")
	}
	for i := range list {
		for j := range list {
			if list[i].Mod != list[j].Mod && same(list[i], list[j]) && !containsFold(list[i].Clash, list[j].Mod) {
				list[i].Clash = append(list[i].Clash, list[j].Mod)
			}
		}
	}
}

func containsFold(l []string, s string) bool {
	for _, x := range l {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

// SetKey changes one key in a .cfg and leaves the rest of the file as it is.
func (m *Manager) SetKey(file, section, name, value string) error {
	keys, ok := parseKeys(value)
	if !ok || !strings.HasSuffix(strings.ToLower(file), ".cfg") {
		return m.Lerr(nil, "invalidPath")
	}
	text, err := m.ReadConfig(file)
	if err != nil {
		return err
	}
	lines := strings.Split(text, "\n")
	sec, kind := "", ""
	for i, l := range lines {
		tr := strings.TrimSpace(l)
		if cfgSectionRe.MatchString(tr) {
			sec = tr[1 : len(tr)-1]
		} else if strings.HasPrefix(tr, "# Setting type:") {
			kind = strings.TrimSpace(strings.TrimPrefix(tr, "# Setting type:"))
		} else if e := cfgEntryRe.FindStringSubmatch(strings.TrimSuffix(l, "\r")); e != nil && !strings.HasPrefix(tr, "#") {
			if sec == section && e[2] == name && editableKey(kind) {
				if kind == "KeyCode" && len(keys) > 1 {
					keys = keys[:1]
				}
				v := strings.Join(keys, " + ")
				if kind == "KeyCode" && v == "" {
					v = "None"
				}
				lines[i] = e[1] + e[2] + " = " + v
				if strings.HasSuffix(l, "\r") {
					lines[i] += "\r"
				}
				return m.WriteConfig(file, strings.Join(lines, "\n"))
			}
			kind = ""
		}
	}
	return m.Lerr(nil, "fileGone")
}
