package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"html"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Getting a linked mod (devmod.go) ready to be published: the zip that Thunderstore asks for, or the zip and the
// ModLinks entry for Hollow Knight, with what usually goes wrong said before. Uploading is left to the author.

type pubInfo struct {
	Author      string   `json:"author"` // on Thunderstore, the team
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Website     string   `json:"website"` // for ModLinks, the repository
	Icon        string   `json:"icon,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Link        string   `json:"link,omitempty"` // where the zip will be, for ModLinks
	Skip        []string `json:"skip,omitempty"` // dependencies that the author has taken off
}

type pubCheck struct {
	Level string `json:"level"` // err or warn
	Key   string `json:"key"`
	Text  string `json:"text"`
	Dep   string `json:"dep,omitempty"` // the dependency it is about, which can be taken off
}

type pubDraft struct {
	Info   pubInfo    `json:"info"`
	Deps   []string   `json:"deps"`
	Checks []pubCheck `json:"checks"`
	Known  bool       `json:"known"` // it is published already
	Latest string     `json:"latest,omitempty"`
	Files  []string   `json:"files"`
	Readme bool       `json:"readme"`
	Icon   string     `json:"iconData,omitempty"` // as it will be, to be seen
}

type pubResult struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	XML    string `json:"xml,omitempty"`
}

var (
	tsName     = regexp.MustCompile(`^[A-Za-z0-9_]{1,128}$`)
	hkName     = regexp.MustCompile(`^[a-zA-Z][^\\/:*?<>"|]+$`)
	tsVersion  = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	hkVersion  = regexp.MustCompile(`^\d+\.\d+\.\d+\.\d+$`)
	hkTags     = []string{"Accessibility", "Boss", "Charm", "Cosmetic", "Expansion", "Gameplay", "Joke", "Library", "LLM-Assisted", "Optimization", "Utility"}
	webAddress = regexp.MustCompile(`^https?://[^\s/]+\.[^\s]+$`)
)

const (
	tsMaxText = 250
	tsMaxPage = 100000
	iconSize  = 256
)

// ---------------------------------------------------------------- what the project says

// projectDir is where the sources are, if they are known.
func projectDir(l devLink) string {
	if dirExists(l.Path) {
		return l.Path
	}
	if strings.EqualFold(filepath.Ext(l.Path), ".csproj") {
		return filepath.Dir(l.Path)
	}
	return ""
}

// projectFile finds a file of the project by its name, the nearest one to its root.
func projectFile(dir, name string) string {
	if dir == "" {
		return ""
	}
	best, depth, seen := "", 99, 0
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if seen++; seen > 20000 {
			return filepath.SkipAll
		}
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		n := strings.Count(filepath.ToSlash(rel), "/")
		if d.IsDir() {
			low := strings.ToLower(d.Name())
			if p != dir && (devSkip[low] || low == "bin" || strings.HasPrefix(low, ".") || n > 3) {
				return filepath.SkipDir
			}
		} else if strings.EqualFold(d.Name(), name) && n < depth {
			best, depth = p, n
		}
		return nil
	})
	return best
}

func csprojField(b []byte, names ...string) string {
	for _, n := range names {
		if mm := regexp.MustCompile(`(?s)<` + n + `>\s*([^<$]+?)\s*</` + n + `>`).FindSubmatch(b); mm != nil {
			return html.UnescapeString(string(mm[1]))
		}
	}
	return ""
}

// plainVersion turns a version into one of n numbers, if it only lacks or has zeros too many.
func plainVersion(v string, n int) string {
	if !regexp.MustCompile(`^\d+(\.\d+)*$`).MatchString(v) {
		return v
	}
	p := strings.Split(v, ".")
	for len(p) < n {
		p = append(p, "0")
	}
	for len(p) > n && p[len(p)-1] == "0" {
		p = p[:len(p)-1]
	}
	return strings.Join(p, ".")
}

