package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func picture(w, h int) string {
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		im.Set(i%w, i/w, color.RGBA{200, 40, 60, 255})
	}
	var b bytes.Buffer
	_ = png.Encode(&b, im)
	return b.String()
}

func unzip(t *testing.T, p string) map[string]string {
	t.Helper()
	zr, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		var b bytes.Buffer
		_, _ = b.ReadFrom(rc)
		rc.Close()
		out[f.Name] = b.String()
	}
	return out
}

func keysOf(c []pubCheck) (out []string) {
	for _, x := range c {
		out = append(out, x.Level+":"+x.Key)
	}
	return
}

func pubGame(t *testing.T) (m *Manager, dir string) {
	m, dir, _, _ = devGame(t)
	put(t, filepath.Join(dir, "Lantern.csproj"), `<Project><PropertyGroup><AssemblyName>LanternTools</AssemblyName><Description>Lights &amp; lamps</Description><RepositoryUrl>https://github.com/me/Lantern</RepositoryUrl></PropertyGroup></Project>`)
	put(t, filepath.Join(dir, "README.md"), "# Lantern\nreads well")
	put(t, filepath.Join(dir, "assets", "icon.png"), picture(512, 512))
	_ = m.cat.loadPackages([]*TSPackage{
		{FullName: loaderFullName, Owner: "BepInEx", Name: "BepInExPack_Silksong", Versions: []TSVersion{{VersionNumber: "5.4.2304"}}},
		{FullName: "o-Other", Owner: "o", Name: "Other", Versions: []TSVersion{{VersionNumber: "2.1.0"}}},
		{FullName: "me-Lantern_Tools", Owner: "me", Name: "Lantern_Tools", Versions: []TSVersion{{VersionNumber: "1.4.0"}}},
	}, time.Now())
	if err := m.DevLink(dir); err != nil {
		t.Fatal(err)
	}
	return
}

func TestPublishFillsWhatItCan(t *testing.T) {
	m, _ := pubGame(t)
	d, err := m.PubDraft("LanternTools", nil)
	if err != nil {
		t.Fatal(err)
	}
	p := d.Info
	if p.Name != "Lantern_Tools" || p.Version != "1.4.0" || p.Description != "Lights & lamps" || p.Website != "https://github.com/me/Lantern" || filepath.Base(p.Icon) != "icon.png" {
		t.Errorf("%+v", p)
	}
	if !slices.Contains(d.Deps, loaderFullName+"-5.4.2304") {
		t.Error(d.Deps)
	}
	k := keysOf(d.Checks)
	if !slices.Contains(k, "err:pubNoAuthor") || !slices.Contains(k, "err:pubNeeds") { // org.other.lib isn't anywhere
		t.Error(k)
	}
}

func TestPublishChecks(t *testing.T) {
	m, _ := pubGame(t)
	good := pubInfo{Author: "me", Name: "Lantern_Tools", Version: "1.5.0", Description: "x", Icon: "", Website: ""}
	for want, change := range map[string]func(*pubInfo){
		"err:pubBadName":      func(p *pubInfo) { p.Name = "Lantern Tools!" },
		"err:pubLongText":     func(p *pubInfo) { p.Description = strings.Repeat("ñ", 251) },
		"err:pubNoText":       func(p *pubInfo) { p.Description = " " },
		"err:pubBadVersion":   func(p *pubInfo) { p.Version = "1.5" },
		"err:pubOldVersion":   func(p *pubInfo) { p.Version = "1.4.0" },
		"warn:pubOtherNumber": func(p *pubInfo) { p.Version = "1.5.0" }, // the DLL says 1.4.0
		"warn:pubNoIcon":      func(p *pubInfo) { p.Icon = "" },
		"err:pubBadIcon":      func(p *pubInfo) { p.Icon = filepath.Join(t.TempDir(), "no.png") },
		"err:pubBadLink":      func(p *pubInfo) { p.Website = "github.com/me" }, // the site refuses it
		"err:pubEdgeName":     func(p *pubInfo) { p.Name = "_Lantern" },
		"err:pubPlainVersion": func(p *pubInfo) { p.Version = "1.05.0" },
		"err:pubLongVersion":  func(p *pubInfo) { p.Version = "1.5.1234567890123" },
		"err:pubOtherCase":    func(p *pubInfo) { p.Name = "lantern_tools" },
	} {
		p := good
		change(&p)
		d, err := m.PubDraft("LanternTools", &p)
		if err != nil || !slices.Contains(keysOf(d.Checks), want) {
			t.Errorf("%s: %v %v", want, keysOf(d.Checks), err)
		}
	}
	// an accented letter counts as one
	p := good
	p.Description = strings.Repeat("ñ", 250)
	if d, _ := m.PubDraft("LanternTools", &p); slices.Contains(keysOf(d.Checks), "err:pubLongText") {
		t.Error("250 fit")
	}
	// what was written is remembered
	if d, _ := m.PubDraft("LanternTools", nil); d.Info.Author != "me" {
		t.Errorf("%+v", d.Info)
	}
}

