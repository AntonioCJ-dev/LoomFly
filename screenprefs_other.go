//go:build !windows

package main

// Elsewhere the dialog says that the game may remember it.

var readScreenPrefs = func(string) map[string]uint32 { return nil }

var writeScreenPrefs = func(string, map[string]uint32) error { return nil }