func (m *Manager) pubDefaults(l devLink, a aboutMod) (p pubInfo) {
	dir, n := projectDir(l), 3
	if m.isHK() {
		n = 4
	}
	p.Version = plainVersion(a.Version, n)
	if m.isHK() {
		p.Name = a.Name
		for _, k := range m.cat.All() { // its name there may have spaces
			if n := plainName(k.InternalID); n == plainName(a.Name) || n == plainName(l.ID) {
				p.Name = k.InternalID
				break
			}
		}
	} else {
		p.Name = strings.Trim(regexp.MustCompile(`[^A-Za-z0-9]+`).ReplaceAllString(a.Name, "_"), "_")
	}
	proj := l.Path
	if dirExists(proj) {
		if proj = projectFile(dir, l.ID+".csproj"); proj == "" {
			f, _ := filepath.Glob(filepath.Join(dir, "*.csproj"))
			if len(f) == 0 {
				f, _ = filepath.Glob(filepath.Join(dir, "*", "*.csproj"))
			}
			if len(f) > 0 {
				proj = f[0]
			}
		}
	}
	if b, err := os.ReadFile(proj); err == nil && strings.EqualFold(filepath.Ext(proj), ".csproj") {
		p.Description = csprojField(b, "Description")
		p.Website = strings.TrimSuffix(csprojField(b, "RepositoryUrl", "PackageProjectUrl"), ".git")
		if m.isHK() {
			p.Author = csprojField(b, "Authors", "Company")
		}
	}
	if m.isHK() {
		if k := m.pubKnown(p); k != nil { // what is there now
			v := k.Latest()
			p.Description, p.Website, p.Author = v.Description, v.WebsiteURL, k.Owner
			if k.HK != nil && len(k.HK.Authors) > 0 {
				p.Author = strings.Join(k.HK.Authors, ", ")
			}
			if !slices.Equal(k.Categories, []string{"Mods"}) {
				p.Tags = k.Categories
			}
			p.Link = strings.ReplaceAll(v.DownloadURL, v.VersionNumber, p.Version)
		}
		return
	}
	if f := projectFile(dir, "manifest.json"); f != "" { // it was packed by hand before
		var mf struct {
			Name, Description string
			Version           string `json:"version_number"`
			Website           string `json:"website_url"`
		}
		if readJSON(f, &mf) && mf.Version != "" && mf.Name != "" {
			p.Name, p.Description, p.Website = mf.Name, mf.Description, mf.Website
		}
	}
	p.Icon = projectFile(dir, "icon.png")
	return
}

// pubKnown gives the published package with this name.
func (m *Manager) pubKnown(p pubInfo) *TSPackage {
	for _, k := range m.cat.All() {
		if m.isHK() && strings.EqualFold(k.InternalID, p.Name) || !m.isHK() && p.Author != "" && strings.EqualFold(k.FullName, p.Author+"-"+p.Name) {
			return k
		}
	}
	return nil
}

// ---------------------------------------------------------------- what it needs

// pubDeps gives the packages it needs, as the site writes them, and what no package is known to have.
func (m *Manager) pubDeps(l devLink, a aboutMod, built []devFile, b pubInfo) (deps, unknown []string) {
	add := func(full string) bool {
		p := m.cat.Find(full)
		if p == nil {
			return false
		}
		d := p.InternalID
		if !m.isHK() {
			v := p.Latest()
			if v == nil {
				return false
			}
			d = p.FullName + "-" + v.VersionNumber
		}
		if !slices.Contains(deps, d) {
			deps = append(deps, d)
		}
		return true
	}
	if !m.isHK() {
		add(loaderFullName) // the one that Loomfly installs
	}
	guids := m.pluginIDs()
	owner := func(match func(rec *ModRecord, file string) bool) string {
		for _, k := range sortedMods(m.state.Mods) {
			r := m.state.Mods[k]
			for _, f := range r.Files {
				if k != m.devName(l.ID) && strings.EqualFold(path.Ext(f), ".dll") && match(r, f) {
					return k
				}
			}
		}
		return ""
	}
	seen := map[string]bool{}
	for _, id := range a.Needs { // plugin ids: found in what is installed, or by the name of a package
		seen[strings.ToLower(id)] = true
		k := owner(func(r *ModRecord, f string) bool { return strings.EqualFold(guids[m.modFilePath(r, f)], id) })
		if k == "" {
			k = m.newOwnerIndex().provider(id)
		}
		if k == "" || !add(k) {
			unknown = append(unknown, id)
		}
	}
	own := map[string]bool{}
	for _, f := range built {
		own[strings.ToLower(path.Base(f.rel))] = true
	}
	base := map[string]bool{} // what the game and the loader bring
	for _, dir := range []string{managedDir(m.activeGameID(), m.settings.GamePath), filepath.Join(m.settings.GamePath, "BepInEx", "core")} {
		list, _ := os.ReadDir(dir)
		for _, e := range list {
			base[strings.ToLower(e.Name())] = true
		}
	}
	for _, r := range a.refs {
		low := strings.ToLower(r)
		if low == "mscorlib" || low == "netstandard" || low == "bepinex" || low == "0harmony" || low == "assembly-csharp" || strings.HasPrefix(low, "system") || strings.HasPrefix(low, "unityengine") || own[low+".dll"] || base[low+".dll"] || seen[low] {
			continue
		}
		k := owner(func(_ *ModRecord, f string) bool { return strings.EqualFold(path.Base(f), r+".dll") })
		if k == "" {
			k = m.newOwnerIndex().provider(r)
		}
		if k == "" || !add(k) {
			unknown = append(unknown, r)
		}
	}
	if m.isHK() { // what ModLinks says now may include mods that are used without a reference
		if k := m.pubKnown(b); k != nil {
			for _, d := range k.Latest().Dependencies {
				dn, _ := ParseDep(d)
				add(dn)
			}
		}
	}
	return
}

