package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func listOf(version string) string {
	return fmt.Sprintf(`[{"name":"Mod","full_name":"Ana-Mod","owner":"Ana","versions":[{"version_number":%q}]}]`, version)
}

func newestOf(c *Catalog) string {
	if p := c.Get("Ana-Mod"); p != nil {
		return p.Latest().VersionNumber
	}
	return ""
}

func catalogAt(t *testing.T, h http.HandlerFunc) *Catalog {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := NewCatalogForGame(t.TempDir(), GameSilksong, BackendBepInEx, srv.URL, "")
	c.tr = func(cause error, key string, args ...any) error { return fmt.Errorf("%s %v", key, cause) }
	return c
}

// Thunderstore's shared copy can be an hour old and still be served as good.
func TestRefreshGoesRoundTheSharedCopy(t *testing.T) {
	c := catalogAt(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "" {
			fmt.Fprint(w, listOf("1.0.0"))
			return
		}
		fmt.Fprint(w, listOf("1.1.0"))
	})
	if err := c.Refresh(); err != nil || newestOf(c) != "1.1.0" {
		t.Fatalf("got %q, %v", newestOf(c), err)
	}
}

func TestRefreshSettlesForTheSharedCopy(t *testing.T) {
	c := catalogAt(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, listOf("1.0.0"))
	})
	if err := c.Refresh(); err != nil || newestOf(c) != "1.0.0" {
		t.Fatalf("got %q, %v", newestOf(c), err)
	}
}

func TestRefreshKeepsTheListItHas(t *testing.T) {
	for _, bad := range []string{`[]`, `null`, `<html>`, listOf("2.0.0")[:20]} {
		c := catalogAt(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, bad) })
		old := time.Now().Add(-72 * time.Hour)
		_ = c.load([]byte(listOf("1.0.0")), old)
		if err := c.Refresh(); err == nil {
			t.Errorf("%s: no error", bad)
		}
		if newestOf(c) != "1.0.0" || !c.Fetched().Equal(old) {
			t.Errorf("%s: the list was lost", bad)
		}
	}
}

func TestRefreshDownloadsOnceForAll(t *testing.T) {
	var n atomic.Int32
	c := catalogAt(t, func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		time.Sleep(150 * time.Millisecond)
		fmt.Fprint(w, listOf("1.0.0"))
	})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() { defer wg.Done(); _ = c.Refresh() }()
	}
	wg.Wait()
	if n.Load() != 1 {
		t.Fatalf("%d downloads", n.Load())
	}
}

func TestInstallLooksForTheLatestList(t *testing.T) {
	var n atomic.Int32
	status := 200
	c := catalogAt(t, func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.WriteHeader(status)
		fmt.Fprint(w, listOf("1.1.0"))
	})
	_ = c.load([]byte(listOf("1.0.0")), time.Now())
	if c.MakeFresh(); n.Load() != 0 {
		t.Fatal("a list from now is good")
	}
	_ = c.load([]byte(listOf("1.0.0")), time.Now().Add(-time.Hour))
	if c.MakeFresh(); newestOf(c) != "1.1.0" {
		t.Fatal("still the old version")
	}
	status = 500
	_ = c.load([]byte(listOf("1.0.0")), time.Now().Add(-time.Hour))
	c.MakeFresh()
	was := n.Load()
	if c.MakeFresh(); n.Load() != was || newestOf(c) != "1.0.0" {
		t.Fatal("without a connection it asks once and goes on with what it has")
	}
}
