package commands

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/internal/console"
)

func TestJSONRunner_ReportsAFailureWithItsStackApartFromTheMessage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := "#include <sptest>\nvoid Helper() { SPTest_AssertEquals(1, 2, \"numbers\"); }\npublic void Test_Fails() { Helper(); }\n"
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer

	err := newJSONRunner(&output, nil, func(string) bool { return true }).Run([]string{path}, false, false, "")

	if !errors.Is(err, console.ErrFailure) {
		t.Errorf("Run() = %v, want ErrFailure", err)
	}
	events := decodeEvents(t, output.String())
	result := events[3]
	if result.Action != "result" || result.Status != statusFailed || result.Message != "SPTest_AssertEquals: numbers: expected 1, got 2" {
		t.Fatalf("result = %+v, want the failure without its stack", result)
	}
	if len(result.Stack) != 2 || result.Stack[0].Function != "Helper" || result.Stack[0].Line != 2 || result.Stack[1].Line != 3 {
		t.Errorf("stack = %+v, want Helper at line 2 called from line 3", result.Stack)
	}
	if !filepath.IsAbs(result.Stack[0].File) || filepath.Base(result.Stack[0].File) != "plugin_test.sp" {
		t.Errorf("stack file = %q, want the test file's absolute path", result.Stack[0].File)
	}
	if summary := events[len(events)-1]; summary.Action != "summary" || summary.Total != 1 || summary.Failed != 1 {
		t.Errorf("summary = %+v, want one failed test", summary)
	}
}

func TestJSONRunner_ReportsCompilerDiagnosticsAndGoesOnToTheNextFile(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken_test.sp")
	if err := os.WriteFile(broken, []byte("public void Test_A() { Undefined(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	working := filepath.Join(dir, "working_test.sp")
	if err := os.WriteFile(working, []byte("#include <sptest>\npublic void Test_B() { SPTest_Assert(true); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer

	err := newJSONRunner(&output, nil, func(string) bool { return true }).Run([]string{broken, working}, false, false, "")

	if !errors.Is(err, console.ErrFailure) {
		t.Errorf("Run() = %v, want ErrFailure", err)
	}
	events := decodeEvents(t, output.String())
	failure := events[1]
	if failure.Action != "compile-fail" || len(failure.Diagnostics) != 1 {
		t.Fatalf("event = %+v, want a compile failure with one diagnostic", failure)
	}
	diagnostic := failure.Diagnostics[0]
	if diagnostic.File != broken || diagnostic.Line != 1 || diagnostic.Severity != "error" || !strings.Contains(diagnostic.Message, "Undefined") {
		t.Errorf("diagnostic = %+v, want the undefined symbol on line 1 of %s", diagnostic, broken)
	}
	if summary := events[len(events)-1]; summary.Passed != 1 || summary.CompileFailed != 1 {
		t.Errorf("summary = %+v, want the second file's test run after the first failed", summary)
	}
}

func TestJSONRunner_ReportsAFileWithoutTestsAsCompiledWithNone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty_test.sp")
	if err := os.WriteFile(path, []byte("#include <sptest>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer

	err := newJSONRunner(&output, nil, func(string) bool { return true }).Run([]string{path}, false, false, "")

	events := decodeEvents(t, output.String())
	if err != nil || events[1].Action != "compiled" || len(events[1].Tests) != 0 {
		t.Errorf("Run() = %v, events = %+v; want the file compiled with no tests", err, events)
	}
}

func TestJSONRunner_ListsTheSelectedTestsWithoutRunningThem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin_test.sp")
	source := "#include <sptest>\npublic void Test_A() { SPTest_Fail(\"ran\"); }\npublic void Test_B() { SPTest_Fail(\"ran\"); }\n"
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer

	err := newJSONRunner(&output, nil, func(name string) bool { return name == "Test_B" }).Run([]string{path}, true, true, "")

	events := decodeEvents(t, output.String())
	if err != nil || len(events) != 3 || strings.Join(events[1].Tests, ",") != "Test_B" || events[2].Total != 1 {
		t.Errorf("Run() = %v, events = %+v; want Test_B listed, nothing run and no coverage", err, events)
	}
}

func TestJSONRunner_WritesTheCoverageAndTheProfile(t *testing.T) {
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
	var output bytes.Buffer

	err := newJSONRunner(&output, nil, func(string) bool { return true }).Run([]string{path}, false, true, profile)

	if err != nil {
		t.Fatalf("Run() = %v, output = %s", err, output.String())
	}
	events := decodeEvents(t, output.String())
	coverage := events[len(events)-2]
	if coverage.Action != "coverage" || len(coverage.Coverage) != 1 || filepath.Base(coverage.Coverage[0].Path) != "plugin.sp" {
		t.Fatalf("event = %+v, want the coverage of plugin.sp", coverage)
	}
	if lines := coverage.Coverage[0].Lines; lines[5] != 0 || lines[7] != 1 {
		t.Errorf("lines = %v, want line 5 missed and line 7 run once", lines)
	}
	if _, statErr := os.Stat(profile); statErr != nil {
		t.Errorf("profile not written: %v", statErr)
	}
}

func TestJSONRunner_ReadsTheRangeAndColumnOfSpcompDiagnostics(t *testing.T) {
	output := "SourcePawn Compiler 1.12.0.7265\r\n\r\n" +
		"a_test.sp(2) : error 017: undefined symbol \"Undefined\"\r\n" +
		"     2 | public void Test_A() { Undefined(); }\r\n" +
		"--------------------------------^\r\n" +
		"b.sp(4 -- 6) : warning 204: symbol is assigned a value that is never used: \"x\"\r\n" +
		"c.sp(1) : fatal error 183: cannot read from file: \"missing\"\r\n"

	diagnostics := newJSONRunner(&bytes.Buffer{}, nil, nil).diagnostics(output)

	if len(diagnostics) != 3 {
		t.Fatalf("diagnostics = %+v, want 3", diagnostics)
	}
	if first := diagnostics[0]; first.Line != 2 || first.Column != 24 || first.Code != "017" || first.Message != `undefined symbol "Undefined"` {
		t.Errorf("first = %+v, want line 2, column 24", first)
	}
	if second := diagnostics[1]; second.Line != 4 || second.EndLine != 6 || second.Severity != "warning" || second.Column != 0 {
		t.Errorf("second = %+v, want a warning over lines 4 to 6", second)
	}
	if third := diagnostics[2]; third.Severity != "error" || !filepath.IsAbs(third.File) {
		t.Errorf("third = %+v, want a fatal error reported as an error with an absolute path", third)
	}
}

func TestJSONRunner_FailWritesTheErrorAsAnEvent(t *testing.T) {
	var output bytes.Buffer

	err := newJSONRunner(&output, nil, nil).Fail(errors.New("no test files"))

	events := decodeEvents(t, output.String())
	if !errors.Is(err, console.ErrFailure) || len(events) != 1 || events[0].Action != "error" || events[0].Message != "no test files" {
		t.Errorf("Fail() = %v, events = %+v; want one error event", err, events)
	}
}
