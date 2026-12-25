package main

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

func screenKey(game string) string {
	return `Software\Team Cherry\` + GetGameConfig(game).TeamCherryDir
}

var readScreenPrefs = func(game string) map[string]uint32 {
	k, err := registry.OpenKey(registry.CURRENT_USER, screenKey(game), registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	names, _ := k.ReadValueNames(-1)
	out := map[string]uint32{}
	for _, n := range names {
		if strings.HasPrefix(n, "Screenmanager ") {
			if v, t, err := k.GetIntegerValue(n); err == nil && t == registry.DWORD {
				out[n] = uint32(v)
			}
		}
	}
	return out
}

var writeScreenPrefs = func(game string, values map[string]uint32) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, screenKey(game), registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	names, _ := k.ReadValueNames(-1)
	for _, n := range names { // what the options added
		if _, had := values[n]; !had && strings.HasPrefix(n, "Screenmanager ") {
			_ = k.DeleteValue(n)
		}
	}
	for n, v := range values {
		if strings.HasPrefix(n, "Screenmanager ") {
			if err := k.SetDWordValue(n, v); err != nil {
				return err
			}
		}
	}
	return nil
}
