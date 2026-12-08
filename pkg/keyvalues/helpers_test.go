package keyvalues

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParse_ReturnsANamelessRootHoldingTopLevelNodes(t *testing.T) {
	root := parse(t, `"A" {} "B" {}`)

	if root.Key != "" || len(root.Children) != 2 {
		t.Errorf("root = %+v, want a nameless root with A and B", root)
	}
}

func TestParseFile_ReadsAFile(t *testing.T) {
	parse(t, "")
	path := filepath.Join(t.TempDir(), "file.cfg")
	if err := os.WriteFile(path, []byte(`"Root" { "a" "b" }`), 0o644); err != nil {
		t.Fatal(err)
	}

	root, err := ParseFile(path)

	if err != nil || root.Find("Root", "a") == nil {
		t.Errorf("ParseFile() = %+v, %v; want Root/a", root, err)
	}
}

func TestParseFile_FailsForAMissingFile(t *testing.T) {
	parse(t, "")

	if _, err := ParseFile(filepath.Join(t.TempDir(), "missing.cfg")); !os.IsNotExist(err) {
		t.Errorf("ParseFile() = %v, want a not-exist error", err)
	}
}
