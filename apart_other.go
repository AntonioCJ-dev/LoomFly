//go:build !windows

package main

import "os"

func makeLink(target, p string) error { return os.Symlink(target, p) }

func apartHome(_, _, _ string) ([]string, error) { return nil, os.ErrInvalid }

func sayLocalLow() {}

func apartOver(string) {}
