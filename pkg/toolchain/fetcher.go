package toolchain

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const scriptingPrefix = "addons/sourcemod/scripting/"

func newFetcher(client *http.Client, dropURL, cacheDir, platform string, compilerNames []string) *fetcher {
	return &fetcher{client: client, dropURL: dropURL, cacheDir: cacheDir, platform: platform, compilerNames: compilerNames}
}

// fetcher resolves SourceMod builds on the build server and extracts their
// compiler and includes into the cache.
type fetcher struct {
	client        *http.Client
	dropURL       string
	cacheDir      string
	platform      string   // "windows", "linux" or "mac", as the build server names them
	compilerNames []string // spcomp executable names, preferred first
}

// fetch returns the toolchain of the latest build of a SourceMod branch such
// as "1.12", downloading it when it is not cached. When the build server
// cannot be reached, the newest cached build of the branch is used.
func (f *fetcher) fetch(version string) (Toolchain, error) {
	archive, err := f.latestBuild(version)
	if err != nil {
		if tc := f.newestCached(version); tc != nil {
			return tc, nil
		}
		return nil, err
	}

	build := strings.TrimSuffix(strings.TrimSuffix(archive, ".zip"), ".tar.gz")
	dir := filepath.Join(f.cacheDir, "sourcemod", build)
	if tc := f.load(dir, build); tc != nil {
		return tc, nil
	}

	partialDir := dir + ".partial"
	if err = os.RemoveAll(partialDir); err != nil {
		return nil, err
	}
	url := f.dropURL + "/" + version + "/" + archive
	if strings.HasSuffix(archive, ".zip") {
		err = f.extractZip(url, partialDir)
	} else {
		err = f.extractTarGz(url, partialDir)
	}
	if err != nil {
		_ = os.RemoveAll(partialDir)
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	if err = os.RemoveAll(dir); err != nil {
		return nil, err
	}
	if err = os.Rename(partialDir, dir); err != nil {
		return nil, err
	}
	if tc := f.load(dir, build); tc != nil {
		return tc, nil
	}
	return nil, fmt.Errorf("%w: %s", ErrIncompletePackage, archive)
}

// latestBuild returns the archive name of the newest build of a branch.
func (f *fetcher) latestBuild(version string) (string, error) {
	resp, err := f.client.Get(f.dropURL + "/" + version + "/sourcemod-latest-" + f.platform)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: %q (%s)", ErrUnknownVersion, version, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512))
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(string(body))
	if !strings.HasPrefix(name, "sourcemod-") || strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("%w: build server returned %q", ErrUnknownVersion, name)
	}
	return name, nil
}

// load returns the toolchain extracted in dir, or nil when it is incomplete.
func (f *fetcher) load(dir, build string) Toolchain {
	if _, err := os.Stat(filepath.Join(dir, "include", "sourcemod.inc")); err != nil {
		return nil
	}
	for _, name := range f.compilerNames {
		compilerPath := filepath.Join(dir, name)
		if _, err := os.Stat(compilerPath); err == nil {
			return newToolchain(build, dir, compilerPath)
		}
	}
	return nil
}

func (f *fetcher) newestCached(version string) Toolchain {
	entries, _ := os.ReadDir(filepath.Join(f.cacheDir, "sourcemod"))
	var builds []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() && strings.HasPrefix(name, "sourcemod-"+version+".") && strings.HasSuffix(name, "-"+f.platform) {
			builds = append(builds, name)
		}
	}
	sort.Strings(builds)
	for i := len(builds) - 1; i >= 0; i-- {
		if tc := f.load(filepath.Join(f.cacheDir, "sourcemod", builds[i]), builds[i]); tc != nil {
			return tc
		}
	}
	return nil
}

// wanted maps an archive entry to its path inside the toolchain directory, or
// "" when the entry is not part of the toolchain.
func (f *fetcher) wanted(name string) string {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	rel, ok := strings.CutPrefix(name, scriptingPrefix)
	if !ok {
		return ""
	}
	if strings.HasPrefix(rel, "include/") {
		return rel
	}
	for _, compilerName := range f.compilerNames {
		if rel == compilerName {
			return rel
		}
	}
	return ""
}

func (f *fetcher) writeFile(dst string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err = io.Copy(file, r); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func (f *fetcher) extractZip(url, dst string) error {
	resp, err := f.client.Head(url)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HEAD %s: %s", url, resp.Status)
	}
	if resp.ContentLength <= 0 || resp.Header.Get("Accept-Ranges") == "none" {
		return ErrRangeUnsupported
	}
	rr := newRangeReader(f.client, url, resp.ContentLength)
	zr, err := zip.NewReader(rr, rr.Size())
	if err != nil {
		return err
	}
	extracted := 0
	for _, entry := range zr.File {
		rel := f.wanted(entry.Name)
		if rel == "" || entry.FileInfo().IsDir() {
			continue
		}
		rc, openErr := entry.Open()
		if openErr != nil {
			return openErr
		}
		writeErr := f.writeFile(filepath.Join(dst, filepath.FromSlash(rel)), rc)
		_ = rc.Close()
		if writeErr != nil {
			return fmt.Errorf("%s: %w", rel, writeErr)
		}
		extracted++
	}
	if extracted == 0 {
		return ErrIncompletePackage
	}
	return nil
}

func (f *fetcher) extractTarGz(url, dst string) error {
	resp, err := f.client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	extracted := 0
	for {
		header, nextErr := tr.Next()
		if nextErr == io.EOF {
			break
		}
		if nextErr != nil {
			return nextErr
		}
		rel := f.wanted(header.Name)
		if rel == "" || header.Typeflag != tar.TypeReg {
			continue
		}
		if err = f.writeFile(filepath.Join(dst, filepath.FromSlash(rel)), tr); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		extracted++
	}
	if extracted == 0 {
		return ErrIncompletePackage
	}
	return nil
}
