package sptest

import (
	"fmt"
	"math"
	"strings"

	"github.com/ampersoftware/sptest/pkg/sourcemod"
	"github.com/ampersoftware/sptest/pkg/vm"
)

func newTestNatives(server sourcemod.Server) *testNatives {
	return &testNatives{server: server}
}

// testNatives implements sptest.inc for one test run.
type testNatives struct {
	server           sourcemod.Server
	checkedFailState bool // the test called AssertFailState
}

func (n *testNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GameConVar":              n.gameConVar,
		"SetConVar":               n.setConVar,
		"CreateEntity":            n.createEntity,
		"Wait":                    n.wait,
		"Advance":                 n.advance,
		"StartMap":                n.startMap,
		"TriggerEvent":            n.triggerEvent,
		"Assert":                  n.assert,
		"AssertEquals":            n.assertEquals,
		"AssertFloatEquals":       n.assertFloatEquals,
		"AssertStrEquals":         n.assertStrEquals,
		"AssertEntityExists":      n.assertEntityExists,
		"AssertEntityDoesntExist": n.assertEntityDoesntExist,
		"AssertEntityCount":       n.assertEntityCount,
		"AssertConVar":            n.assertConVar,
		"AssertOutputContains":    n.assertOutputContains,
		"AssertFailState":         n.assertFailState,
		"Fail":                    n.fail,
	}
}

// check raises the errors a server action returned as a script error in the test.
func (n *testNatives) check(c vm.Call, err error) {
	if err != nil {
		c.Throw("%v", err)
	}
}

// failure ends the test with message, followed by the custom message in
// argument messageArg (formatted with the arguments after it) when one was given.
func (n *testNatives) failure(c vm.Call, messageArg int, message string) {
	if messageArg > 0 && c.Count() >= messageArg {
		if custom := sourcemod.Format(c, messageArg); custom != "" {
			message = custom + ": " + message
		}
	}
	c.Throw("%s", message)
}

// GameConVar(const char[] name, const char[] value)
func (n *testNatives) gameConVar(c vm.Call) int32 {
	n.server.AddConVar(c.String(1), c.String(2))
	return 0
}

// SetConVar(const char[] name, const char[] value)
func (n *testNatives) setConVar(c vm.Call) int32 {
	n.check(c, n.server.SetConVar(c.String(1), c.String(2)))
	return 0
}

// CreateEntity(const char[] classname)
func (n *testNatives) createEntity(c vm.Call) int32 {
	index, err := n.server.CreateEntity(c.String(1))
	n.check(c, err)
	return int32(index)
}

// Wait(int frames = 1)
func (n *testNatives) wait(c vm.Call) int32 {
	frames := 1
	if c.Count() >= 1 {
		frames = c.Int(1)
	}
	n.check(c, n.server.RunFrames(frames))
	return 0
}

// Advance(float seconds)
func (n *testNatives) advance(c vm.Call) int32 {
	n.check(c, n.server.Advance(c.Float(1)))
	return 0
}

// StartMap(const char[] map)
func (n *testNatives) startMap(c vm.Call) int32 {
	n.check(c, n.server.StartMap(c.String(1)))
	return 0
}

// TriggerEvent(const char[] name, any ...) with key/value string pairs.
func (n *testNatives) triggerEvent(c vm.Call) int32 {
	if (c.Count()-1)%2 != 0 {
		c.Throw("event fields must come in key/value pairs")
	}
	fields := map[string]any{}
	for i := 2; i < c.Count(); i += 2 {
		fields[c.String(i)] = c.String(i + 1)
	}
	n.check(c, n.server.FireEvent(c.String(1), fields))
	return 0
}

// Assert(bool condition, const char[] message = "", any ...)
func (n *testNatives) assert(c vm.Call) int32 {
	if !c.Bool(1) {
		n.failure(c, 2, "expected the condition to be true")
	}
	return 0
}

