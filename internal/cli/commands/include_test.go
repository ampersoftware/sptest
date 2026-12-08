package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewIncludeCommand_WritesSptestInc(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "include")

	output, err := call(t, NewIncludeCommand(), dir)

	if err != nil || !strings.Contains(output, "sptest.inc") {
		t.Fatalf("Call() = %v, output = %q", err, output)
	}
	if _, err = os.Stat(filepath.Join(dir, "sptest.inc")); err != nil {
		t.Errorf("sptest.inc not written: %v", err)
	}
}
