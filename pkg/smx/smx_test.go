package smx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ampersoftware/sptest/internal/toolchain"
)

// compilePlugin compiles source with SourceMod 1.12's compiler and returns the .smx file.
func compilePlugin(t *testing.T, source string) []byte {
	t.Helper()
	tc, err := toolchain.Fetch("1.12")
	if err != nil {
		t.Fatalf("fetch toolchain: %v", err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "plugin.sp")
	if err = os.WriteFile(src, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "plugin.smx")
	if err = tc.Compile(src, out); err != nil {
		t.Fatal(err)
	}
	file, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return file
}
