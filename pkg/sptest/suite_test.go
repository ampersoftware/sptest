package sptest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSuite_ListsTestFunctionsSorted(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_B() {}
public void Test_A() {}
public void Helper() {}
`, "")

	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := suite.Tests(), []string{"Test_A", "Test_B"}; !slices.Equal(got, want) {
		t.Errorf("Tests() = %q, want %q", got, want)
	}
	if suite.Source() != path {
		t.Errorf("Source() = %q, want %q", suite.Source(), path)
	}
}

func TestSuite_RunsEachTestOnAFreshServerAfterThePluginStarts(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
int g_Starts;
public void BeforePluginStart() { SPTest_GameConVar("tf_bot_quota", "0"); }
public void OnPluginStart() { g_Starts++; FindConVar("tf_bot_quota").SetInt(16); }
public void OnConfigsExecuted() { PrintToServer("configs"); }
public void Test_First() { SPTest_AssertEquals(1, g_Starts); SPTest_AssertConVar("tf_bot_quota", "16"); SPTest_AssertOutputContains("configs"); }
public void Test_Second() { SPTest_AssertEquals(1, g_Starts); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range suite.Tests() {
		if result := suite.Run(name); !result.Passed() || result.Name != name {
			t.Errorf("Run(%s) = %+v, want a pass", name, result)
		}
	}
}

func TestSuite_ReportsFailedAssertionsWithTheLine(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_Fails()
{
	SPTest_AssertEquals(1, 2, "counting %s", "sentries");
}
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	result := suite.Run("Test_Fails")

	if result.Passed() {
		t.Fatal("Run() passed, want a failure")
	}
	message := result.Err.Error()
	if !strings.Contains(message, "counting sentries: expected 1, got 2") || !strings.Contains(message, "plugin_test.sp:6") {
		t.Errorf("Err = %q, want the message and line 6", message)
	}
}

func TestSuite_FailsTestsWhenThePluginFailsUnlessTheyExpectIt(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void OnPluginStart() { SetFailState("no config"); }
public void Test_Expects() { SPTest_AssertFailState("config"); }
public void Test_Ignores() {}
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Expects"); !result.Passed() {
		t.Errorf("Run(Test_Expects) = %v, want a pass", result.Err)
	}
	if result := suite.Run("Test_Ignores"); result.Passed() || !strings.Contains(result.Err.Error(), "no config") {
		t.Errorf("Run(Test_Ignores) = %v, want the fail state", result.Err)
	}
}

func TestSuite_FailsTestsWhenThePluginRaisesAnErrorStarting(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void OnPluginStart() { int a[1]; int i = 3; a[i] = 1; }
public void Test_Anything() {}
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Anything"); result.Passed() || !strings.Contains(result.Err.Error(), "OnPluginStart") {
		t.Errorf("Run() = %v, want the OnPluginStart error", result.Err)
	}
}

func TestSuite_FailsTestsWhenAHookTheyTriggerRaisesAnError(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void OnPluginStart() { HookEvent("round_start", OnRound); }
void OnRound(Event event, const char[] name, bool dontBroadcast) { int a[1]; int i = 3; a[i] = 1; }
public void Test_FiresTheEvent() { CreateEvent("round_start").Fire(); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_FiresTheEvent"); result.Passed() || !strings.Contains(result.Err.Error(), "OnRound") {
		t.Errorf("Run() = %v, want the OnRound error", result.Err)
	}
}

func TestSuite_CoverageAddsUpThePluginLinesEveryTestRan(t *testing.T) {
	path := writeSource(t, `
#include "plugin.sp"
#include <sptest>
public void Test_Small() { SPTest_AssertEquals(1, Classify(3)); }
public void Test_Large() { SPTest_AssertEquals(2, Classify(30)); }
`, "")
	plugin := `int Classify(int value)
{
	if (value > 10)
	{
		return 2;
	}
	return 1;
}
`
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "plugin.sp"), []byte(plugin), 0o644); err != nil {
		t.Fatal(err)
	}
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	suite.Run("Test_Small")
	files := suite.Coverage()

	if len(files) != 1 || filepath.Base(files[0].Path) != "plugin.sp" || !filepath.IsAbs(files[0].Path) {
		t.Fatalf("Coverage() = %+v, want only the absolute path of plugin.sp", files)
	}
	if missed := files[0].Missed(); !slices.Contains(missed, 5) || slices.Contains(missed, 3) || slices.Contains(missed, 7) {
		t.Errorf("Missed() after Test_Small = %v, want 5 but not 3 or 7", missed)
	}

	suite.Run("Test_Large")
	if missed := suite.Coverage()[0].Missed(); len(missed) != 0 {
		t.Errorf("Missed() after both tests = %v, want none", missed)
	}
}

func TestSuite_CoverageLeavesOutFilesOnTheIncludePath(t *testing.T) {
	path := writeSource(t, `
#include <local>
#include <sptest>
public void Test_A() { Local(); }
`, "")
	include := filepath.Join(filepath.Dir(path), "include")
	if err := os.MkdirAll(include, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(include, "local.inc"), []byte("stock void Local() { PrintToServer(\"x\"); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	suite.Run("Test_A")

	if files := suite.Coverage(); len(files) != 0 {
		t.Errorf("Coverage() = %+v, want nothing from the test file or the include path", files)
	}
}

func TestSuite_WarnsThatATestWithoutAssertionsIsRisky(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_Asserts() { SPTest_Assert(true); }
public void Test_AssertsNothing() { SPTest_Wait(); }
public void Test_FailsWithoutAsserting() { SPTest_Fail("broken"); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Asserts"); result.Warned() {
		t.Errorf("Run(Test_Asserts).Warnings = %q, want none", result.Warnings)
	}
	if result := suite.Run("Test_AssertsNothing"); !result.Warned() || !slices.Equal(result.Warnings, []string{riskyWarning}) {
		t.Errorf("Run(Test_AssertsNothing) = %+v, want a pass with the risky warning", result)
	}
	if result := suite.Run("Test_FailsWithoutAsserting"); result.Passed() || len(result.Warnings) != 0 {
		t.Errorf("Run(Test_FailsWithoutAsserting) = %+v, want a failure without warnings", result)
	}
}

func TestSuite_ReportsSkippedTestsWithTheirReason(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_Skips() { SPTest_Skip("needs %s", "TF2"); SPTest_Fail("ran past Skip"); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	result := suite.Run("Test_Skips")

	if !result.Skipped || result.SkipReason != "needs TF2" || result.Err != nil || len(result.Warnings) != 0 {
		t.Errorf("Run() = %+v, want skipped with reason %q and no error or warnings", result, "needs TF2")
	}
}

func TestSuite_ExpectNoErrorsKeepsATestFromBeingRisky(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_Runs() { SPTest_ExpectNoErrors(); SPTest_Wait(); }
public void Test_Throws() { SPTest_ExpectNoErrors(); int values[1]; int i = 2; values[i] = 1; }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Runs"); !result.Passed() || result.Warned() {
		t.Errorf("Run(Test_Runs) = %+v, want a pass without warnings", result)
	}
	if result := suite.Run("Test_Throws"); result.Passed() {
		t.Errorf("Run(Test_Throws) = %+v, want a failure", result)
	}
}

func TestSuite_RunsSetupPublicsInNameOrderBeforeBeforePluginStart(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
char g_Order[64];
public void __sptest_setup_b() { StrCat(g_Order, sizeof(g_Order), "b"); }
public void __sptest_setup_a() { StrCat(g_Order, sizeof(g_Order), "a"); }
public void BeforePluginStart() { StrCat(g_Order, sizeof(g_Order), "-before"); }
public void OnPluginStart() { StrCat(g_Order, sizeof(g_Order), "-start"); }
public void Test_Order() { SPTest_AssertStrEquals("ab-before-start", g_Order); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Order"); !result.Passed() {
		t.Errorf("Run() = %v, want the setup publics first, in name order", result.Err)
	}
}