// ---------------------------------------------------------------- the draft

type pubBuild struct {
	link  devLink
	about aboutMod
	files []devFile
	draft pubDraft
}

// PubDraft fills what is known and says what is wrong. With p, what the author has written, which is remembered.
func (m *Manager) PubDraft(id string, p *pubInfo) (pubDraft, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, err := m.pubBuild(id, p)
	if err != nil {
		return pubDraft{}, err
	}
	return b.draft, nil
}

func (m *Manager) pubBuild(id string, p *pubInfo) (*pubBuild, error) {
	l, ok := m.devLink(id)
	if !ok {
		return nil, m.Lerr(nil, "devNoBuild")
	}
	dll, err := findBuild(l.Path)
	if err != nil {
		return nil, m.Lerr(nil, "devNoBuild")
	}
	raw, err := os.ReadFile(dll)
	if err != nil {
		return nil, m.Lerr(err, "devCantRead", filepath.Base(dll))
	}
	b := &pubBuild{link: l, about: aboutDLL(raw, m.isHK())}
	if b.about.Bad {
		return nil, m.Lerr(nil, "devBad", filepath.Base(dll))
	}
	files, _ := m.buildFiles(l, dll)
	for _, f := range files {
		if !strings.EqualFold(path.Ext(f.rel), ".pdb") { // symbols are for its author
			b.files = append(b.files, f)
			b.draft.Files = append(b.draft.Files, f.rel)
		}
	}
	info := m.pubDefaults(l, b.about)
	built := info.Version
	if p != nil {
		info = *p
		l.Pub = p
		m.saveDevLink(l)
		b.link = l
	} else if l.Pub != nil {
		v := info.Version // the number is the build's; the rest, as it was left
		link := info.Link
		old := l.Pub.Version
		info = *l.Pub
		info.Version = v
		if info.Link != "" && old != v {
			info.Link = strings.ReplaceAll(info.Link, old, v)
		} else if info.Link == "" {
			info.Link = link
		}
	}
	for _, s := range []*string{&info.Author, &info.Name, &info.Version, &info.Description, &info.Website, &info.Icon, &info.Link} {
		*s = strings.TrimSpace(*s)
	}
	if m.isHK() && info.Link == "" && strings.Contains(info.Website, "github.com/") {
		info.Link = strings.TrimSuffix(info.Website, "/") + "/releases/download/v" + info.Version + "/" + url.PathEscape(info.Name) + ".zip"
	}
	b.draft.Info = info
	b.check(m, built)
	return b, nil
}

