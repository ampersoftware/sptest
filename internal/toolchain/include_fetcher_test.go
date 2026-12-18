package toolchain

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestIncludeFetcher_DownloadsOnceAndReusesTheCache(t *testing.T) {
	dropServer(t, "sourcemod-1.12.0-git1-windows.zip", nil)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte("native void Thing();\n"))
	}))
	t.Cleanup(server.Close)
	fetcher := newIncludeFetcher(server.Client(), t.TempDir())

	first, err := fetcher.fetch(server.URL + "/download/thing.inc")
	if err != nil {
		t.Fatalf("fetch() = %v", err)
	}
	second, err := fetcher.fetch(server.URL + "/download/thing.inc")
	if err != nil {
		t.Fatalf("second fetch() = %v", err)
	}

	if first != second || requests.Load() != 1 {
		t.Errorf("dirs %q, %q after %d requests; want one cached directory", first, second, requests.Load())
	}
	if data, readErr := os.ReadFile(filepath.Join(first, "thing.inc")); readErr != nil || string(data) != "native void Thing();\n" {
		t.Errorf("thing.inc = %q, %v", data, readErr)
	}
}

func TestIncludeFetcher_KeepsDifferentURLsApart(t *testing.T) {
	dropServer(t, "sourcemod-1.12.0-git1-windows.zip", nil)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.URL.Path))
	}))
	t.Cleanup(server.Close)
	fetcher := newIncludeFetcher(server.Client(), t.TempDir())

	first, err := fetcher.fetch(server.URL + "/v1/thing.inc")
	if err != nil {
		t.Fatal(err)
	}
	second, err := fetcher.fetch(server.URL + "/v2/thing.inc")
	if err != nil {
		t.Fatal(err)
	}

	if first == second {
		t.Errorf("both URLs cached in %q, want separate directories", first)
	}
}

func TestIncludeFetcher_RejectsNonIncludesAndFailedDownloads(t *testing.T) {
	dropServer(t, "sourcemod-1.12.0-git1-windows.zip", nil)
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	fetcher := newIncludeFetcher(server.Client(), t.TempDir())

	if _, err := fetcher.fetch(server.URL + "/readme.txt"); !errors.Is(err, ErrNotAnInclude) {
		t.Errorf("fetch(readme.txt) = %v, want ErrNotAnInclude", err)
	}
	if _, err := fetcher.fetch(server.URL + "/missing.inc"); err == nil {
		t.Error("fetch() of a 404 = nil, want an error")
	}
}

func TestIncludeFetcher_KeepsThePathBelowAnIncludeDirectory(t *testing.T) {
	dropServer(t, "sourcemod-1.12.0-git1-windows.zip", nil)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("native void Thing();\n"))
	}))
	t.Cleanup(server.Close)
	fetcher := newIncludeFetcher(server.Client(), t.TempDir())

	dir, err := fetcher.fetch(server.URL + "/pawn/scripting/include/ripext/json.inc")
	if err != nil {
		t.Fatal(err)
	}

	if _, err = os.Stat(filepath.Join(dir, "ripext", "json.inc")); err != nil {
		t.Errorf("ripext/json.inc not under %q: %v", dir, err)
	}
}
