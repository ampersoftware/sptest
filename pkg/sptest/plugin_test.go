package sptest

import (
	"strings"
	"testing"
)

func TestPlugin_DrivesTheServerAndAssertsWhatHappened(t *testing.T) {
	path := writeSource(t, `
public void OnPluginStart() { CreateConVar("sm_test", "1"); HookEvent("round_start", OnRound); }
public void OnEntityCreated(int entity, const char[] classname)
{
	if (StrEqual(classname, "func_smokevolume")) RemoveEntity(entity);
}
void OnRound(Event event, const char[] name, bool dontBroadcast) { PrintToServer("round %d", event.GetInt("round")); }
`, "")

	p := Load(t, path)
	p.CreateEntity("func_smokevolume")
	p.CreateEntity("prop_dynamic")

	p.AssertEntityExists("func_smokevolume").
		Wait().
		AssertEntityDoesntExist("func_smokevolume").
		AssertEntityCount("prop_dynamic", 1).
		SetConVar("sm_test", "5").
		AssertConVar("sm_test", "5").
		FireEvent("round_start", map[string]any{"round": 2}).
		AssertOutputContains("round 2").
		Advance(1).
		RunFrames(1).
		StartMap("cp_dustbowl")

	if p.Server().MapName() != "cp_dustbowl" || p.T() != t {
		t.Errorf("MapName() = %q, T() = %v", p.Server().MapName(), p.T())
	}
}

func TestPlugin_AssertionsReportFailuresToTheTest(t *testing.T) {
	path := writeSource(t, `public void OnPluginStart() {}`, "")
	recorder := &recordingT{TB: t}

	Load(recorder, path).
		AssertEntityExists("prop_dynamic").
		AssertEntityDoesntExist("worldspawn").
		AssertEntityCount("prop_dynamic", 3).
		AssertConVar("missing", "1").
		AssertOutputContains("hello").
		AssertFailState("x")

	want := []string{
		`expected an entity "prop_dynamic" to exist`,
		`expected no entity "worldspawn"`,
		`expected 3 entities "prop_dynamic", found 0`,
		`expected convar "missing" to be "1", but it does not exist`,
		`expected output containing "hello"`,
		`expected the plugin to fail with "x", but it did not fail`,
	}
	if len(recorder.errors) != len(want) {
		t.Fatalf("errors = %q, want %d", recorder.errors, len(want))
	}
	for i, message := range want {
		if !strings.Contains(recorder.errors[i], message) {
			t.Errorf("errors[%d] = %q, want %q", i, recorder.errors[i], message)
		}
	}
}
