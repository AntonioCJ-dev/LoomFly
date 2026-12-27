package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// What a mod's author needs to mend it: the error, the versions and what else was on. It is in English and says
// nothing of who sends it (report.go). Loomfly only opens the page; sending it is up to the person.

type AuthorReport struct {
	Text   string `json:"text"`
	URL    string `json:"url"`
	Where  string `json:"where"`            // "github", or "page" for the mod's own
	Paste  bool   `json:"paste"`            // the text isn't in the link: it has to be pasted
	Latest string `json:"latest,omitempty"` // a newer version than the one that failed
	Stale  bool   `json:"stale,omitempty"`  // the mods have changed since the failure
}

const maxIssueURL = 7500 // GitHub refuses the ones that are much longer

var githubRepo = regexp.MustCompile(`(?i)^https?://(?:www\.)?github\.com/([\w.\-]+)/([\w.\-]+?)(?:\.git)?(?:[/?#].*)?$`)

func (m *Manager) AuthorReport(fullName, doing string) (AuthorReport, error) {
	d := m.Diagnose()
	m.mu.RLock()
	defer m.mu.RUnlock()
	r := m.state.Mods[fullName]
	if r == nil {
		return AuthorReport{}, m.Lerr(nil, "authorNoMod")
	}
	out := AuthorReport{Stale: d.Stale}
	var b strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	line("**%s %s**", r.Name, r.Version)
	if doing = strings.TrimSpace(doing); doing != "" {
		line("\n**What I was doing**\n%s", doing)
	}
	title := ""
	for _, is := range d.Issues {
		if is.FullName != fullName {
			continue
		}
		what := map[string]string{issueMissing: "It didn’t load, it needs " + is.Needs, issueLoad: "It didn’t load", issueException: "It threw an exception", issueError: "It logged an error"}[is.Kind]
		if title == "" {
			title = strings.ToUpper(what[3:4]) + what[4:]
			if first, _, _ := strings.Cut(is.Sample, "\n"); is.Kind == issueError { // in its own words
				parse := parseBepLine
				if m.isHK() {
					parse = parseHKLine
				}
				if _, _, msg, ok := parse(first); ok && strings.TrimSpace(msg) != "" {
					title = strings.TrimSpace(msg)
				}
			}
			if x := exceptionRe.FindString(is.Sample); x != "" {
				title = x
			}
		}
		if is.Count > 1 {
			what += fmt.Sprintf(" (×%d)", is.Count)
		}
		line("\n**%s**\n```\n%s\n```", what, strings.ReplaceAll(strings.TrimSpace(is.Sample), "```", "'''"))
	}
	b.WriteString("\n" + m.reportHead())
	if active, _ := m.reportMods(nil); len(active) > 1 {
		line("\n<details><summary>Other mods that were on (%d)</summary>\n", len(active)-1)
		others := []string{}
		for _, a := range active {
			if a != fullName+" "+r.Version {
				others = append(others, a)
			}
		}
		line("```\n%s\n```\n</details>", strings.Join(others, "\n"))
	}
	out.Text = strings.TrimSpace(scrub(b.String()))
	p := m.cat.Find(fullName)
	if p == nil || p.Latest() == nil {
		out.Paste = true
		return out, nil
	}
	v := p.Latest()
	if CompareVersions(v.VersionNumber, r.Version) > 0 {
		out.Latest = v.VersionNumber
	}
	if mm := githubRepo.FindStringSubmatch(strings.TrimSpace(v.WebsiteURL)); mm != nil {
		if title == "" {
			title = "Problem"
		}
		out.Where = "github"
		base := "https://github.com/" + mm[1] + "/" + mm[2] + "/issues/new?"
		if n := []rune(scrub(title)); len(n) > 100 {
			title = string(n[:99]) + "…"
		} else {
			title = string(n)
		}
		q := url.Values{"title": {title + " (" + r.Version + ")"}, "body": {out.Text}}
		if out.URL = base + q.Encode(); len(out.URL) > maxIssueURL {
			q.Del("body")
			out.URL, out.Paste = base+q.Encode(), true
		}
		return out, nil
	}
	out.Where, out.Paste = "page", true
	if u, err := url.Parse(p.PackageURL); err == nil && u.Scheme == "https" {
		out.URL = p.PackageURL
	}
	return out, nil
}
