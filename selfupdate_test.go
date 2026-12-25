package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSelfUpdate(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the fake programs are shell scripts")
	}
	defer func(v string) { appVersion = v }(appVersion)
	appVersion = "2.3.0"
	good := "#!/bin/sh\n[ \"$1\" = --self-check ] && [ \"$2\" = 2.4.0 ]\n"
	pack := func(prog string) []byte {
		d := t.TempDir()
		_ = os.MkdirAll(filepath.Join(d, "Loomfly"), 0o755)
		_ = os.WriteFile(filepath.Join(d, "Loomfly", "Loomfly"), []byte(prog), 0o755)
		out, err := exec.Command("tar", "-C", d, "-czf", "-", "Loomfly").Output()
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for name, c := range map[string]struct {
		prog, sum string
		readonly  bool
		want      string // backend message key, "" = updated
	}{
		"good":     {prog: good},
		"damaged":  {prog: good, sum: strings.Repeat("0", 64), want: "updateDamaged"},
		"unlisted": {prog: good, sum: "-", want: "updateDamaged"},
		"wont run": {prog: "#!/bin/sh\nexit 1\n", want: "updateWontRun"},
		"no write": {prog: good, readonly: true, want: "updateNoWrite"},
	} {
		t.Run(name, func(t *testing.T) {
			tgz := pack(c.prog)
			sum := sha256.Sum256(tgz)
			line := hex.EncodeToString(sum[:]) + "  " + updateAsset()
			if c.sum == "-" {
				line = "abc  other.zip"
			} else if c.sum != "" {
				line = c.sum + "  " + updateAsset()
			}
			mux := http.NewServeMux()
			srv := httptest.NewServer(mux)
			defer srv.Close()
			mux.HandleFunc("/a", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(tgz) })
			mux.HandleFunc("/s", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, line) })
			mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprintf(w, `{"tag_name":"v2.4.0","assets":[{"name":%q,"browser_download_url":"%s/a"},{"name":"SHA256SUMS.txt","browser_download_url":"%s/s"}]}`, updateAsset(), srv.URL, srv.URL)
			})
			t.Setenv("LOOMFLY_RELEASES", srv.URL+"/latest")
			m := NewManager(t.TempDir())
			dir := t.TempDir()
			exe := filepath.Join(dir, "Loomfly")
			_ = os.WriteFile(exe, []byte("current"), 0o755)
			if c.readonly {
				exe = filepath.Join(dir, "gone", "Loomfly") // root ignores permissions: a missing folder fails the same way
			}
			v, err := m.installUpdateAt(exe)
			if c.want == "" {
				b, _ := os.ReadFile(exe)
				o, _ := os.ReadFile(exeSibling(exe, "old"))
				if err != nil || v != "2.4.0" || string(b) != c.prog || string(o) != "current" {
					t.Fatalf("%v %q now=%q old=%q", err, v, b, o)
				}
				if m.op.TryLock() {
					t.Error("other operations may start while restarting")
				}
				return
			}
			if want := m.L(c.want, filepath.Dir(exe)); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("got %v, want %q", err, want)
			}
			if b, _ := os.ReadFile(filepath.Join(dir, "Loomfly")); string(b) != "current" {
				t.Errorf("the program changed: %q", b)
			}
			if l, _ := os.ReadDir(dir); len(l) != 1 {
				t.Errorf("leftovers: %v", l)
			}
			if !m.op.TryLock() {
				t.Error("still busy after failing")
			}
		})
	}
	if trusted := trustedAsset("https://github.com/someone/else/releases/download/x"); trusted {
		t.Error("another repository's file is trusted")
	}
	if exeSibling(`C:\x\Loomfly (1).exe`, "old") != `C:\x\Loomfly (1).old.exe` || exeSibling("/a.b/Loomfly", "new") != "/a.b/Loomfly.new" {
		t.Error("names")
	}
}
