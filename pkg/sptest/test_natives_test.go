package sptest

import (
	"strings"
	"testing"
)

func TestTestNatives_DriveTheServer(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
#include <sdktools>
int g_Fired;
public void OnPluginStart()
{
	HookEvent("player_death", OnDeath);
	CreateTimer(1.0, OnTimer);
	CreateConVar("sm_test", "1").AddChangeHook(OnChanged);
}
public void OnEntityCreated(int entity, const char[] classname)
{
	if (StrEqual(classname, "func_smokevolume")) RemoveEntity(entity);
}
void OnDeath(Event event, const char[] name, bool dontBroadcast) { PrintToServer("death %d %s", event.GetInt("userid"), name); }
Action OnTimer(Handle timer) { g_Fired++; return Plugin_Continue; }
void OnChanged(ConVar convar, const char[] oldValue, const char[] newValue) { PrintToServer("changed %s", newValue); }
public void OnMapStart() { char map[32]; GetCurrentMap(map, sizeof(map)); PrintToServer("map %s", map); }

public void Test_Natives()
{
	int entity = CreateEntity("func_smokevolume");
	CreateEntity("prop_dynamic");
	CreateEntity("prop_dynamic");
	Assert(entity > MaxClients);
	AssertEntityExists("func_smokevolume");
	Wait();
	AssertEntityDoesntExist("func_smokevolume");
	AssertEntityCount("prop_dynamic", 2);

	TriggerEvent("player_death", "userid", "4");
	AssertOutputContains("death 4 player_death");

	AssertEquals(0, g_Fired);
	Advance(1.5);
	AssertEquals(1, g_Fired);

	SetConVar("sm_test", "2");
	AssertOutputContains("changed 2");
	AssertConVar("sm_test", "2");

	StartMap("cp_dustbowl");
	AssertOutputContains("map cp_dustbowl");

	AssertFloatEquals(0.5, 0.50001);
	AssertStrEquals("a", "a");
}
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Natives"); !result.Passed() {
		t.Errorf("Run() = %v, want a pass", result.Err)
	}
}

func TestTestNatives_AssertionsFailWithWhatTheyExpected(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_Assert() { Assert(false, "custom %d", 1); }
public void Test_FloatEquals() { AssertFloatEquals(1.0, 1.5); }
public void Test_StrEquals() { AssertStrEquals("a", "b"); }
public void Test_EntityExists() { AssertEntityExists("prop_dynamic"); }
public void Test_EntityCount() { AssertEntityCount("prop_dynamic", 1); }
public void Test_ConVar() { AssertConVar("missing", "1"); }
public void Test_Output() { AssertOutputContains("hello"); }
public void Test_FailState() { AssertFailState(); }
public void Test_Fail() { Fail("gave up on %s", "this"); }
public void Test_EventPairs() { TriggerEvent("player_death", "userid"); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"Test_Assert":       "custom 1: expected the condition to be true",
		"Test_FloatEquals":  "expected 1, got 1.5",
		"Test_StrEquals":    `expected "a", got "b"`,
		"Test_EntityExists": `expected an entity "prop_dynamic" to exist, found none`,
		"Test_EntityCount":  `expected 1 entities "prop_dynamic", found 0`,
		"Test_ConVar":       `expected convar "missing" to be "1", but it does not exist`,
		"Test_Output":       `expected output containing "hello"`,
		"Test_FailState":    "expected the plugin to call SetFailState, but it did not",
		"Test_Fail":         "gave up on this",
		"Test_EventPairs":   "key/value pairs",
	}

	for name, message := range want {
		result := suite.Run(name)
		if result.Passed() || !strings.Contains(result.Err.Error(), message) {
			t.Errorf("Run(%s) = %v, want %q", name, result.Err, message)
		}
	}
}