func (b *pubBuild) check(m *Manager, built string) {
	d, p := &b.draft, b.draft.Info
	d.Checks = []pubCheck{}
	say := func(level, key string, args ...any) {
		d.Checks = append(d.Checks, pubCheck{Level: level, Key: key, Text: m.L(key, args...)})
	}
	if !b.about.Loads {
		say("err", "pubNotLoads")
	}
	if p.Author == "" && !m.isHK() {
		say("err", "pubNoAuthor")
	}
	switch {
	case p.Name == "":
		say("err", "pubNoName")
	case !m.isHK() && !tsName.MatchString(p.Name):
		say("err", "pubBadName")
	case !m.isHK() && strings.Trim(p.Name, "_") != p.Name:
		say("err", "pubEdgeName")
	case m.isHK() && !hkName.MatchString(p.Name):
		say("err", "pubBadNameHK")
	}
	switch {
	case p.Description == "":
		say("err", "pubNoText")
	case !m.isHK() && utf8.RuneCountInString(p.Description) > tsMaxText:
		say("err", "pubLongText", utf8.RuneCountInString(p.Description), tsMaxText)
	}
	good := true
	if m.isHK() && !hkVersion.MatchString(p.Version) {
		good = false
		say("err", "pubBadVersion4")
	} else if !m.isHK() && !tsVersion.MatchString(p.Version) {
		good = false
		say("err", "pubBadVersion")
	} else if plain := noZeros(p.Version); plain != p.Version {
		good = false
		say("err", "pubPlainVersion", plain)
	} else if !m.isHK() && len(p.Version) > 16 {
		good = false
		say("err", "pubLongVersion")
	}
	if k := m.pubKnown(p); k != nil && k.Latest() != nil {
		d.Known, d.Latest = true, k.Latest().VersionNumber
		if good && CompareVersions(p.Version, d.Latest) <= 0 {
			say("err", "pubOldVersion", d.Latest)
		}
		if !m.isHK() && k.Name != p.Name {
			say("err", "pubOtherCase", k.Name)
		}
	}
	if good && built != "" && CompareVersions(built, p.Version) != 0 {
		say("warn", "pubOtherNumber", built)
	}
	if p.Website != "" && !webAddress.MatchString(p.Website) {
		say("err", "pubBadLink", p.Website)
	}
	dir := projectDir(b.link)
	if m.isHK() {
		if p.Website == "" {
			say("err", "pubNoRepo")
		}
		if !webAddress.MatchString(p.Link) {
			say("err", "pubNoLink")
		}
	} else {
		if p.Icon == "" {
			say("warn", "pubNoIcon")
		} else if raw, err := os.ReadFile(p.Icon); err != nil {
			say("err", "pubBadIcon", filepath.Base(p.Icon))
		} else if pic, err := squareIcon(raw); err != nil {
			say("err", "pubBadIcon", filepath.Base(p.Icon))
		} else {
			d.Icon = "data:image/png;base64," + base64.StdEncoding.EncodeToString(pic)
		}
		if d.Readme = projectFile(dir, "README.md") != ""; !d.Readme {
			say("warn", "pubNoReadme")
		}
		for _, f := range []string{"README.md", "CHANGELOG.md"} {
			if b, err := os.ReadFile(projectFile(dir, f)); err == nil && (!utf8.Valid(b) || utf8.RuneCount(b) > tsMaxPage) {
				say("err", "pubBadText", f)
			}
		}
	}
	deps, unknown := m.pubDeps(b.link, b.about, b.files, p)
	d.Deps = []string{}
	for _, x := range deps {
		n := x
		if !m.isHK() {
			n, _ = ParseDep(x)
		}
		if !m.isHK() && strings.EqualFold(n, p.Author+"-"+p.Name) || m.isHK() && strings.EqualFold(n, p.Name) {
			continue // it was installed as a user has it
		}
		if !slices.Contains(p.Skip, n) {
			d.Deps = append(d.Deps, x)
		}
	}
	for _, u := range unknown {
		if !slices.Contains(p.Skip, u) {
			say("err", "pubNeeds", u)
			d.Checks[len(d.Checks)-1].Dep = u
		}
	}
}

// ---------------------------------------------------------------- the files

