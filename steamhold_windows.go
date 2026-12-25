//go:build windows

package main

import (
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func steamLib(gameDir string) string {
	l, _ := filepath.Glob(filepath.Join(gameDir, "*_Data", "Plugins", "x86_64", "steam_api64.dll"))
	if len(l) == 0 {
		return ""
	}
	return l[0]
}

func canHoldSteam(gameDir string) bool { return steamLib(gameDir) != "" }

// holdSteam connects this process to Steam as part of the game, with the library the game itself brings. Steam
// considers the game open until every process connected like this has ended. If Steam is closed it is opened.
func holdSteam(gameDir, appID string, wait time.Duration) (func(), bool) {
	_ = os.Setenv("SteamAppId", appID)
	_ = os.Setenv("SteamGameId", appID)
	dll, err := windows.LoadDLL(steamLib(gameDir))
	if err != nil {
		return nil, false
	}
	connect := func() bool {
		if p, err := dll.FindProc("SteamAPI_InitFlat"); err == nil {
			var msg [1024]byte
			r, _, _ := p.Call(uintptr(unsafe.Pointer(&msg[0])))
			return int32(r) == 0
		}
		for _, n := range []string{"SteamAPI_InitSafe", "SteamAPI_Init"} {
			if p, err := dll.FindProc(n); err == nil {
				r, _, _ := p.Call()
				return r&0xff != 0
			}
		}
		return false
	}
	for end, asked := time.Now().Add(wait), false; ; time.Sleep(time.Second) {
		if connect() {
			return func() {
				if p, err := dll.FindProc("SteamAPI_Shutdown"); err == nil {
					_, _, _ = p.Call()
				}
			}, true
		}
		if time.Now().After(end) {
			return nil, false
		}
		if !asked {
			asked = true
			_ = OpenURL("steam://open/games")
		}
	}
}
