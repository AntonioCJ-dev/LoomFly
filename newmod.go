package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// A new mod from a template, and building it from here. What the templates use of each game has been tried with it.

//go:embed templates
var templateFS embed.FS

var modKinds = []string{"blank", "patch", "key", "text", "enemy"} // the same ones for both games

type newMod struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Author string `json:"author"`
	Text   string `json:"text"`
	Folder string `json:"folder"` // the project gets a folder of its own in it
}

type buildError struct {
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
	Code string `json:"code"`
	Text string `json:"text"`
}

type buildResult struct {
	OK     bool         `json:"ok"`
	Errors []buildError `json:"errors"`
	Output string       `json:"output,omitempty"` // when it fails without saying why
}

func (m *Manager) ModKinds() []string { return modKinds }

// plainLetters is for names of Latin letters. Others have no reasonable way to be written in an identifier.
var plainLetters = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ä", "a", "ã", "a", "å", "a", "é", "e", "è", "e", "ê", "e", "ë", "e", "í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "ö", "o", "õ", "o", "ú", "u", "ù", "u", "û", "u", "ü", "u", "ñ", "n", "ç", "c", "ß", "ss",
	"Á", "A", "À", "A", "Â", "A", "Ä", "A", "Ã", "A", "Å", "A", "É", "E", "È", "E", "Ê", "E", "Ë", "E", "Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
	"Ó", "O", "Ò", "O", "Ô", "O", "Ö", "O", "Õ", "O", "Ú", "U", "Ù", "U", "Û", "U", "Ü", "U", "Ñ", "N", "Ç", "C")

// takenNames would clash with C#, the loaders or what the templates use.
var takenNames = strings.Fields("abstract as base bool break byte case catch char checked class const continue decimal default delegate do double else enum event explicit extern false finally fixed float for foreach goto if implicit in int interface internal is lock long namespace new null object operator out override params private protected public readonly ref return sbyte sealed short sizeof stackalloc static string struct switch this throw true try typeof uint ulong unchecked unsafe ushort using virtual void volatile while " +
	"mod plugin settings modding unityengine bepinex harmonylib system assembly-csharp gameobject herocontroller playerdata gamemanager healthmanager textonscreen otherdamage morehealth changed con aux nul prn")

// modIdentifier turns a name into the one for the DLL, the class and the folder: "my first mod" is MyFirstMod.
func modIdentifier(name string) string {
	var b strings.Builder
	up := true
	for _, r := range plainLetters.Replace(name) {
		if r > unicode.MaxASCII || !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			up = true
			continue
		}
		if up {
			r = unicode.ToUpper(r)
		}
		up = false
		b.WriteRune(r)
	}
	s := b.String()
	if s == "" || !strings.ContainsFunc(s, unicode.IsLetter) {
		return ""
	}
	if unicode.IsDigit(rune(s[0])) {
		s = "Mod" + s
	}
	if slices.Contains(takenNames, strings.ToLower(s)) {
		s += "Mod"
	}
	return s
}

