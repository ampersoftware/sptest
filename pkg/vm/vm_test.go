package vm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ampersoftware/sptest/internal/toolchain"
)

// loadPlugin compiles source with SourceMod 1.12's compiler and loads it.
func loadPlugin(t *testing.T, source string, natives map[string]NativeFunc) Plugin {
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
	p, err := LoadFile(out, natives)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return p
}
