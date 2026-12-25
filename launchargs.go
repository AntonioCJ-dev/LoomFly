package main

import (
	"net/url"
	"os/exec"
	"strings"
	"time"
	"unicode"
)

// Launch options belong to a profile and go to the game as they are, like the ones in Steam's properties.

const maxArgs = 500

// splitArgs separates options by spaces, except inside double quotes.
func splitArgs(s string) []string {
	out, cur, quoted, any := []string{}, strings.Builder{}, false, false
	for _, r := range s {
		switch {
		case r == '"':
			quoted, any = !quoted, true
		case unicode.IsSpace(r) && !quoted:
			if any {
				out = append(out, cur.String())
			}
			cur.Reset()
			any = false
		default:
			cur.WriteRune(r)
			any = true
		}
	}
	if any {
		out = append(out, cur.String())
	}
	return out
}

func (m *Manager) launchArgs() []string {
	if p := m.spaceProfile(); p != nil {
		return splitArgs(p.Args)
	}
	return nil
}

func (m *Manager) SetProfileArgs(name, args string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.profileIndex(name)
	if i < 0 {
		return m.Lerr(nil, "profileNotFound")
	}
	args = strings.Join(strings.Fields(args), " ")
	if len(args) > maxArgs || strings.Count(args, `"`)%2 != 0 {
		return m.Lerr(nil, "argsBad")
	}
	m.profiles[i].Args = args
	m.saveProfiles()
	return nil
}

// launchSteam starts a game through Steam. Steam's own program takes the options without asking; its links ask
// the user to confirm them.
func launchSteam(appID string, args []string) error {
	if len(args) == 0 {
		return OpenURL("steam://rungameid/" + appID)
	}
	if exe := steamProgram(); exe != "" {
		cmd := exec.Command(exe, append([]string{"-applaunch", appID}, args...)...)
		if err := cmd.Start(); err == nil {
			go func() { _ = cmd.Wait() }()
			return nil
		}
	}
	q := make([]string, len(args))
	for i, a := range args {
		if q[i] = a; strings.ContainsAny(a, " \t") {
			q[i] = `"` + a + `"`
		}
	}
	return OpenURL("steam://run/" + appID + "//" + url.PathEscape(strings.Join(q, " ")) + "/")
}

// DuplicateProfile copies a profile with whatever it has of its own.
func (m *Manager) DuplicateProfile(name, as string) (string, error) {
	made := ""
	err := m.run(m.L("taskSpaces"), func() error {
		i := m.profileIndex(name)
		if i < 0 {
			return m.Lerr(nil, "profileNotFound")
		}
		from := m.profiles[i]
		p := from
		p.Name, p.ID, p.Created = m.uniqueProfileName(as), "", time.Now()
		p.Mods = append([]string{}, from.Mods...)
		if from.OwnSaves || from.OwnConfig {
			if m.isRunning() {
				return m.Lerr(nil, "closeGameFirst")
			}
			if err := m.settleSpaces(); err != nil {
				return err
			}
			p.ID = newID()
			for kind, has := range map[string]bool{spaceSaves: from.OwnSaves, spaceConfig: from.OwnConfig} {
				if !has {
					continue
				}
				src := m.spaceStore(from.ID, kind)
				files := listFiles(src)
				if s := m.readSpaces()[kind]; s != nil && s.At == from.ID {
					src, files = m.spaceLive(kind)
				}
				if err := storeFiles(src, files, m.spaceStore(p.ID, kind)); err != nil {
					return m.Lerr(err, map[string]string{spaceSaves: "spaceSavesFailed", spaceConfig: "spaceConfigFailed"}[kind])
				}
			}
		}
		m.profiles = append(m.profiles, Profile{})
		copy(m.profiles[i+2:], m.profiles[i+1:])
		m.profiles[i+1] = p
		made = p.Name
		m.saveProfiles()
		return nil
	})
	return made, err
}
