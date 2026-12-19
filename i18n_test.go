package main

import (
	"regexp"
	"testing"
)

func TestBackendTranslationsComplete(t *testing.T) {
	ph := regexp.MustCompile(`\{\d\}`)
	en := backendDicts["en"]
	for lang, d := range backendDicts {
		for k, v := range en {
			tr, ok := d[k]
			if !ok {
				t.Errorf("%s: missing key %q", lang, k)
				continue
			}
			a, b := ph.FindAllString(v, -1), ph.FindAllString(tr, -1)
			if len(a) != len(b) {
				t.Errorf("%s: %q placeholders %v vs %v", lang, k, a, b)
			}
		}
		for k := range d {
			if _, ok := en[k]; !ok {
				t.Errorf("%s: extra key %q", lang, k)
			}
		}
	}
	if len(backendDicts) != 10 {
		t.Errorf("expected 10 languages, got %d", len(backendDicts))
	}
}
