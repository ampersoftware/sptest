package toolchain

import (
	stderrors "errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestFetcher_ExtractsOnlyTheCompilerAndIncludesFromAZip(t *testing.T) {
	server, _ := dropServer(t, "sourcemod-1.12.0-git1-windows.zip", map[string]string{
		"addons/sourcemod/scripting/spcomp64.exe":          "compiler",
		"addons/sourcemod/scripting/include/sourcemod.inc": "// sourcemod",
		"addons/sourcemod/scripting/include/sdktools.inc":  "// sdktools",
		"addons/sourcemod/bin/sourcemod.logic.dll":         "binary",
		"addons/sourcemod/scripting/admin-flatfile.sp":     "// plugin source",
	})
	cacheDir := t.TempDir()
	f := newFetcher(server.Client(), server.URL, cacheDir, "windows", []string{"spcomp64.exe", "spcomp.exe"})

	tc, err := f.fetch("1.12")

	if err != nil {
		t.Fatal(err)
	}
	if tc.Build() != "sourcemod-1.12.0-git1-windows" || filepath.Base(tc.CompilerPath()) != "spcomp64.exe" {
		t.Errorf("build = %q, compiler = %q", tc.Build(), tc.CompilerPath())
	}
	if _, err = os.Stat(filepath.Join(tc.IncludeDir(), "sdktools.inc")); err != nil {
		t.Errorf("sdktools.inc not extracted: %v", err)
	}
	for _, unwanted := range []string{"sourcemod.logic.dll", "admin-flatfile.sp", "bin"} {
		if _, err = os.Stat(filepath.Join(tc.Dir(), unwanted)); err == nil {
			t.Errorf("%s was extracted, want only the compiler and includes", unwanted)
		}
	}
}

func TestFetcher_ExtractsATarGzPackage(t *testing.T) {
	server, _ := dropServer(t, "sourcemod-1.12.0-git1-linux.tar.gz", map[string]string{
		"addons/sourcemod/scripting/spcomp64":              "compiler",
		"addons/sourcemod/scripting/include/sourcemod.inc": "// sourcemod",
		"addons/sourcemod/bin/sourcemod.logic.so":          "binary",
	})
	f := newFetcher(server.Client(), server.URL, t.TempDir(), "linux", []string{"spcomp64", "spcomp"})

	tc, err := f.fetch("1.12")

	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(tc.Dir(), "sourcemod.logic.so")); err == nil {
		t.Errorf("a binary outside scripting/ was extracted")
	}
}

func TestFetcher_ReusesACachedBuild(t *testing.T) {
	server, requests := dropServer(t, "sourcemod-1.12.0-git1-linux.tar.gz", map[string]string{
		"addons/sourcemod/scripting/spcomp64":              "compiler",
		"addons/sourcemod/scripting/include/sourcemod.inc": "// sourcemod",
	})
	f := newFetcher(server.Client(), server.URL, t.TempDir(), "linux", []string{"spcomp64"})

	if _, err := f.fetch("1.12"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.fetch("1.12"); err != nil {
		t.Fatal(err)
	}

	if requests.Load() != 1 {
		t.Errorf("downloaded the archive %d times, want once", requests.Load())
	}
}

func TestFetcher_FallsBackToTheNewestCachedBuildWhenOffline(t *testing.T) {
	cacheDir := t.TempDir()
	for _, build := range []string{"sourcemod-1.12.0-git1-linux", "sourcemod-1.12.0-git9-linux", "sourcemod-1.13.0-git2-linux"} {
		dir := filepath.Join(cacheDir, "sourcemod", build)
		if err := os.MkdirAll(filepath.Join(dir, "include"), 0o755); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, "include", "sourcemod.inc"), nil, 0o644)
		_ = os.WriteFile(filepath.Join(dir, "spcomp64"), nil, 0o755)
	}
	f := newFetcher(http.DefaultClient, "http://127.0.0.1:1", cacheDir, "linux", []string{"spcomp64"})

	tc, err := f.fetch("1.12")

	if err != nil || tc.Build() != "sourcemod-1.12.0-git9-linux" {
		t.Errorf("fetch() = %v, %v; want the cached git9 build", tc, err)
	}
}

func TestFetcher_RejectsAnUnknownVersion(t *testing.T) {
	server, _ := dropServer(t, "sourcemod-1.12.0-git1-linux.tar.gz", nil)
	f := newFetcher(server.Client(), server.URL, t.TempDir(), "linux", []string{"spcomp64"})

	if _, err := f.fetch("0.1"); !stderrors.Is(err, ErrUnknownVersion) {
		t.Errorf("err = %v, want ErrUnknownVersion", err)
	}
}

func TestFetcher_RejectsAPackageWithoutTheCompiler(t *testing.T) {
	server, _ := dropServer(t, "sourcemod-1.12.0-git1-linux.tar.gz", map[string]string{
		"addons/sourcemod/scripting/include/sourcemod.inc": "// sourcemod",
	})
	cacheDir := t.TempDir()
	f := newFetcher(server.Client(), server.URL, cacheDir, "linux", []string{"spcomp64"})

	_, err := f.fetch("1.12")

	if !stderrors.Is(err, ErrIncompletePackage) {
		t.Errorf("err = %v, want ErrIncompletePackage", err)
	}
}

func TestFetcher_WantedKeepsOnlyScriptingIncludesAndCompilers(t *testing.T) {
	f := newFetcher(nil, "", "", "linux", []string{"spcomp64"})

	for name, want := range map[string]string{
		"addons/sourcemod/scripting/include/tf2.inc":    "include/tf2.inc",
		"addons/sourcemod/scripting/spcomp64":           "spcomp64",
		"addons/sourcemod/scripting/spcomp":             "",
		"addons/sourcemod/scripting/basecommands.sp":    "",
		"addons/sourcemod/scripting/../../../evil.inc":  "",
		"addons/sourcemod/extensions/sdktools.ext.so":   "",
		"/addons/sourcemod/scripting/include/a/b/c.inc": "include/a/b/c.inc",
	} {
		if got := f.wanted(name); got != want {
			t.Errorf("wanted(%q) = %q, want %q", name, got, want)
		}
	}
}
