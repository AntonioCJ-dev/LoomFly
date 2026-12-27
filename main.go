package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// appVersion is overridden at build time: -ldflags "-X main.appVersion=1.2.3"
var appVersion = "dev"

const appTitle = "Loomfly · Hollow Knight & Silksong Mod Manager"

type instanceInfo struct {
	Addr  string `json:"addr"`
	Token string `json:"token"`
	PID   int    `json:"pid"`
}

func appDataDir() string {
	if d := os.Getenv("LOOMFLY_DATA"); d != "" {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "Loomfly")
}

func platformName() string { return runtime.GOOS }

// forwardToRunning hands a ror2mm:// link (or just a focus request) to an already-open Loomfly.
func forwardToRunning(dataDir, ext, play string) bool {
	var inf instanceInfo
	if !readJSON(filepath.Join(dataDir, "instance.json"), &inf) || inf.Addr == "" {
		return false
	}
	body, _ := json.Marshal(map[string]string{"url": ext, "play": play})
	req, _ := http.NewRequest("POST", "http://"+inf.Addr+"/api/external", bytes.NewReader(body))
	req.Header.Set("X-Token", inf.Token)
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == 200
}

func main() {
	check, good, updated := parseUpdateArgs(os.Args[1:])
	if check {
		if !good {
			os.Exit(3)
		}
		return
	}
	if a := os.Args; len(a) == 4 && a[1] == argFinish {
		time.Sleep(700 * time.Millisecond) // the closed window's browser lets go of its files
		restartUpdated(a[2], a[3], time.Minute)
		return
	}
	if a := os.Args; len(a) == 2 && a[1] == argLocalLow {
		sayLocalLow()
		return
	}
	if a := os.Args; len(a) == 4 && a[1] == argOwnPlay {
		runOwnPlay(appDataDir(), a[2], a[3])
		return
	}
	if a := os.Args; len(a) > 2 && a[1] == argSteam {
		os.Exit(runUnderSteam(appDataDir(), a[2:]))
	}
	cleanSteamEnv()
	deck = lookDeck()
	exe, _ := ownExe() // before an update renames the file
	dataDir := appDataDir()
	_ = os.MkdirAll(dataDir, 0o755)
	ext := ""
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(strings.ToLower(a), "ror2mm://") {
			ext = a
		}
	}
	play := parsePlayArg(os.Args[1:])
	if forwardToRunning(dataDir, ext, play) {
		return
	}
	startWindowLog(dataDir)
	windowLog("Loomfly %s, %s", appVersion, strings.Join(os.Args[1:], " "))
	recoverSaves(dataDir)
	m := NewManager(dataDir)
	if runtime.GOOS == "linux" {
		_ = writeSteamScript(dataDir, exe)
	}
	tb := make([]byte, 24)
	_, _ = rand.Read(tb)
	s := &Server{m: m, token: hex.EncodeToString(tb), updated: updated, rescued: parseRescued(os.Args[1:])}
	if updated == "ok" {
		s.onReady = func() { updateDone(exe, dataDir) }
	}
	url, err := s.Start()
	if err != nil {
		fatal(m.L("startFailed") + ": " + err.Error())
		return
	}
	inst := filepath.Join(dataDir, "instance.json")
	_ = writeJSON(inst, instanceInfo{Addr: s.addr, Token: s.token, PID: os.Getpid()})
	if play != "" {
		m.requestPlay(play)
	}
	stop := make(chan struct{})
	go m.trackPlay(stop)
	go m.watchDev(stop)
	if ext != "" {
		go func() { time.Sleep(1500 * time.Millisecond); s.handleExternalURL(ext) }()
	}
	runWindow(url, s)
	windowLog("closed")
	close(stop)
	_ = os.Remove(inst)
	if s.restart.Load() {
		finishUpdate(exe, dataDir)
	}
}
