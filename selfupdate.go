package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Loomfly replaces itself only when the user presses the button:
//   1. the release file is downloaded and checked against the release's SHA256SUMS.txt;
//   2. the new program is run once with --self-check, so a file this computer can't run never gets installed;
//   3. it takes the place of the current one, which is kept aside;
//   4. this process ends, and the program kept aside runs once more, without a window, to start the new one
//      and watch it. If it stops before showing anything, the old one comes back.

const (
	sumsAsset    = "SHA256SUMS.txt"
	releaseFiles = "https://github.com/AntonioCJ-dev/LoomFly/releases/download/"
	argCheck     = "--self-check"
	argUpdated   = "--updated="
	argFinish    = "--finish-update"
)

// updateAsset is the release file for this system, or "" where Loomfly can't replace itself (macOS keeps
// apps it hasn't notarised in a read-only place, so there the release page is opened instead).
func updateAsset() string {
	switch runtime.GOOS {
	case "windows":
		return "Loomfly.exe"
	case "linux":
		if runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64" {
			return "Loomfly-linux-" + runtime.GOARCH + ".tar.gz"
		}
	}
	return ""
}

func exeSibling(exe, tag string) string {
	ext := filepath.Ext(exe)
	if !strings.EqualFold(ext, ".exe") {
		ext = ""
	}
	return exe[:len(exe)-len(ext)] + "." + tag + ext
}

func ownExe() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	return exe, nil
}

func (m *Manager) canInstallUpdate(assets map[string]string) bool {
	a := updateAsset()
	return a != "" && assets[a] != "" && assets[sumsAsset] != ""
}

func trustedAsset(url string) bool {
	return os.Getenv("LOOMFLY_RELEASES") != "" || strings.HasPrefix(url, releaseFiles)
}

// InstallUpdate puts the latest release in this program's place. The caller then restarts Loomfly. On success
// the operation lock is kept: nothing else may start while Loomfly is about to close.
func (m *Manager) InstallUpdate() (string, error) {
	exe, err := ownExe()
	if err != nil {
		return "", m.Lerr(err, "updateFailed")
	}
	return m.installUpdateAt(exe)
}

func (m *Manager) installUpdateAt(exe string) (version string, err error) {
	r, err := m.AppUpdate(false)
	if err != nil {
		return "", err
	}
	if !r.Available || !r.CanInstall {
		return "", m.Lerr(nil, "updateFailed")
	}
	if !m.op.TryLock() {
		return "", m.Lerr(nil, "busy")
	}
	m.beginTask(m.L("taskAppUpdate", r.Version))
	defer func() {
		m.endTask(err)
		if err != nil {
			m.op.Unlock()
		}
	}()
	fresh := exeSibling(exe, "new")
	_ = os.Remove(fresh)
	// Before downloading anything: can this folder be written at all?
	f, err := os.OpenFile(fresh, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return "", m.Lerr(err, "updateNoWrite", filepath.Dir(exe))
	}
	f.Close()
	defer os.Remove(fresh)

	dir := filepath.Join(m.dataDir, "update")
	_ = os.RemoveAll(dir)
	defer os.RemoveAll(dir)
	asset := updateAsset()
	for _, a := range []string{sumsAsset, asset} {
		if !trustedAsset(r.assets[a]) {
			return "", m.Lerr(nil, "updateFailed")
		}
		if err := m.download(r.assets[a], filepath.Join(dir, a), "Loomfly "+r.Version); err != nil {
			return "", err
		}
	}
	got := filepath.Join(dir, asset)
	if !sumMatches(filepath.Join(dir, sumsAsset), got, asset) {
		return "", m.Lerr(nil, "updateDamaged")
	}
	if err := extractProgram(got, fresh); err != nil {
		return "", m.Lerr(err, "updateDamaged")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, fresh, argCheck, r.Version).Run(); err != nil {
		return "", m.Lerr(err, "updateWontRun")
	}
	if err := swapProgram(exe, fresh); err != nil {
		return "", m.Lerr(err, "updateFailed")
	}
	return r.Version, nil
}

