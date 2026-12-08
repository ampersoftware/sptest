package sptest

import (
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
public void BeforePluginStart() { GameConVar("tf_bot_quota", "0"); }
public void OnPluginStart() { g_Starts++; FindConVar("tf_bot_quota").SetInt(16); }
public void OnConfigsExecuted() { PrintToServer("configs"); }
public void Test_First() { AssertEquals(1, g_Starts); AssertConVar("tf_bot_quota", "16"); AssertOutputContains("configs"); }
public void Test_Second() { AssertEquals(1, g_Starts); }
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
	AssertEquals(1, 2, "counting %s", "sentries");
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
	if !strings.Contains(message, "counting sentries: expected 1, got 2") || !strings.Contains(message, "plugin_tests.sp:6") {
		t.Errorf("Err = %q, want the message and line 6", message)
	}
}

func TestSuite_FailsTestsWhenThePluginFailsUnlessTheyExpectIt(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void OnPluginStart() { SetFailState("no config"); }
public void Test_Expects() { AssertFailState("config"); }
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
