package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// When the window's page crashes, hangs or never loads, Loomfly gets it back by itself: it reloads the page, then
// starts again, and then starts again with a clean browser folder. What happened is written in loomfly.log.

const (
	failBrowser  = 0 // COREWEBVIEW2_PROCESS_FAILED_KIND
	failRenderer = 1
	failHung     = 2

	rescueNone = iota
	rescueReload
	rescueRestart
	rescueGiveUp
)

const (
	argRescued   = "--rescued="
	rescueLevels = 2   // restarts in a row
	slowAfter    = 6   // seconds
	stuckAfter   = 30  // a disk that is very busy can take long
	answerIn     = 8   // for a page that seems to hang
	calmAfter    = 300 // with the page there, what happened before no longer counts
)

type rescue struct {
	level   int // how many restarts have been needed to get here
	secs    int // since the start, counted by ticks: a computer that sleeps doesn't count
	loading int // seconds without a page
	up      bool
	upSince int
	reloads int
	hung    int // seconds waiting for the answer of a page that seems to hang (0 = not waiting)
}

// pageUp is called when the page asks for something: it is alive.
func (r *rescue) pageUp() {
	if !r.up {
		r.up, r.upSince = true, r.secs
	}
	r.loading, r.hung = 0, 0
}

// asking says if the page has to be asked whether it is alive.
func (r *rescue) asking() bool { return r.hung > 0 }

func (r *rescue) slow() bool { return !r.up && r.loading > slowAfter }

// tick is called each second.
func (r *rescue) tick() int {
	r.secs++
	if r.up {
		if r.hung > 0 {
			if r.hung++; r.hung > answerIn {
				return r.restart() // reloading it does nothing
			}
			return rescueNone
		}
		if r.secs-r.upSince > calmAfter {
			r.level, r.reloads = 0, 0
		}
		return rescueNone
	}
	if r.loading++; r.loading < stuckAfter {
		return rescueNone
	}
	r.loading = 0
	if r.reloads == 0 {
		return r.reload()
	}
	return r.restart()
}

func (r *rescue) reload() int {
	r.up, r.loading, r.hung = false, 0, 0
	r.reloads++
	return rescueReload
}

func (r *rescue) restart() int {
	r.up, r.loading, r.hung = false, 0, 0
	if r.level >= rescueLevels {
		return rescueGiveUp
	}
	return rescueRestart
}

// failed says what to do when WebView2 tells that one of its processes has failed.
func (r *rescue) failed(kind int) int {
	switch kind {
	case failBrowser:
		return r.restart()
	case failHung: // told only once, and it may just be busy: the page is asked, and tick decides
		if r.up && r.hung == 0 {
			r.hung = 1
		}
		return rescueNone
	case failRenderer:
	default:
		return rescueNone
	}
	if r.reloads >= 2 {
		return r.restart()
	}
	return r.reload()
}

func parseRescued(args []string) int {
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, argRescued); ok {
			if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= rescueLevels {
				return n
			}
		}
	}
	return 0
}

// webviewFolder gives the folder for the window's browser. From the second restart on it is a new one, as the
// trouble may be in what the old one keeps (only caches: the settings are Loomfly's).
func webviewFolder(dataDir string, level int, wait time.Duration) string {
	dir := filepath.Join(dataDir, "webview")
	left, _ := filepath.Glob(filepath.Join(dataDir, "webview-[0-9]*"))
	for _, d := range left {
		_ = os.RemoveAll(d)
	}
	if level < rescueLevels || !dirExists(dir) {
		return dir
	}
	old := dir + "-old"
	for end := time.Now().Add(wait); ; time.Sleep(200 * time.Millisecond) {
		_ = os.RemoveAll(old)
		if os.Rename(dir, old) == nil {
			return dir
		}
		if time.Now().After(end) { // a browser that doesn't end still has it
			return fmt.Sprintf("%s-%d", dir, os.Getpid())
		}
	}
}
