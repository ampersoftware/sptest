package sourcemod

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ampersoftware/sptest/internal/toolchain"
	"github.com/ampersoftware/sptest/pkg/smx"
)

// loadServer compiles source with SourceMod 1.12's compiler (sourcemod.inc is
// included automatically) and loads it on a new fake server, not yet started.
func loadServer(t *testing.T, source string, opts ...Option) *server {
	t.Helper()
	tc, err := toolchain.Fetch("1.12")
	if err != nil {
		t.Fatalf("fetch toolchain: %v", err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "plugin.sp")
	if err = os.WriteFile(src, []byte("// test plugin\n"+source), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "plugin.smx")
	if err = tc.Compile(src, out); err != nil {
		t.Fatal(err)
	}
	image, err := smx.ParseFile(out)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(image, opts...)
	if err != nil {
		t.Fatalf("Load() = %v", err)
	}
	return loaded.(*server)
}

// messages renders the messages the plugin sent clients, as "chat #1: text".
func messages(s *server) []string {
	var rendered []string
	for _, m := range s.Messages() {
		rendered = append(rendered, m.String())
	}
	return rendered
}
