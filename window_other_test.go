//go:build linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// On the Steam Deck, browsers are Flatpaks: another name, and they can only write in a folder of their own.
func TestAppBrowserFlatpak(t *testing.T) {
	home, data := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("LOOMFLY_BROWSER", "")
	if exe, _ := appBrowser(data); exe != "" {
		t.Skip("this computer has a Flatpak browser for everyone: ", exe)
	}
	bin := filepath.Join(home, ".local/share/flatpak/exports/bin")
	os.MkdirAll(bin, 0o755)
	fp := filepath.Join(bin, "com.google.Chrome")
	os.WriteFile(fp, []byte("#!/bin/sh\n"), 0o755)
	exe, profile := appBrowser(data)
	if exe != fp || profile != filepath.Join(home, ".var/app/com.google.Chrome/loomfly") {
		t.Fatal(exe, profile)
	}
	// one installed the usual way goes first, with Loomfly's own folder
	usual := filepath.Join(os.Getenv("PATH"), "brave-browser")
	os.WriteFile(usual, []byte("#!/bin/sh\n"), 0o755)
	if exe, profile = appBrowser(data); exe != usual || profile != filepath.Join(data, "window") {
		t.Fatal(exe, profile)
	}
}