func manifestJSON(p pubInfo, deps []string) []byte {
	if deps == nil {
		deps = []string{}
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	_ = e.Encode(struct {
		Name         string   `json:"name"`
		Version      string   `json:"version_number"`
		Website      string   `json:"website_url"`
		Description  string   `json:"description"`
		Dependencies []string `json:"dependencies"`
	}{p.Name, p.Version, p.Website, p.Description, deps})
	return b.Bytes()
}

// squareIcon fits a picture in the 256×256 PNG that Thunderstore asks for.
func squareIcon(raw []byte) ([]byte, error) {
	c, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if c.Width == iconSize && c.Height == iconSize && bytes.HasPrefix(raw, []byte("\x89PNG")) {
		return raw, nil
	}
	if c.Width < 1 || c.Height < 1 || c.Width*c.Height > 64<<20 {
		return nil, image.ErrFormat
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	scale := float64(iconSize) / float64(max(c.Width, c.Height))
	w, h := float64(c.Width)*scale, float64(c.Height)*scale
	x0, y0 := (iconSize-w)/2, (iconSize-h)/2
	out, o := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize)), im.Bounds().Min
	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			// the average of what falls in this pixel (or the nearest one, when it is made bigger)
			ax, bx := (float64(x)-x0)/scale, (float64(x+1)-x0)/scale
			ay, by := (float64(y)-y0)/scale, (float64(y+1)-y0)/scale
			if (ax+bx)/2 < 0 || (ay+by)/2 < 0 || (ax+bx)/2 >= float64(c.Width) || (ay+by)/2 >= float64(c.Height) {
				continue
			}
			var r, g, b, a, n uint64
			for sy := max(int(ay), 0); sy < c.Height && (float64(sy) < by-1e-9 || sy == max(int(ay), 0)); sy++ {
				for sx := max(int(ax), 0); sx < c.Width && (float64(sx) < bx-1e-9 || sx == max(int(ax), 0)); sx++ {
					cr, cg, cb, ca := im.At(o.X+sx, o.Y+sy).RGBA()
					r, g, b, a, n = r+uint64(cr), g+uint64(cg), b+uint64(cb), a+uint64(ca), n+1
				}
			}
			if a > 0 {
				out.SetNRGBA(x, y, color.NRGBA{uint8(r * 255 / a), uint8(g * 255 / a), uint8(b * 255 / a), uint8(a / n >> 8)})
			}
		}
	}
	var b bytes.Buffer
	err = png.Encode(&b, out)
	return b.Bytes(), err
}

// plainIcon is for a mod without one: two plain colours, as Thunderstore doesn't take a package without an icon.
func plainIcon() []byte {
	im := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			c := color.NRGBA{38, 40, 52, 255}
			if x+y > iconSize {
				c = color.NRGBA{52, 55, 72, 255}
			}
			im.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, im)
	return b.Bytes()
}

func (m *Manager) pubDir() string { return filepath.Join(m.dataDir, "publish") }