// AssertEquals(any expected, any actual, const char[] message = "", any ...)
func (n *testNatives) assertEquals(c vm.Call) int32 {
	if c.Arg(1) != c.Arg(2) {
		n.failure(c, 3, fmt.Sprintf("expected %d, got %d", c.Arg(1), c.Arg(2)))
	}
	return 0
}

// AssertFloatEquals(float expected, float actual, float tolerance = 0.0001, const char[] message = "", any ...)
func (n *testNatives) assertFloatEquals(c vm.Call) int32 {
	tolerance := float32(0.0001)
	if c.Count() >= 3 {
		tolerance = c.Float(3)
	}
	if math.Abs(float64(c.Float(1)-c.Float(2))) > float64(tolerance) {
		n.failure(c, 4, fmt.Sprintf("expected %g, got %g", c.Float(1), c.Float(2)))
	}
	return 0
}

// AssertStrEquals(const char[] expected, const char[] actual, const char[] message = "", any ...)
func (n *testNatives) assertStrEquals(c vm.Call) int32 {
	if c.String(1) != c.String(2) {
		n.failure(c, 3, fmt.Sprintf("expected %q, got %q", c.String(1), c.String(2)))
	}
	return 0
}

// AssertEntityExists(const char[] classname)
func (n *testNatives) assertEntityExists(c vm.Call) int32 {
	if len(n.server.Entities(c.String(1))) == 0 {
		n.failure(c, 0, fmt.Sprintf("expected an entity %q to exist, found none", c.String(1)))
	}
	return 0
}

// AssertEntityDoesntExist(const char[] classname)
func (n *testNatives) assertEntityDoesntExist(c vm.Call) int32 {
	if indexes := n.server.Entities(c.String(1)); len(indexes) > 0 {
		n.failure(c, 0, fmt.Sprintf("expected no entity %q, found %d (indexes %v)", c.String(1), len(indexes), indexes))
	}
	return 0
}

// AssertEntityCount(const char[] classname, int count)
func (n *testNatives) assertEntityCount(c vm.Call) int32 {
	if count := len(n.server.Entities(c.String(1))); count != c.Int(2) {
		n.failure(c, 0, fmt.Sprintf("expected %d entities %q, found %d", c.Int(2), c.String(1), count))
	}
	return 0
}

// AssertConVar(const char[] name, const char[] value)
func (n *testNatives) assertConVar(c vm.Call) int32 {
	name, value := c.String(1), c.String(2)
	conVar, ok := n.server.ConVar(name)
	switch {
	case !ok:
		n.failure(c, 0, fmt.Sprintf("expected convar %q to be %q, but it does not exist", name, value))
	case conVar.String() != value:
		n.failure(c, 0, fmt.Sprintf("expected convar %q to be %q, got %q", name, value, conVar.String()))
	}
	return 0
}

// AssertOutputContains(const char[] text)
func (n *testNatives) assertOutputContains(c vm.Call) int32 {
	output := n.server.Output()
	for _, line := range output {
		if strings.Contains(line, c.String(1)) {
			return 0
		}
	}
	n.failure(c, 0, fmt.Sprintf("expected output containing %q, got %q", c.String(1), output))
	return 0
}

// AssertFailState(const char[] text = "")
func (n *testNatives) assertFailState(c vm.Call) int32 {
	n.checkedFailState = true
	text := ""
	if c.Count() >= 1 {
		text = c.String(1)
	}
	message, failed := n.server.FailState()
	switch {
	case !failed:
		n.failure(c, 0, "expected the plugin to call SetFailState, but it did not")
	case !strings.Contains(message, text):
		n.failure(c, 0, fmt.Sprintf("expected the plugin to fail with %q, got %q", text, message))
	}
	return 0
}

// Fail(const char[] message, any ...)
func (n *testNatives) fail(c vm.Call) int32 {
	c.Throw("%s", sourcemod.Format(c, 1))
	return 0
}
