package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A window whose page has loaded, n seconds after the start.
func loaded() *rescue { r := &rescue{}; r.tick(); r.pageUp(); return r }

func TestRescuePageThatCrashes(t *testing.T) {
	r := loaded()
	if a := r.failed(failRenderer); a != rescueReload {
		t.Error(a)
	}
	r.pageUp()
	if a := r.failed(failRenderer); a != rescueReload {
		t.Error(a)
	}
	r.pageUp()
	if a := r.failed(failRenderer); a != rescueRestart { // reloading isn't enough
		t.Error(a)
	}
	// long after, it is a new matter
	r = loaded()
	r.failed(failRenderer)
	r.failed(failRenderer)
	for i := 0; i < 400; i++ {
		r.pageUp()
		r.tick()
	}
	if a := r.failed(failRenderer); a != rescueReload {
		t.Error(a)
	}
}

func TestRescueHungPage(t *testing.T) {
	r := loaded()
	if a := r.failed(failHung); a != rescueNone || !r.asking() { // it may just be busy: it is asked
		t.Error(a)
	}
	r.tick()
	r.pageUp() // it answers
	for i := 0; i < 100; i++ {
		if a := r.tick(); a != rescueNone || r.asking() {
			t.Fatal("a page that answered was reloaded")
		}
	}
	// WebView2 says it only once, so nothing else comes. Reloading a hung page does nothing (tried): start again
	r.failed(failHung)
	for i := 1; i <= 10; i++ {
		if a := r.tick(); a == rescueRestart {
			return
		} else if a != rescueNone {
			t.Fatal(a)
		}
	}
	t.Error("still hung")
}

func TestRescueBrowserGone(t *testing.T) {
	for kind, want := range map[int]int{failBrowser: rescueRestart, 6: rescueNone, 4: rescueNone} { // Edge restarts the helpers itself
		if a := loaded().failed(kind); a != want {
			t.Errorf("%d: %d", kind, a)
		}
	}
	r := loaded()
	r.level = rescueLevels
	if a := r.failed(failBrowser); a != rescueGiveUp { // never for ever
		t.Error(a)
	}
}

func TestRescuePageThatNeverLoads(t *testing.T) {
	r := &rescue{}
	got := []int{}
	for i := 0; i < 200 && len(got) < 3; i++ {
		if a := r.tick(); a != rescueNone {
			got = append(got, a)
		}
		if i == slowAfter+1 && !r.slow() {
			t.Error("nothing says that it is taking long")
		}
	}
	if len(got) < 2 || got[0] != rescueReload || got[1] != rescueRestart {
		t.Error(got)
	}
	r = loaded()
	for i := 0; i < 200; i++ {
		if a := r.tick(); a != rescueNone || r.slow() {
			t.Fatal("a page that is there was reloaded")
		}
	}
}

func TestRescueArgs(t *testing.T) {
	if n := parseRescued([]string{"x", argRescued + "2"}); n != 2 {
		t.Error(n)
	}
	for _, a := range [][]string{nil, {argRescued + "x"}, {argRescued + "-1"}, {argRescued + "99"}} {
		if n := parseRescued(a); n != 0 {
			t.Error(a, n)
		}
	}
}

func TestWebviewFolder(t *testing.T) {
	d := t.TempDir()
	put(t, filepath.Join(d, "webview", "EBWebView", "a"), "1")
	put(t, filepath.Join(d, "webview-77", "b"), "left by another rescue")
	if p := webviewFolder(d, 1, time.Second); p != filepath.Join(d, "webview") || !fileExists(filepath.Join(p, "EBWebView", "a")) {
		t.Error("the first restart keeps it")
	}
	if dirExists(filepath.Join(d, "webview-77")) {
		t.Error("leftovers stay")
	}
	if p := webviewFolder(d, 2, time.Second); p != filepath.Join(d, "webview") || dirExists(p) || get(filepath.Join(d, "webview-old", "EBWebView", "a")) != "1" {
		t.Error("the second one starts clean and keeps the old one for a look")
	}
	put(t, filepath.Join(d, "webview", "c"), "newer")
	if webviewFolder(d, 2, time.Second); get(filepath.Join(d, "webview-old", "c")) != "newer" {
		t.Error("only the last one is kept")
	}
	_ = os.RemoveAll(d)
}