func TestPublishZipForThunderstore(t *testing.T) {
	m, dir := pubGame(t)
	put(t, filepath.Join(dir, "CHANGELOG.md"), "## 1.5.0")
	put(t, filepath.Join(m.settings.GamePath, "BepInEx", "plugins", "o-Other", "Lib.dll"), strings.ReplaceAll(fixture(t, "dev/LanternTools.dll"), "org.example.lantern", "org.other.lib......"))
	d, _ := m.PubDraft("LanternTools", nil)
	p := d.Info
	p.Author, p.Version = "me", "1.5.0"
	if _, err := m.PubZip("LanternTools", &p); err == nil {
		t.Error("with something wrong there is no zip")
	}
	p.Skip = []string{"org.other.lib"} // the author knows better
	r, err := m.PubZip("LanternTools", &p)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(r.Path) != "me-Lantern_Tools-1.5.0.zip" {
		t.Error(r.Path)
	}
	z := unzip(t, r.Path)
	var mf struct {
		Name, Description, Version_number, Website_url string
		Dependencies                                   []string
	}
	if json.Unmarshal([]byte(z["manifest.json"]), &mf) != nil || mf.Name != "Lantern_Tools" || mf.Version_number != "1.5.0" || mf.Description != "Lights & lamps" || len(mf.Dependencies) != 1 {
		t.Errorf("%s", z["manifest.json"])
	}
	c, _, err := image.DecodeConfig(strings.NewReader(z["icon.png"]))
	if err != nil || c.Width != 256 || c.Height != 256 {
		t.Error("icon", c, err)
	}
	if z["README.md"] != "# Lantern\nreads well" || z["CHANGELOG.md"] == "" || z["plugins/LanternTools.dll"] == "" || z["plugins/assets/lamp.png"] == "" || z["plugins/LanternTools.pdb"] != "" || z["plugins/BepInEx.dll"] != "" {
		t.Error(len(z))
	}
	again, _ := m.PubZip("LanternTools", &p)
	if again.SHA256 != r.SHA256 {
		t.Error("the same mod has to give the same file")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "manifest.json")); b != nil {
		t.Error("the project was touched")
	}
}

func TestPublishWithoutDependencyArrays(t *testing.T) {
	b := manifestJSON(pubInfo{Name: "A", Version: "1.0.0"}, nil)
	if !strings.Contains(string(b), `"dependencies": []`) || !strings.Contains(string(b), `"website_url": ""`) {
		t.Error(string(b))
	}
}

func TestPublishIconIsFitted(t *testing.T) {
	b, err := squareIcon([]byte(picture(100, 50)))
	if err != nil {
		t.Fatal(err)
	}
	im, _ := png.Decode(bytes.NewReader(b))
	_, _, _, corner := im.At(3, 3).RGBA()
	r, _, _, mid := im.At(128, 128).RGBA()
	if im.Bounds().Dx() != 256 || im.Bounds().Dy() != 256 || corner != 0 || mid != 0xffff || r>>8 != 200 {
		t.Error(im.Bounds(), corner, mid, r>>8)
	}
	if _, err := squareIcon([]byte("no")); err == nil {
		t.Error("not a picture")
	}
}

