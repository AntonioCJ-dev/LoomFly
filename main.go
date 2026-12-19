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

const appTitle = "Loomfly · Gestor de mods de Hollow Knight: Silksong"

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
func forwardToRunning(dataDir, ext string) bool {
	var inf instanceInfo
	if !readJSON(filepath.Join(dataDir, "instance.json"), &inf) || inf.Addr == "" {
		return false
	}
	body, _ := json.Marshal(map[string]string{"url": ext})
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
	dataDir := appDataDir()
	_ = os.MkdirAll(dataDir, 0o755)
	ext := ""
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(strings.ToLower(a), "ror2mm://") {
			ext = a
		}
	}
	if forwardToRunning(dataDir, ext) {
		return
	}
	m := NewManager(dataDir)
	tb := make([]byte, 24)
	_, _ = rand.Read(tb)
	s := &Server{m: m, token: hex.EncodeToString(tb)}
	url, err := s.Start()
	if err != nil {
		fatal(m.L("startFailed") + ": " + err.Error())
		return
	}
	inst := filepath.Join(dataDir, "instance.json")
	_ = writeJSON(inst, instanceInfo{Addr: s.addr, Token: s.token, PID: os.Getpid()})
	defer os.Remove(inst)
	if ext != "" {
		go func() { time.Sleep(1500 * time.Millisecond); s.handleExternalURL(ext) }()
	}
	runWindow(url, s)
}
