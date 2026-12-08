package smx

import (
	stderrors "errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestParse_ReturnsTheImageOfAPlugin(t *testing.T) {
	im, err := Parse(compilePlugin(t, `public void OnPluginStart() {}`))

	if err != nil || len(im.Publics()) == 0 {
		t.Errorf("Parse() = %v, %v; want an image with publics", im, err)
	}
}

func TestParse_ReturnsNoImageOnError(t *testing.T) {
	if im, err := Parse([]byte("nope")); im != nil || err == nil {
		t.Errorf("Parse() = %v, %v; want nil and an error", im, err)
	}
}

func TestParseFile_ReadsThePluginFromDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin.smx")
	if err := os.WriteFile(path, compilePlugin(t, `public void F() {}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := ParseFile(path); err != nil {
		t.Errorf("ParseFile() = %v", err)
	}
	if _, err := ParseFile(path + ".missing"); !stderrors.Is(err, fs.ErrNotExist) {
		t.Errorf("ParseFile(missing) = %v, want fs.ErrNotExist", err)
	}
}