func inXML(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func gameProps(game, managed string) []byte {
	b, _ := templateFS.ReadFile("templates/common/Game.props.txt")
	return []byte(strings.NewReplacer("__GAME__", inXML(filepath.ToSlash(game)), "__MANAGED__", inXML(filepath.ToSlash(managed))).Replace(string(b)))
}

// modsFolder is where new projects go, unless another one is chosen.
func modsFolder() string {
	home, _ := os.UserHomeDir()
	for _, d := range []string{"Documents", "Documentos"} {
		if dirExists(filepath.Join(home, d)) {
			return filepath.Join(home, d, "Loomfly mods")
		}
	}
	return filepath.Join(home, "Loomfly mods")
}

// NewMod writes a project that builds as it is, follows it (devmod.go) and gives its .csproj.
func (m *Manager) NewMod(n newMod) (string, error) {
	made := ""
	err := m.run(m.L("newModMaking"), func() error {
		if err := m.requireGame(); err != nil {
			return err
		}
		if !slices.Contains(modKinds, n.Kind) {
			return m.Lerr(nil, "newModName")
		}
		oneLine := func(s string) string { return strings.Join(strings.Fields(s), " ") }
		n.Name, n.Author, n.Text = oneLine(n.Name), oneLine(n.Author), oneLine(n.Text)
		id := modIdentifier(n.Name)
		if id == "" || len(id) > 60 {
			return m.Lerr(nil, "newModName")
		}
		n.Folder = strings.TrimSpace(n.Folder)
		if !filepath.IsAbs(n.Folder) {
			return m.Lerr(nil, "newModFolder")
		}
		dir := filepath.Join(n.Folder, id)
		if rel, err := filepath.Rel(m.settings.GamePath, dir); err == nil && filepath.IsLocal(rel) {
			return m.Lerr(nil, "newModFolder")
		}
		if _, err := os.Stat(dir); err == nil {
			return m.Lerr(nil, "newModThere", id)
		}
		if _, ok := m.devLink(id); ok {
			return m.Lerr(nil, "devTwice", id)
		}
		game := "silksong"
		if m.isHK() {
			game = "hollowknight"
		}
		managed := managedDir(m.activeGameID(), m.settings.GamePath)
		guid := strings.ToLower(regexp.MustCompile(`[^A-Za-z0-9]+`).ReplaceAllString(plainLetters.Replace(n.Author), ""))
		if guid == "" {
			guid = "mods"
		}
		text := n.Text
		if text == "" {
			text = n.Name
		}
		quoted := func(s string) string { return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) }
		data, _ := filepath.Rel(m.settings.GamePath, filepath.Dir(managed))
		plain := []string{"__ID__", id, "__GUID__", guid + "." + strings.ToLower(id), "__DATA__", filepath.ToSlash(data)}
		inCode := strings.NewReplacer(append(slices.Clone(plain), "__TITLE__", quoted(n.Name))...)
		inProject := strings.NewReplacer(append(slices.Clone(plain), "__AUTHOR__", inXML(n.Author), "__TEXT__", inXML(text))...)
		inPage := strings.NewReplacer(append(slices.Clone(plain), "__TITLE__", n.Name, "__TEXT__", text)...)
		files := map[string][]byte{"Game.props": gameProps(m.settings.GamePath, managed)}
		for to, f := range map[string]struct {
			from string
			with *strings.Replacer
		}{
			id + ".csproj": {game + "/mod.csproj", inProject}, id + ".cs": {game + "/" + n.Kind + ".cs", inCode},
			"README.md": {"common/README.md", inPage}, ".gitignore": {"common/gitignore.txt", inPage},
		} {
			b, err := templateFS.ReadFile(path.Join("templates", f.from))
			if err != nil {
				return err
			}
			files[to] = []byte(f.with.Replace(string(b)))
		}
		if err := m.installLoader(false); err != nil && !m.gameOpen() {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return m.Lerr(err, "writeFailed", dir)
		}
		for f, b := range files {
			if err := os.WriteFile(filepath.Join(dir, f), b, 0o644); err != nil {
				return m.Lerr(err, "writeFailed", f)
			}
		}
		made = filepath.Join(dir, id+".csproj")
		m.saveDevLink(devLink{ID: id, Path: made}) // it gets into the game with its first build
		return nil
	})
	return made, err
}

// ---------------------------------------------------------------- building

var errNoSDK = errors.New("no .NET SDK")

// dotnetPath finds the compiler, also where installers put it when it isn't in the PATH yet.
func dotnetPath() string {
	name := "dotnet"
	if runtime.GOOS == "windows" {
		name = "dotnet.exe"
	}
	home, _ := os.UserHomeDir()
	list := []string{}
	if p, err := exec.LookPath("dotnet"); err == nil {
		list = append(list, p)
	}
	for _, d := range []string{os.Getenv("DOTNET_ROOT"), filepath.Join(os.Getenv("ProgramFiles"), "dotnet"), filepath.Join(home, ".dotnet"), "/usr/local/share/dotnet", "/usr/share/dotnet", "/usr/lib/dotnet", "/opt/homebrew/bin"} {
		if d != "" && filepath.IsAbs(d) {
			list = append(list, filepath.Join(d, name))
		}
	}
	for _, p := range list { // without an "sdk" folder it can only run programs
		if real, err := filepath.EvalSymlinks(p); err == nil && fileExists(real) && dirExists(filepath.Join(filepath.Dir(real), "sdk")) {
			return real
		}
	}
	return ""
}

