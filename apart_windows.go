//go:build windows

package main

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Windows takes the folders of a user from the registry, where most are written as %USERPROFILE%\…, and that is
// read in each program with its own variables. AppData\LocalLow isn't in the list, so it is always the user's.
// While a profile's game is open Loomfly adds it, with the same place it already has: nothing changes for any
// program, except for one that is started with another USERPROFILE.
const (
	userFolders = `Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`
	lowName     = "{A520A1A4-1780-4FF6-BD18-167343C5AF16}"
	lowValue    = `%USERPROFILE%\AppData\LocalLow`
)

func apartHome(root, usual, store string) ([]string, error) {
	if err := apartTree(root, apartTop(usual), usual, store); err != nil {
		return nil, err
	}
	if err := listLocalLow(); err != nil {
		return nil, err
	}
	env := []string{"USERPROFILE=" + root}
	// Never on trust: a copy of Loomfly started in the same way as the game says which folder it is given.
	exe, err := ownExe()
	if err != nil {
		return nil, err
	}
	c := exec.Command(exe, argLocalLow)
	c.Env = append(os.Environ(), env...)
	out, err := c.Output()
	if want := filepath.Join(root, "AppData", "LocalLow"); err != nil || !strings.EqualFold(filepath.Clean(string(out)), want) {
		return nil, &os.PathError{Op: "redirect", Path: string(out), Err: os.ErrInvalid}
	}
	return env, nil
}

func sayLocalLow() {
	p, _ := windows.KnownFolderPath(windows.FOLDERID_LocalAppDataLow, windows.KF_FLAG_DONT_VERIFY)
	_, _ = os.Stdout.WriteString(p)
}

func listLocalLow() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, userFolders, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if v, _, err := k.GetStringValue(lowName); err == nil {
		if strings.EqualFold(v, lowValue) {
			return nil
		}
		return os.ErrExist // somebody has moved it
	}
	return k.SetExpandStringValue(lowName, lowValue)
}

// apartOver takes the entry away, unless the other game is being played like this too.
func apartOver(spaces string) {
	for _, g := range builtinGames {
		if info, err := os.Stat(filepath.Join(spaces, g.ID, "session.json")); err == nil && time.Since(info.ModTime()) < ownBeatMax && fileExists(filepath.Join(spaces, g.ID, "apart")) {
			return
		}
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, userFolders, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if v, _, err := k.GetStringValue(lowName); err == nil && strings.EqualFold(v, lowValue) {
		_ = k.DeleteValue(lowName)
	}
}

// makeLink makes a junction, which unlike a symbolic link needs no permission. Files, and what already is a link
// (Windows keeps some for old programs), are left out.
func makeLink(target, p string) error {
	info, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if !info.IsDir() || isLink(info.Mode()) {
		return os.ErrInvalid
	}
	if err := os.Mkdir(p, 0o755); err != nil {
		return err
	}
	if err := junction(target, p); err != nil {
		_ = os.Remove(p)
		return &os.PathError{Op: "junction", Path: p, Err: err}
	}
	return nil
}

func junction(target, p string) error {
	sub, show := utf16.Encode([]rune(`\??\`+target)), utf16.Encode([]rune(target))
	name, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	le := binary.LittleEndian
	b := le.AppendUint32(nil, windows.IO_REPARSE_TAG_MOUNT_POINT)
	for _, n := range []int{8 + 2*(len(sub)+1+len(show)+1), 0, 0, 2 * len(sub), 2 * (len(sub) + 1), 2 * len(show)} {
		b = le.AppendUint16(b, uint16(n))
	}
	for _, s := range [][]uint16{sub, show} {
		for _, c := range append(s, 0) {
			b = le.AppendUint16(b, c)
		}
	}
	var got uint32
	return windows.DeviceIoControl(h, windows.FSCTL_SET_REPARSE_POINT, &b[0], uint32(len(b)), nil, 0, &got, nil)
}
