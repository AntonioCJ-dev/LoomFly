package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type fsEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Game bool   `json:"game"` // this folder is a valid game folder
}

type fsListing struct {
	Path    string    `json:"path"`
	Parent  string    `json:"parent"`
	IsGame  bool      `json:"isGame"`
	Dirs    []fsEntry `json:"dirs"`
	Files   []fsEntry `json:"files,omitempty"` // projects and DLLs, when choosing a mod
	Places  []fsEntry `json:"places"`
	Missing bool      `json:"missing,omitempty"`
}

func hasNativePicker() bool { return runtime.GOOS == "windows" }

// browseDir lists the folders in p (the home folder if empty) for the in-app folder browser.
// With files, it lists what a mod can be linked by too.
// Hidden folders are skipped except the ones games live under (.steam, .local, .var…).
func browseDir(gameID, p string, files bool) fsListing {
	home, _ := os.UserHomeDir()
	if p == "" {
		p = home
	}
	p = filepath.Clean(p)
	out := fsListing{Path: p, Dirs: []fsEntry{}}
	if np, err := NormalizeGamePathFor(gameID, p); err == nil && np == p {
		out.IsGame = true
	}
	if par := filepath.Dir(p); par != p {
		out.Parent = par
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		out.Missing = true
	}
	keepHidden := map[string]bool{".steam": true, ".local": true, ".var": true, ".wine": true, ".config": true}
	for _, e := range entries {
		name := e.Name()
		full := filepath.Join(p, name)
		isDir := e.IsDir()
		if !isDir && e.Type()&os.ModeSymlink != 0 {
			isDir = dirExists(full)
		}
		if ext := strings.ToLower(filepath.Ext(name)); files && !isDir && (ext == ".dll" || ext == ".csproj") {
			out.Files = append(out.Files, fsEntry{Name: name, Path: full})
		}
		if !isDir || (strings.HasPrefix(name, ".") && !keepHidden[name]) {
			continue
		}
		_, gerr := NormalizeGamePathFor(gameID, full)
		out.Dirs = append(out.Dirs, fsEntry{Name: name, Path: full, Game: gerr == nil})
	}
	sort.Slice(out.Dirs, func(i, j int) bool {
		if out.Dirs[i].Game != out.Dirs[j].Game {
			return out.Dirs[i].Game
		}
		return strings.ToLower(out.Dirs[i].Name) < strings.ToLower(out.Dirs[j].Name)
	})
	place := func(name, path string) {
		if dirExists(path) {
			out.Places = append(out.Places, fsEntry{Name: name, Path: path})
		}
	}
	place("~", home)
	for _, lib := range steamLibrariesForBrowse() {
		place("Steam", filepath.Join(lib, "steamapps", "common"))
	}
	place("Games", filepath.Join(home, "Games"))
	if runtime.GOOS == "darwin" {
		place("Applications", "/Applications")
	}
	if runtime.GOOS != "windows" {
		for _, mnt := range []string{"/mnt", "/media", "/run/media", "/Volumes"} {
			place(filepath.Base(mnt), mnt)
		}
	}
	return out
}
