package sptest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ampersoftware/sptest/internal/toolchain"
)

// writeSource writes a SourcePawn file holding source into a new directory,
// with a sptest.json holding config when config is not empty, and returns its path.
func writeSource(t *testing.T, source, config string) string {
	t.Helper()
	dir := t.TempDir()
	if config != "" {
		if err := os.WriteFile(filepath.Join(dir, ConfigFile), []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "plugin_test.sp")
	if err := os.WriteFile(path, []byte("// test file\n"+source), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// recordingT records the failures a Plugin reports instead of failing the test.
type recordingT struct {
	testing.TB
	errors []string
}

func (r *recordingT) Helper() {}

func (r *recordingT) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

// writeFiles writes each file, by its slash-separated path, into a new
// directory and returns the directory.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// compilePlugin compiles the source at src into out with the default
// SourceMod compiler.
func compilePlugin(t *testing.T, src, out string) {
	t.Helper()
	tc, err := toolchain.Fetch(DefaultVersion)
	if err != nil {
		t.Fatal(err)
	}
	if err = tc.Compile(src, out); err != nil {
		t.Fatal(err)
	}
}
