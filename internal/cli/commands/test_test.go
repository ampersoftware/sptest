package commands

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/pkg/console"
)

func TestNewTestCommand_ReportsEveryTestAndTheSummary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_tests.sp")
	source := `#include <sptest>
public void Test_Passes() { Assert(true); }
public void Test_Fails() { AssertEquals(1, 2, "numbers"); }
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), path)

	if !errors.Is(err, console.ErrFailure) {
		t.Errorf("Call() = %v, want ErrFailure", err)
	}
	for _, want := range []string{"Compiling", "DONE", "Test_Passes", "Test_Fails", "numbers: expected 1, got 2", "1 of 2 tests failed"} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
}

func TestNewTestCommand_FiltersTestsByName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_tests.sp")
	source := `#include <sptest>
public void Test_Passes() { Assert(true); }
public void Test_Fails() { Fail("should not run"); }
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--filter", "passes", "--sm", "1.12", path)

	if err != nil || !strings.Contains(output, "1 tests passed") || strings.Contains(output, "Test_Fails") {
		t.Errorf("Call() = %v, output = %q; want only Test_Passes run", err, output)
	}
}

func TestNewTestCommand_WarnsWhenNoTestMatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_tests.sp")
	if err := os.WriteFile(path, []byte("#include <sptest>\npublic void Test_A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--filter", "nothing", path)

	if err != nil || !strings.Contains(output, "No tests matched.") {
		t.Errorf("Call() = %v, output = %q; want the warning", err, output)
	}
}

func TestNewTestCommand_FailsWhenTheFileDoesNotCompile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_tests.sp")
	if err := os.WriteFile(path, []byte("public void Test_A() { Undefined(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--game-root", t.TempDir(), path)

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, "FAIL") || !strings.Contains(output, "Undefined") {
		t.Errorf("Call() = %v, output = %q; want the compile error", err, output)
	}
}

func TestNewTestCommand_RequiresAFile(t *testing.T) {
	if _, err := call(t, NewTestCommand()); err == nil {
		t.Error("Call() without a file = nil, want an error")
	}
}
