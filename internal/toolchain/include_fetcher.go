package toolchain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func newIncludeFetcher(client *http.Client, cacheDir string) *includeFetcher {
	return &includeFetcher{client: client, cacheDir: cacheDir}
}

// includeFetcher downloads third-party include files (tf2items.inc and the
// like) into the cache, one directory per URL.
type includeFetcher struct {
	client   *http.Client
	cacheDir string
}

// fetch returns the directory holding the include file at rawURL, downloading
// it on first use. A URL with an include/ directory in its path keeps the
// path below it, so .../include/ripext/json.inc is found as <ripext/json>. A
// cached copy is reused without contacting the server, so
// builds stay reproducible and work offline.
func (f *includeFetcher) fetch(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	name := path.Base(parsed.Path)
	if !strings.HasSuffix(name, ".inc") {
		return "", fmt.Errorf("%w: %s", ErrNotAnInclude, rawURL)
	}
	if i := strings.LastIndex(parsed.Path, "/include/"); i >= 0 {
		name = parsed.Path[i+len("/include/"):]
	}
	sum := sha256.Sum256([]byte(rawURL))
	dir := filepath.Join(f.cacheDir, "includes", hex.EncodeToString(sum[:8]))
	file := filepath.Join(dir, filepath.FromSlash(name))
	if _, err = os.Stat(file); err == nil {
		return dir, nil
	}

	resp, err := f.client.Get(rawURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", rawURL, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return "", err
	}
	partial := file + ".partial"
	if err = os.WriteFile(partial, body, 0o644); err != nil {
		return "", err
	}
	return dir, os.Rename(partial, file)
}
