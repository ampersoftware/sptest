package toolchain

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// dropServer serves a fake SourceMod build server for version 1.12 whose
// latest build is archive (a .zip or .tar.gz holding entries). It returns the
// server and a counter of requests for the archive itself.
func dropServer(t *testing.T, archive string, entries map[string]string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var buffer bytes.Buffer
	if strings.HasSuffix(archive, ".zip") {
		zw := zip.NewWriter(&buffer)
		for name, content := range entries {
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = w.Write([]byte(content))
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		gz := gzip.NewWriter(&buffer)
		tw := tar.NewWriter(gz)
		for name, content := range entries {
			if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
				t.Fatal(err)
			}
			_, _ = tw.Write([]byte(content))
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/1.12/sourcemod-latest-linux", "/1.12/sourcemod-latest-windows":
			_, _ = w.Write([]byte(archive + "\n"))
		case "/1.12/" + archive:
			requests.Add(1)
			http.ServeContent(w, r, archive, time.Time{}, bytes.NewReader(buffer.Bytes()))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server, &requests
}

func TestToolchain_AccessorsDescribeTheExtractedToolchain(t *testing.T) {
	tc := newToolchain("sourcemod-1.12.0-git1-linux", "/cache/sm", "/cache/sm/spcomp64")

	if tc.Build() != "sourcemod-1.12.0-git1-linux" || tc.Dir() != "/cache/sm" || tc.CompilerPath() != "/cache/sm/spcomp64" {
		t.Errorf("toolchain = %+v", tc)
	}
	if tc.IncludeDir() != filepath.Join("/cache/sm", "include") {
		t.Errorf("IncludeDir() = %q", tc.IncludeDir())
	}
}

func TestToolchain_CompileWritesThePlugin(t *testing.T) {
	tc, err := Fetch("1.12")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "plugin.sp")
	if err = os.WriteFile(src, []byte("#include <sourcemod>\npublic void OnPluginStart() { PrintToServer(\"hi\"); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out", "plugin.smx")

	if err = tc.Compile(src, out); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(out); err != nil {
		t.Errorf("compiled plugin missing: %v", err)
	}
}

func TestToolchain_CompileSearchesExtraIncludeDirectories(t *testing.T) {
	tc, err := Fetch("1.12")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	includeDir := filepath.Join(dir, "include")
	if err = os.MkdirAll(includeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(includeDir, "extra.inc"), []byte("stock int Extra() { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(dir, "plugin.sp")
	if err = os.WriteFile(src, []byte("#include <extra>\npublic int F() { return Extra(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err = tc.Compile(src, filepath.Join(dir, "plugin.smx"), includeDir); err != nil {
		t.Error(err)
	}
}

func TestToolchain_CompileReturnsTheCompilerOutputOnFailure(t *testing.T) {
	tc, err := Fetch("1.12")
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "broken.sp")
	if err = os.WriteFile(src, []byte("public void F() { Undefined(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	err = tc.Compile(src, filepath.Join(t.TempDir(), "broken.smx"))

	var compileErr *CompileError
	if !stderrors.As(err, &compileErr) || compileErr.Source != src || !strings.Contains(compileErr.Output, "error") {
		t.Errorf("err = %v, want a *CompileError with spcomp's output", err)
	}
}