func TestPublishForModLinks(t *testing.T) {
	m := testManager(t, GameHollowKnight)
	m.settings.DevTools = true
	m.running = func() bool { return false }
	pkgs, err := modLinksToPackages([]byte(`<ModLinks><Manifest><Name>MothKnight</Name><DisplayName>Moth Knight</DisplayName><Description>Moths &amp; more</Description><Version>2.2.0.0</Version><Link SHA256="AA"><![CDATA[https://github.com/me/Moth/releases/download/v2.2.0.0/MothKnight.zip]]></Link><Dependencies><Dependency>Satchel</Dependency></Dependencies><Repository><![CDATA[https://github.com/me/Moth]]></Repository><Issues><![CDATA[https://github.com/me/Moth/issues]]></Issues><Integrations><Integration>DebugMod</Integration></Integrations><Tags><Tag>Gameplay</Tag><Tag>Charm</Tag><Tag>LLM-Assisted</Tag></Tags><Authors><Author>Me</Author><Author>You</Author></Authors></Manifest><Manifest><Name>Satchel</Name><Version>1.0.0.0</Version><Link SHA256="BB">https://x/y.zip</Link></Manifest></ModLinks>`))
	if err != nil {
		t.Fatal(err)
	}
	_ = m.cat.loadPackages(pkgs, time.Now())
	dir := t.TempDir()
	put(t, filepath.Join(dir, "MothKnight.csproj"), "<Project/>")
	put(t, filepath.Join(dir, "bin", "Release", "MothKnight.dll"), fixture(t, "dev/MothKnight.dll"))
	if err := m.DevLink(dir); err != nil {
		t.Fatal(err)
	}
	d, _ := m.PubDraft("MothKnight", nil)
	p := d.Info
	if !d.Known || p.Version != "2.3.0.0" || p.Description != "Moths & more" || p.Website != "https://github.com/me/Moth" || strings.Join(p.Tags, " ") != "Gameplay Charm LLM-Assisted" || p.Author != "Me, You" ||
		p.Link != "https://github.com/me/Moth/releases/download/v2.3.0.0/MothKnight.zip" || strings.Join(d.Deps, "") != "Satchel" {
		t.Errorf("%+v %v", p, d.Deps)
	}
	r, err := m.PubZip("MothKnight", &p)
	if err != nil {
		t.Fatal(err)
	}
	if z := unzip(t, r.Path); len(z) != 1 || z["MothKnight.dll"] == "" || filepath.Base(r.Path) != "MothKnight.zip" {
		t.Error(len(z), r.Path)
	}
	var mf ModLinksManifest
	if err := xml.Unmarshal([]byte(r.XML), &mf); err != nil || mf.Name != "MothKnight" || mf.Version != "2.3.0.0" || mf.Description != "Moths & more" || mf.Link.SHA256 != r.SHA256 || len(r.SHA256) != 64 || strings.TrimSpace(mf.Link.URL) != p.Link || mf.Dependencies[0] != "Satchel" || strings.Join(mf.Tags, " ") != "Gameplay Charm LLM-Assisted" || strings.Join(mf.Authors, " ") != "Me You" ||
		mf.DisplayName != "Moth Knight" || strings.TrimSpace(mf.Issues) != "https://github.com/me/Moth/issues" || strings.Join(mf.Integrations, "") != "DebugMod" || mf.ReadMe != "" {
		t.Errorf("%v %s", err, r.XML)
	}
	for want, change := range map[string]func(*pubInfo){
		"err:pubBadVersion4": func(p *pubInfo) { p.Version = "v2.3.0" },
		"err:pubNoRepo":      func(p *pubInfo) { p.Website = "" },
		"err:pubNoLink":      func(p *pubInfo) { p.Link = "ftp://x" },
		"err:pubBadNameHK":   func(p *pubInfo) { p.Name = "2 Moths: more" },
	} {
		q := p
		change(&q)
		if d, _ := m.PubDraft("MothKnight", &q); !slices.Contains(keysOf(d.Checks), want) {
			t.Errorf("%s: %v", want, keysOf(d.Checks))
		}
	}
	// what was uploaded is what the XML says?
	b, _ := os.ReadFile(r.Path)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		switch q.URL.Path {
		case "/ok":
			_, _ = w.Write(b)
		case "/other":
			_, _ = w.Write([]byte("another"))
		default:
			http.NotFound(w, q)
		}
	}))
	defer srv.Close()
	for path, ok := range map[string]bool{"/ok": true, "/other": false, "/none": false} {
		if err := m.PubLink(srv.URL+path, r.SHA256); (err == nil) != ok {
			t.Error(path, err)
		}
	}
}

// Windows' editors write these three bytes at the start, and Thunderstore refuses the package.
func TestPublishTextsAreCleaned(t *testing.T) {
	m, dir := pubGame(t)
	put(t, filepath.Join(dir, "README.md"), "\xef\xbb\xbf# Lantern")
	put(t, filepath.Join(dir, "CHANGELOG.md"), "\xef\xbb\xbf## 1.5.0")
	p := pubInfo{Author: "me", Name: "Lantern_Tools", Version: "1.5.0", Description: "x", Skip: []string{"org.other.lib"}}
	r, err := m.PubZip("LanternTools", &p)
	if err != nil {
		t.Fatal(err)
	}
	if z := unzip(t, r.Path); z["README.md"] != "# Lantern" || z["CHANGELOG.md"] != "## 1.5.0" {
		t.Errorf("%q %q", z["README.md"], z["CHANGELOG.md"])
	}
	for _, bad := range []string{"caf\xe9", strings.Repeat("x", 100001)} {
		put(t, filepath.Join(dir, "README.md"), bad)
		if d, _ := m.PubDraft("LanternTools", &p); !slices.Contains(keysOf(d.Checks), "err:pubBadText") {
			t.Error(keysOf(d.Checks))
		}
	}
}

func TestPublishDoesNotNeedItself(t *testing.T) {
	m, _ := pubGame(t)
	put(t, filepath.Join(m.settings.GamePath, "BepInEx", "plugins", "me-Lantern_Tools", "Lib.dll"), strings.ReplaceAll(fixture(t, "dev/LanternTools.dll"), "org.example.lantern", "org.other.lib......"))
	m.state.Mods["me-Lantern_Tools"] = &ModRecord{FullName: "me-Lantern_Tools", Files: []string{"BepInEx/plugins/me-Lantern_Tools/Lib.dll"}, Enabled: true}
	b := pubInfo{Author: "me", Name: "Lantern_Tools", Version: "1.5.0", Description: "x"}
	d, _ := m.PubDraft("LanternTools", &b)
	for _, x := range d.Deps {
		if strings.HasPrefix(x, "me-Lantern_Tools-") {
			t.Error("a package can't depend on itself")
		}
	}
}
