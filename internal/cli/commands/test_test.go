package commands

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/internal/console"
)

func TestNewTestCommand_ReportsEveryTestAndTheSummary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := `#include <sptest>
public void Test_Passes() { SPTest_Assert(true); }
public void Test_Fails() { SPTest_AssertEquals(1, 2, "numbers"); }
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

func TestNewTestCommand_ReportsWarningsWithoutFailing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := `#include <sptest>
public void Test_Passes() { SPTest_Assert(true); }
public void Test_AssertsNothing() {}
public void Test_Warns() { SPTest_Warn("no bots to check"); SPTest_Assert(true); }
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), path)

	if err != nil {
		t.Errorf("Call() = %v, want nil", err)
	}
	for _, want := range []string{"WARN  Test_AssertsNothing", "performed no assertions", "WARN  Test_Warns", "no bots to check", "3 tests passed, 2 with warnings"} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
}

func TestNewTestCommand_ShowsSkippedTestsWithTheirReason(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := `#include <sptest>
public void Test_Passes() { SPTest_ExpectNoErrors(); }
public void Test_Skips() { SPTest_Skip("needs the %s gamedata", "tf2"); }
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), path)

	if err != nil {
		t.Errorf("Call() = %v, want nil", err)
	}
	for _, want := range []string{"Test_Skips", "SKIP", "needs the tf2 gamedata", "1 tests passed, 1 skipped"} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
}

func TestNewTestCommand_FiltersTestsByName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := `#include <sptest>
public void Test_Passes() { SPTest_Assert(true); }
public void Test_Fails() { SPTest_Fail("should not run"); }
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
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	if err := os.WriteFile(path, []byte("#include <sptest>\npublic void Test_A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--filter", "nothing", path)

	if err != nil || !strings.Contains(output, "No tests matched.") {
		t.Errorf("Call() = %v, output = %q; want the warning", err, output)
	}
}

func TestNewTestCommand_FailsWhenTheFileDoesNotCompile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	if err := os.WriteFile(path, []byte("public void Test_A() { Undefined(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--game-root", t.TempDir(), path)

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, "FAIL") || !strings.Contains(output, "Undefined") {
		t.Errorf("Call() = %v, output = %q; want the compile error", err, output)
	}
}

func TestNewTestCommand_RunsTheTestsAsTheGameGiven(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := "#include <sptest>\npublic void Test_Engine() { SPTest_AssertEquals(Engine_CSS, GetEngineVersion()); }\n"
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--game", "cstrike", path)

	if err != nil || !strings.Contains(output, "1 tests passed") {
		t.Errorf("Call() = %v, output = %q; want the test to pass on CS:S", err, output)
	}
}

func TestNewTestCommand_FailsForAnUnknownGame(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	if err := os.WriteFile(path, []byte("#include <sptest>\npublic void Test_A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--game", "quake", path)

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, "unknown game") {
		t.Errorf("Call() = %v, output = %q; want the unknown game", err, output)
	}
}

func TestNewTestCommand_FailsWhenNoTestFileMatches(t *testing.T) {
	t.Chdir(t.TempDir())

	output, err := call(t, NewTestCommand())

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, "no test files") {
		t.Errorf("Call() = %v, output = %q; want no test files to match", err, output)
	}
}

func TestNewTestCommand_RejectsAFileNotEndingInTestSuffix(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin.sp")
	if err := os.WriteFile(path, []byte("#include <sptest>\npublic void Test_A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), path)

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, "is not a test file") {
		t.Errorf("Call() = %v, output = %q; want the file rejected", err, output)
	}
}

func TestNewTestCommand_RunsEveryTestFileAGlobMatches(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"first_test.sp":  "#include <sptest>\npublic void Test_First() { SPTest_Assert(true); }\n",
		"second_test.sp": "#include <sptest>\npublic void Test_Second() { SPTest_Assert(true); }\n",
		"helper.sp":      "this is not a test file and would not compile",
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	output, err := call(t, NewTestCommand(), filepath.Join(dir, "*.sp"))

	if err != nil {
		t.Fatalf("Call() = %v, output = %q", err, output)
	}
	for _, want := range []string{"Test_First", "Test_Second", "2 tests passed"} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
	if strings.Contains(output, "helper.sp") {
		t.Errorf("output = %q, want helper.sp skipped", output)
	}
}

func TestNewTestCommand_FindsTestFilesInADirectoryAndBelowIt(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "nested")
	hidden := filepath.Join(dir, ".hidden")
	for _, sub := range []string{nested, hidden} {
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		filepath.Join(dir, "top_test.sp"):      "#include <sptest>\npublic void Test_Top() { SPTest_Assert(true); }\n",
		filepath.Join(nested, "deep_test.sp"):  "#include <sptest>\npublic void Test_Deep() { SPTest_Assert(true); }\n",
		filepath.Join(hidden, "ghost_test.sp"): "#include <sptest>\npublic void Test_Ghost() { SPTest_Assert(true); }\n",
	}
	for path, source := range files {
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)

	flat, err := call(t, NewTestCommand())
	if err != nil || !strings.Contains(flat, "Test_Top") || strings.Contains(flat, "Test_Deep") {
		t.Errorf("Call() = %v, output = %q; want only the current directory's test file", err, flat)
	}

	recursive, err := call(t, NewTestCommand(), "./...")
	if err != nil || !strings.Contains(recursive, "Test_Top") || !strings.Contains(recursive, "Test_Deep") || strings.Contains(recursive, "Test_Ghost") {
		t.Errorf("Call() = %v, output = %q; want every test file outside hidden directories", err, recursive)
	}
}