func sumMatches(sums, file, name string) bool {
	list, err := os.ReadFile(sums)
	if err != nil {
		return false
	}
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	have := hex.EncodeToString(h.Sum(nil))
	for _, l := range strings.Split(string(list), "\n") {
		if p := strings.Fields(l); len(p) == 2 && strings.TrimPrefix(p[1], "*") == name {
			return strings.EqualFold(p[0], have)
		}
	}
	return false
}

// extractProgram writes the program inside a release file (an .exe as it is, or a .tar.gz) to dest.
func extractProgram(file, dest string) error {
	in, err := os.Open(file)
	if err != nil {
		return err
	}
	defer in.Close()
	var src io.Reader = in
	if strings.HasSuffix(file, ".tar.gz") {
		gz, err := gzip.NewReader(in)
		if err != nil {
			return err
		}
		tr := tar.NewReader(gz)
		for {
			h, err := tr.Next()
			if err != nil {
				return errors.New("no program inside " + filepath.Base(file))
			}
			if h.Typeflag == tar.TypeReg && filepath.Base(h.Name) == "Loomfly" {
				break
			}
		}
		src = tr
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, src); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// A running program can be renamed but not overwritten on Windows, and an antivirus may hold it for a moment.
func renameRetry(from, to string) (err error) {
	for i := 0; i < 12; i++ {
		if err = os.Rename(from, to); err == nil {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return err
}

func swapProgram(exe, fresh string) error {
	old := exeSibling(exe, "old")
	_ = os.Remove(old)
	if err := renameRetry(exe, old); err != nil {
		return err
	}
	if err := renameRetry(fresh, exe); err != nil {
		_ = renameRetry(old, exe)
		return err
	}
	return nil
}

func readyFile(dataDir string) string { return filepath.Join(dataDir, "update-ready") }

// finishUpdate leaves the restart to a separate process. This one must end first: while it lives, its
// WebView2 can keep the new window from drawing.
func finishUpdate(exe, dataDir string) {
	c := exec.Command(exeSibling(exe, "old"), argFinish, exe, dataDir)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if c.Start() != nil {
		restartUpdated(exe, dataDir, time.Minute)
	}
}

// restartUpdated starts the program that took this one's place and stays until it has drawn its first page.
// If it fails, the previous program is put back and started.
func restartUpdated(exe, dataDir string, wait time.Duration) (ok bool) {
	ready := readyFile(dataDir)
	_ = os.Remove(ready)
	defer os.Remove(ready)
	start := func(how string) (*exec.Cmd, error) {
		c := exec.Command(exe, argUpdated+how)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		return c, c.Start()
	}
	back := func() bool {
		old := exeSibling(exe, "old")
		bad := exeSibling(exe, "new")
		_ = os.Remove(bad)
		if !fileExists(old) || renameRetry(exe, bad) != nil {
			return false
		}
		_ = renameRetry(old, exe)
		_ = os.Remove(bad)
		_, _ = start("failed")
		return false
	}
	cmd, err := start("ok")
	if err != nil {
		return back()
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	limit := time.After(wait)
	for {
		select {
		case err := <-exited:
			if err != nil && !fileExists(ready) {
				return back()
			}
			return true
		case <-limit: // slow, but alive
			return true
		case <-time.After(200 * time.Millisecond):
			if b, err := os.ReadFile(ready); err == nil && string(b) == strconv.Itoa(cmd.Process.Pid) {
				return true
			}
		}
	}
}

// updateDone runs when an updated Loomfly has shown its first page: it tells the previous one, which is
// waiting, and removes it.
func updateDone(exe, dataDir string) {
	ready := readyFile(dataDir)
	defer os.Remove(ready)
	_ = os.WriteFile(ready, []byte(strconv.Itoa(os.Getpid())), 0o644)
	old := exeSibling(exe, "old")
	for i := 0; i < 60 && fileExists(old); i++ {
		if os.Remove(old) == nil {
			return
		}
		time.Sleep(time.Second)
	}
}

// parseUpdateArgs handles the arguments Loomfly gives itself. check is true for --self-check runs.
func parseUpdateArgs(args []string) (check, checkOK bool, updated string) {
	for i, a := range args {
		if a == argCheck {
			return true, i+1 < len(args) && args[i+1] == appVersion, ""
		}
		if v, ok := strings.CutPrefix(a, argUpdated); ok && (v == "ok" || v == "failed") {
			updated = v
		}
	}
	return false, false, updated
}