func runDotnet(ctx context.Context, dir, lang string) (string, error) {
	exe := dotnetPath()
	if exe == "" {
		return "", errNoSDK
	}
	if lang == "zh-CN" {
		lang = "zh-Hans"
	}
	c := hidden(exec.CommandContext(ctx, exe, "build", "-nologo", "-v", "minimal", "-nodeReuse:false"))
	c.Dir = dir
	c.Env = append(os.Environ(), "DOTNET_CLI_UI_LANGUAGE="+lang, "DOTNET_NOLOGO=1", "DOTNET_CLI_TELEMETRY_OPTOUT=1")
	c.WaitDelay = 5 * time.Second
	b, err := c.CombinedOutput()
	return string(b), err
}

var buildErrRe = regexp.MustCompile(`(?m)^\s*(?:(.+?)(?:\((\d+)(?:,\d+)*\))?|MSBUILD)\s*:\s*error\s+([A-Za-z]+\d+)\s*:\s*(.*?)(?:\s\[[^\]\r\n]+\])?\r?$`)

// buildErrors reads what the compiler says, each error once.
func buildErrors(out string) []buildError {
	l := []buildError{}
	for _, mm := range buildErrRe.FindAllStringSubmatch(out, -1) {
		file := strings.TrimSpace(strings.ReplaceAll(mm[1], `\`, "/"))
		e := buildError{Code: mm[3], Text: strings.TrimSpace(mm[4])}
		if file != "" && file != "MSBUILD" {
			e.File = path.Base(file)
		}
		e.Line, _ = strconv.Atoi(mm[2])
		if !slices.Contains(l, e) {
			l = append(l, e)
		}
	}
	return l
}

// DevBuild builds a linked project. What comes out gets into the game now, or once it is closed.
func (m *Manager) DevBuild(id string) (buildResult, error) {
	r := buildResult{Errors: []buildError{}}
	m.mu.RLock()
	l, ok := m.devLink(id)
	dir, lang, compile := projectDir(l), m.settings.Language, m.compile
	m.mu.RUnlock()
	if !ok || dir == "" {
		return r, m.Lerr(nil, "devNoProject")
	}
	if !m.dev.building.TryLock() {
		return r, m.Lerr(nil, "busy")
	}
	defer m.dev.building.Unlock()
	if compile == nil {
		compile = func(ctx context.Context, dir string) (string, error) { return runDotnet(ctx, dir, lang) }
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	out, err := compile(ctx, dir)
	if errors.Is(err, errNoSDK) {
		return r, m.Lerr(nil, "devNoSDK")
	}
	if r.Errors = buildErrors(out); err != nil {
		if len(r.Errors) == 0 {
			r.Output = strings.TrimSpace(scrub(out + "\n" + err.Error()))
		}
		return r, nil
	}
	r.OK = true
	if m.gameOpen() {
		return r, nil
	}
	return r, m.DevSync(id)
}

// DevQuit closes the game as its own menu would, and waits. If it doesn't close it is left alone.
func (m *Manager) DevQuit(wait time.Duration) error {
	if !m.gameOpen() {
		return nil
	}
	quit := m.quit
	if quit == nil {
		quit = func() error { return quitGame(m.activeGameID(), m.settings.GamePath) }
	}
	if err := quit(); err != nil {
		return m.Lerr(err, "devNotClosed")
	}
	for end := time.Now().Add(wait); ; time.Sleep(min(wait/20, 250*time.Millisecond)) {
		if !m.isRunning() {
			if m.lockOp(wait) { // the saves and the build are being put in their place
				m.op.Unlock()
			}
			return nil
		}
		if time.Now().After(end) {
			return m.Lerr(nil, "devNotClosed")
		}
	}
}
