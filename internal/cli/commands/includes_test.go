package commands

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/internal/console"
)

func TestNewIncludesCommand_WritesTheFakesNamed(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "include")

	output, err := call(t, NewIncludesCommand(), "tf2items", "--dir", dir)

	if err != nil || !strings.Contains(output, "sptest/tf2items.inc") {
		t.Fatalf("Call() = %v, output = %q", err, output)
	}
	for _, name := range []string{"sptest.inc", "sptest/tf2items.inc"} {
		if _, err = os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			t.Errorf("%s not written: %v", name, err)
		}
	}
	if _, err = os.Stat(filepath.Join(dir, "sptest", "tf2attributes.inc")); err == nil {
		t.Errorf("sptest/tf2attributes.inc written, want only the fake named")
	}
}

func TestNewIncludesCommand_WritesTheFakesThePluginsIncludeWithoutArguments(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll("scripting", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("scripting", "plugin.sp"), []byte("#include <tf_econ_data>\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewIncludesCommand())

	if err != nil || !strings.Contains(output, "sptest/tf_econ_data.inc") {
		t.Fatalf("Call() = %v, output = %q", err, output)
	}
	if _, err = os.Stat(filepath.Join(root, "scripting", "include", "sptest", "tf_econ_data.inc")); err != nil {
		t.Errorf("sptest/tf_econ_data.inc not written into scripting/include: %v", err)
	}
}

func TestNewIncludesCommand_WritesOnlySptestIncWhenNothingIsIncluded(t *testing.T) {
	t.Chdir(t.TempDir())

	output, err := call(t, NewIncludesCommand())

	if err != nil || !strings.Contains(output, "No fakes written") {
		t.Fatalf("Call() = %v, output = %q", err, output)
	}
	if _, err = os.Stat(filepath.Join("scripting", "include", "sptest.inc")); err != nil {
		t.Errorf("sptest.inc not written: %v", err)
	}
}

func TestNewIncludesCommand_FailsForAnUnknownFake(t *testing.T) {
	output, err := call(t, NewIncludesCommand(), "steamworks", "--dir", t.TempDir())

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, "steamworks") {
		t.Errorf("Call() = %v, output = %q; want a failure naming steamworks", err, output)
	}
}
