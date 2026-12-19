package main

import (
	"fmt"
	"strings"
)

// Backend messages (errors, progress, task log). Templates use {0}, {1}… so translations can reorder arguments.
var backendDicts = map[string]map[string]string{}

func registerLang(code string, d map[string]string) { backendDicts[code] = d }

// L translates a backend message into the language chosen in the UI (English fallback).
func (m *Manager) L(key string, args ...any) string {
	lang := m.settings.Language
	s, ok := backendDicts[lang][key]
	if !ok {
		s, ok = backendDicts["en"][key]
		if !ok {
			s = key
		}
	}
	for i, a := range args {
		s = strings.ReplaceAll(s, fmt.Sprintf("{%d}", i), fmt.Sprint(a))
	}
	return s
}

// Lerr builds an error from a message key, optionally wrapping a cause.
func (m *Manager) Lerr(cause error, key string, args ...any) error {
	if cause != nil {
		return fmt.Errorf("%s: %w", m.L(key, args...), cause)
	}
	return fmt.Errorf("%s", m.L(key, args...))
}
