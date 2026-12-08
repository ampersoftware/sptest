package sptest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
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
	path := filepath.Join(dir, "plugin_tests.sp")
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