// PubZip makes the zip. The same mod always gives the same file, so its hash can be trusted.
func (m *Manager) PubZip(id string, p *pubInfo) (pubResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, err := m.pubBuild(id, p)
	if err != nil {
		return pubResult{}, err
	}
	for _, c := range b.draft.Checks {
		if c.Level == "err" {
			return pubResult{}, errors.New(c.Text)
		}
	}
	info := b.draft.Info
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	add := func(name string, data []byte) error {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}
		h.SetMode(0o644)
		w, err := zw.CreateHeader(h)
		if err == nil {
			_, err = w.Write(data)
		}
		return err
	}
	name, inside := info.Name+".zip", ""
	if !m.isHK() {
		name, inside = info.Author+"-"+info.Name+"-"+info.Version+".zip", "plugins/" // keeps its subfolders
		dir := projectDir(b.link)
		icon := plainIcon()
		if info.Icon != "" {
			raw, _ := os.ReadFile(info.Icon)
			if icon, err = squareIcon(raw); err != nil {
				return pubResult{}, m.Lerr(err, "pubBadIcon", filepath.Base(info.Icon))
			}
		}
		readme, err := readText(projectFile(dir, "README.md"))
		if err != nil {
			readme = []byte("# " + strings.ReplaceAll(info.Name, "_", " ") + "\n\n" + info.Description + "\n")
		}
		_ = add("manifest.json", manifestJSON(info, b.draft.Deps))
		_ = add("icon.png", icon)
		_ = add("README.md", readme)
		if log, err := readText(projectFile(dir, "CHANGELOG.md")); err == nil {
			_ = add("CHANGELOG.md", log)
		}
	}
	for _, f := range b.files {
		data, err := os.ReadFile(f.from)
		if err != nil {
			return pubResult{}, m.Lerr(err, "devCantRead", f.rel)
		}
		if err := add(inside+f.rel, data); err != nil {
			return pubResult{}, err
		}
	}
	if err := zw.Close(); err != nil {
		return pubResult{}, err
	}
	to := filepath.Join(m.pubDir(), regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`).ReplaceAllString(name, "_"))
	_ = os.MkdirAll(m.pubDir(), 0o755)
	if err := os.WriteFile(to, out.Bytes(), 0o644); err != nil {
		return pubResult{}, m.Lerr(err, "writeFailed", filepath.Base(to))
	}
	sum := sha256.Sum256(out.Bytes())
	r := pubResult{Path: to, SHA256: strings.ToUpper(hex.EncodeToString(sum[:]))}
	b.link.Zip = to
	m.saveDevLink(b.link)
	if m.isHK() {
		now := &hkExtra{}
		if k := m.pubKnown(info); k != nil {
			if k.HK == nil { // from a copy of the list that an older Loomfly kept
				if err := m.cat.Refresh(); err != nil {
					return pubResult{}, err
				}
				k = m.pubKnown(info)
			}
			if k != nil && k.HK != nil {
				now = k.HK
			}
		}
		r.XML = modLinksEntry(info, b.draft.Deps, r.SHA256, now)
	}
	return r, nil
}

// readText is without the mark that some editors put at the start: Thunderstore refuses it.
func readText(p string) ([]byte, error) {
	b, err := os.ReadFile(p)
	return bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), err
}

// noZeros writes 1.05.0 as 1.5.0.
func noZeros(v string) string {
	p := strings.Split(v, ".")
	for i, x := range p {
		if p[i] = strings.TrimLeft(x, "0"); p[i] == "" {
			p[i] = "0"
		}
	}
	return strings.Join(p, ".")
}

// modLinksEntry writes the entry in the order that ModLinks' schema wants. now is what its entry already said and
// isn't in the form: it has to stay.
func modLinksEntry(p pubInfo, deps []string, sha string, now *hkExtra) string {
	text := func(s string) string {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(s))
		return strings.NewReplacer("&#39;", "'", "&#34;", `"`).Replace(b.String())
	}
	cdata := func(s string) string { return "<![CDATA[" + strings.ReplaceAll(s, "]]>", "") + "]]>" }
	var b strings.Builder
	list := func(outer, inner string, l []string) {
		if len(l) == 0 {
			return
		}
		b.WriteString("\t\t<" + outer + ">\n")
		for _, x := range l {
			b.WriteString("\t\t\t<" + inner + ">" + text(x) + "</" + inner + ">\n")
		}
		b.WriteString("\t\t</" + outer + ">\n")
	}
	b.WriteString("\t<Manifest>\n\t\t<Name>" + text(p.Name) + "</Name>\n")
	if now.DisplayName != "" {
		b.WriteString("\t\t<DisplayName>" + text(now.DisplayName) + "</DisplayName>\n")
	}
	b.WriteString("\t\t<Description>" + text(p.Description) + "</Description>\n\t\t<Version>" + p.Version + "</Version>\n")
	b.WriteString("\t\t<Link SHA256=\"" + sha + "\">" + cdata(p.Link) + "</Link>\n")
	if len(deps) == 0 {
		b.WriteString("\t\t<Dependencies />\n")
	}
	list("Dependencies", "Dependency", deps)
	b.WriteString("\t\t<Repository>" + cdata(p.Website) + "</Repository>\n")
	if now.ReadMe != "" {
		b.WriteString("\t\t<ReadMe>" + cdata(now.ReadMe) + "</ReadMe>\n")
	}
	if now.Issues != "" {
		b.WriteString("\t\t<Issues>" + cdata(now.Issues) + "</Issues>\n")
	}
	list("Integrations", "Integration", now.Integrations)
	tags := []string{}
	for _, t := range p.Tags {
		if slices.Contains(hkTags, t) {
			tags = append(tags, t)
		}
	}
	list("Tags", "Tag", tags)
	if p.Author != "" {
		authors := []string{}
		for _, a := range strings.Split(p.Author, ",") {
			if a = strings.TrimSpace(a); a != "" {
				authors = append(authors, a)
			}
		}
		list("Authors", "Author", authors)
	}
	b.WriteString("\t</Manifest>\n")
	return b.String()
}

// PubLink downloads what is at the link and says if it is the zip that was made.
func (m *Manager) PubLink(link, sha string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	q, err := http.NewRequestWithContext(ctx, "GET", link, nil)
	if err != nil {
		return m.Lerr(nil, "pubNoLink")
	}
	r, err := m.client.Do(q)
	if err != nil {
		return m.Lerr(err, "pubLinkFails")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return m.Lerr(nil, "pubLinkMissing", r.StatusCode)
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(r.Body, 512<<20)); err != nil {
		return m.Lerr(err, "pubLinkFails")
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), sha) {
		return m.Lerr(nil, "pubLinkOther")
	}
	return nil
}