func TestNewTestCommand_ShowsCoverageAndWritesTheLCOVProfile(t *testing.T) {
	dir := t.TempDir()
	plugin := "int Classify(int value)\n{\n\tif (value > 10)\n\t{\n\t\treturn 2;\n\t}\n\treturn 1;\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "plugin.sp"), []byte(plugin), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "plugin_test.sp")
	source := "#include \"plugin.sp\"\n#include <sptest>\npublic void Test_Small() { SPTest_AssertEquals(1, Classify(3)); }\n"
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(dir, "lcov.info")

	output, err := call(t, NewTestCommand(), "--coverage-profile", profile, path)

	if err != nil {
		t.Fatalf("Call() = %v, output = %q", err, output)
	}
	for _, want := range []string{"Coverage", "plugin.sp", "missed lines 4-5", "Total"} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
	lcov, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(lcov), "SF:") || !strings.Contains(string(lcov), "DA:5,0") || strings.Contains(string(lcov), "plugin_test.sp") {
		t.Errorf("profile = %q, want plugin.sp's lines with line 5 missed", lcov)
	}
}

func TestNewTestCommand_WarnsWhenOnlyTheTestFileHasCode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	if err := os.WriteFile(path, []byte("#include <sptest>\npublic void Test_A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--coverage", path)

	if err != nil || !strings.Contains(output, "No plugin code to measure coverage of") {
		t.Errorf("Call() = %v, output = %q; want the warning", err, output)
	}
}

func TestNewTestCommand_RunsOnlyTestsMatchingTheRunPattern(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := `#include <sptest>
public void Test_Spawns() { SPTest_Assert(true); }
public void Test_SpawnsTwice() { SPTest_Fail("should not run"); }
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--run", "^Test_Spawns$", path)

	if err != nil || !strings.Contains(output, "1 tests passed") || strings.Contains(output, "Test_SpawnsTwice") {
		t.Errorf("Call() = %v, output = %q; want only Test_Spawns run", err, output)
	}
}

func TestNewTestCommand_RejectsARunPatternThatIsNotARegularExpression(t *testing.T) {
	output, err := call(t, NewTestCommand(), "--run", "(")

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, "--run") {
		t.Errorf("Call() = %v, output = %q; want the pattern rejected", err, output)
	}
}

func TestNewTestCommand_ListsTestsWithoutRunningThem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := `#include <sptest>
public void Test_Fails() { SPTest_Fail("should not run"); }
public void Test_Other() { SPTest_Fail("should not run"); }
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--list", path)

	if err != nil || !strings.Contains(output, "Test_Fails") || !strings.Contains(output, "Test_Other") || strings.Contains(output, "should not run") {
		t.Errorf("Call() = %v, output = %q; want both tests listed and none run", err, output)
	}
}

func TestNewTestCommand_WritesJSONEventsWhenAsked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	if err := os.WriteFile(path, []byte("#include <sptest>\npublic void Test_Passes() { SPTest_Assert(true); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, err := call(t, NewTestCommand(), "--json", path)

	if err != nil {
		t.Fatalf("Call() = %v, output = %q", err, output)
	}
	var actions []string
	for _, event := range decodeEvents(t, output) {
		actions = append(actions, event.Action)
	}
	if got := strings.Join(actions, ","); got != "compile,compiled,run,result,summary" {
		t.Errorf("actions = %s, want compile,compiled,run,result,summary", got)
	}
}

func TestNewTestCommand_WritesAJSONErrorWhenNoTestFileMatches(t *testing.T) {
	t.Chdir(t.TempDir())

	output, err := call(t, NewTestCommand(), "--json")

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, `"action":"error"`) || !strings.Contains(output, "no test files") {
		t.Errorf("Call() = %v, output = %q; want an error event", err, output)
	}
}
