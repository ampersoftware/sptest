package sptest

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ampersoftware/sptest/pkg/sourcemod"
	"github.com/ampersoftware/sptest/pkg/vm"
)

func newTestNatives(server sourcemod.Server) *testNatives {
	return &testNatives{server: server, nativeCalls: map[string]int{}, doubles: map[string]bool{}}
}

// testNatives implements sptest.inc for one test run.
type testNatives struct {
	server           sourcemod.Server
	checkedFailState bool            // the test called SPTest_AssertFailState
	assertions       int             // how many assertions the test made
	warnings         []string        // what the test reported with SPTest_Warn
	skipped          bool            // the test called SPTest_Skip
	skipReason       string          // the reason it gave SPTest_Skip
	nativeCalls      map[string]int  // calls to each mocked, stubbed or spied native
	doubles          map[string]bool // the natives the test mocked, stubbed or spied on
}

func (n *testNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"SPTest_GameConVar":              n.gameConVar,
		"SPTest_SetConVar":               n.setConVar,
		"SPTest_CreateEntity":            n.createEntity,
		"SPTest_Wait":                    n.wait,
		"SPTest_Advance":                 n.advance,
		"SPTest_StartMap":                n.startMap,
		"SPTest_Assert":                  n.assert,
		"SPTest_AssertEquals":            n.assertEquals,
		"SPTest_AssertFloatEquals":       n.assertFloatEquals,
		"SPTest_AssertStrEquals":         n.assertStrEquals,
		"SPTest_AssertEntityExists":      n.assertEntityExists,
		"SPTest_AssertEntityDoesntExist": n.assertEntityDoesntExist,
		"SPTest_AssertEntityCount":       n.assertEntityCount,
		"SPTest_AssertConVar":            n.assertConVar,
		"SPTest_AssertOutputContains":    n.assertOutputContains,
		"SPTest_AssertMessage":           n.assertMessage,
		"SPTest_AssertNoMessage":         n.assertNoMessage,
		"SPTest_AssertFailState":         n.assertFailState,
		"SPTest_Fail":                    n.fail,
		"SPTest_Warn":                    n.warn,
		"SPTest_Skip":                    n.skip,
		"SPTest_ExpectNoErrors":          n.expectNoErrors,
		"SPTest_ConnectClient":           n.connectClient,
		"SPTest_DisconnectClient":        n.disconnectClient,
		"SPTest_SetClientConVar":         n.setClientConVar,
		"SPTest_SetClientIP":             n.setClientIP,
		"SPTest_SetClientFlags":          n.setClientFlags,
		"SPTest_SetEntityNetClass":       n.setEntityNetClass,
		"SPTest_RunCommand":              n.runCommand,
		"SPTest_DamageEntity":            n.damageEntity,
		"SPTest_CallDetour":              n.callDetour,
		"SPTest_DefineItem":              n.defineItem,
		"SPTest_SetGameRoot":             n.setGameRoot,
		"SPTest_ForceRandomInt":          n.forceRandomInt,
		"SPTest_ForceRandomFloat":        n.forceRandomFloat,
		"SPTest_CountCalls":              n.countCalls,
		"SPTest_AssertEntityInput":       n.assertEntityInput,
		"SPTest_AssertCalled":            n.assertCalled,
		"SPTest_AssertNotCalled":         n.assertNotCalled,
		"SPTest_MockNative":              n.mockNative,
		"SPTest_MockNativeIfUsed":        n.mockNativeIfUsed,
		"SPTest_AddLibrary":              n.addLibrary,
		"SPTest_StubNative":              n.stubNative,
		"SPTest_SpyNative":               n.spyNative,
		"SPTest_NativeCalls":             n.countNativeCalls,
		"SPTest_AssertNativeCalled":      n.assertNativeCalled,
		"SPTest_AssertNativeNotCalled":   n.assertNativeNotCalled,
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

// SPTest_GameConVar(const char[] name, const char[] value)
func (n *testNatives) gameConVar(c vm.Call) int32 {
	n.server.AddConVar(c.String(1), c.String(2))
	return 0
}

// SPTest_SetConVar(const char[] name, const char[] value)
func (n *testNatives) setConVar(c vm.Call) int32 {
	n.check(c, n.server.SetConVar(c.String(1), c.String(2)))
	return 0
}

// SPTest_CreateEntity(const char[] classname)
func (n *testNatives) createEntity(c vm.Call) int32 {
	index, err := n.server.CreateEntity(c.String(1))
	n.check(c, err)
	return int32(index)
}

// SPTest_Wait(int frames = 1)
func (n *testNatives) wait(c vm.Call) int32 {
	frames := 1
	if c.Count() >= 1 {
		frames = c.Int(1)
	}
	n.check(c, n.server.RunFrames(frames))
	return 0
}

// SPTest_Advance(float seconds)
func (n *testNatives) advance(c vm.Call) int32 {
	n.check(c, n.server.Advance(c.Float(1)))
	return 0
}

// SPTest_StartMap(const char[] map)
func (n *testNatives) startMap(c vm.Call) int32 {
	n.check(c, n.server.StartMap(c.String(1)))
	return 0
}

// SPTest_Assert(bool condition, const char[] message = "", any ...)
func (n *testNatives) assert(c vm.Call) int32 {
	n.assertions++
	if !c.Bool(1) {
		n.failure(c, 2, "expected the condition to be true")
	}
	return 0
}

// SPTest_AssertEquals(any expected, any actual, const char[] message = "", any ...)
func (n *testNatives) assertEquals(c vm.Call) int32 {
	n.assertions++
	if c.Arg(1) != c.Arg(2) {
		n.failure(c, 3, fmt.Sprintf("expected %d, got %d", c.Arg(1), c.Arg(2)))
	}
	return 0
}

// SPTest_AssertFloatEquals(float expected, float actual, float tolerance = 0.0001, const char[] message = "", any ...)
func (n *testNatives) assertFloatEquals(c vm.Call) int32 {
	n.assertions++
	tolerance := float32(0.0001)
	if c.Count() >= 3 {
		tolerance = c.Float(3)
	}
	if math.Abs(float64(c.Float(1)-c.Float(2))) > float64(tolerance) {
		n.failure(c, 4, fmt.Sprintf("expected %g, got %g", c.Float(1), c.Float(2)))
	}
	return 0
}

// SPTest_AssertStrEquals(const char[] expected, const char[] actual, const char[] message = "", any ...)
func (n *testNatives) assertStrEquals(c vm.Call) int32 {
	n.assertions++
	if c.String(1) != c.String(2) {
		n.failure(c, 3, fmt.Sprintf("expected %q, got %q", c.String(1), c.String(2)))
	}
	return 0
}

// SPTest_AssertEntityExists(const char[] classname)
func (n *testNatives) assertEntityExists(c vm.Call) int32 {
	n.assertions++
	if len(n.server.Entities(c.String(1))) == 0 {
		n.failure(c, 0, fmt.Sprintf("expected an entity %q to exist, found none", c.String(1)))
	}
	return 0
}

// SPTest_AssertEntityDoesntExist(const char[] classname)
func (n *testNatives) assertEntityDoesntExist(c vm.Call) int32 {
	n.assertions++
	if indexes := n.server.Entities(c.String(1)); len(indexes) > 0 {
		n.failure(c, 0, fmt.Sprintf("expected no entity %q, found %d (indexes %v)", c.String(1), len(indexes), indexes))
	}
	return 0
}

// SPTest_AssertEntityCount(const char[] classname, int count)
func (n *testNatives) assertEntityCount(c vm.Call) int32 {
	n.assertions++
	if count := len(n.server.Entities(c.String(1))); count != c.Int(2) {
		n.failure(c, 0, fmt.Sprintf("expected %d entities %q, found %d", c.Int(2), c.String(1), count))
	}
	return 0
}

// SPTest_AssertConVar(const char[] name, const char[] value)
func (n *testNatives) assertConVar(c vm.Call) int32 {
	n.assertions++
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

// SPTest_AssertOutputContains(const char[] text)
func (n *testNatives) assertOutputContains(c vm.Call) int32 {
	n.assertions++
	output := n.server.Output()
	for _, line := range output {
		if strings.Contains(line, c.String(1)) {
			return 0
		}
	}
	n.failure(c, 0, fmt.Sprintf("expected output containing %q, got %q", c.String(1), output))
	return 0
}

// SPTest_AssertMessage(int client, MessageDest dest, const char[] text)
func (n *testNatives) assertMessage(c vm.Call) int32 {
	n.assertions++
	client, dest, text := c.Int(1), sourcemod.MessageDest(c.Arg(2)), c.String(3)
	sent := n.messagesTo(client)
	for _, m := range sent {
		if m.Matches(client, dest, text) {
			return 0
		}
	}
	expected := sourcemod.NewMessage(client, dest, text).String()
	n.failure(c, 0, fmt.Sprintf("expected a message like %q, the client got %q", expected, sent))
	return 0
}

// SPTest_AssertNoMessage(int client, MessageDest dest, const char[] text = "")
func (n *testNatives) assertNoMessage(c vm.Call) int32 {
	n.assertions++
	client, dest, text := c.Int(1), sourcemod.MessageDest(c.Arg(2)), ""
	if c.Count() >= 3 {
		text = c.String(3)
	}
	for _, m := range n.messagesTo(client) {
		if m.Matches(client, dest, text) {
			n.failure(c, 0, fmt.Sprintf("expected no message like %q, got %q", sourcemod.NewMessage(client, dest, text).String(), m.String()))
		}
	}
	return 0
}

// messagesTo returns the messages the plugin sent client.
func (n *testNatives) messagesTo(client int) []sourcemod.Message {
	var sent []sourcemod.Message
	for _, m := range n.server.Messages() {
		if m.Client == client {
			sent = append(sent, m)
		}
	}
	return sent
}

// SPTest_AssertFailState(const char[] text = "")
func (n *testNatives) assertFailState(c vm.Call) int32 {
	n.assertions++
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

// SPTest_Warn(const char[] message, any ...)
func (n *testNatives) warn(c vm.Call) int32 {
	n.warnings = append(n.warnings, sourcemod.Format(c, 1))
	return 0
}

// SPTest_Skip(const char[] reason, any ...)
func (n *testNatives) skip(c vm.Call) int32 {
	n.skipped = true
	n.skipReason = sourcemod.Format(c, 1)
	c.Throw("skipped: %s", n.skipReason) // ends the test; the suite reports it as skipped, not failed
	return 0
}

// SPTest_ExpectNoErrors()
//
// The test fails on any error anyway; this states that not raising one is
// what the test checks, so it counts as an assertion.
func (n *testNatives) expectNoErrors(vm.Call) int32 {
	n.assertions++
	return 0
}

// SPTest_Fail(const char[] message, any ...)
func (n *testNatives) fail(c vm.Call) int32 {
	c.Throw("%s", sourcemod.Format(c, 1))
	return 0
}

// SPTest_ConnectClient(const char[] name, ClientKind kind = ClientKind_Human, int accountId = 0)
func (n *testNatives) connectClient(c vm.Call) int32 {
	kind, accountID := sourcemod.ClientHuman, 0
	if c.Count() >= 2 {
		kind = sourcemod.ClientKind(c.Arg(2))
	}
	if c.Count() >= 3 {
		accountID = c.Int(3)
	}
	client, err := n.server.ConnectClient(c.String(1), kind, accountID)
	n.check(c, err)
	return int32(client)
}

// SPTest_DisconnectClient(int client)
func (n *testNatives) disconnectClient(c vm.Call) int32 {
	n.check(c, n.server.DisconnectClient(c.Int(1)))
	return 0
}

// SPTest_SetClientConVar(int client, const char[] name, const char[] value)
func (n *testNatives) setClientConVar(c vm.Call) int32 {
	n.check(c, n.server.SetClientConVar(c.Int(1), c.String(2), c.String(3)))
	return 0
}

// SPTest_SetClientIP(int client, const char[] ip)
func (n *testNatives) setClientIP(c vm.Call) int32 {
	n.check(c, n.server.SetClientIP(c.Int(1), c.String(2)))
	return 0
}

// SPTest_SetClientFlags(int client, int flags)
func (n *testNatives) setClientFlags(c vm.Call) int32 {
	n.check(c, n.server.SetClientFlags(c.Int(1), c.Int(2)))
	return 0
}

// SPTest_SetEntityNetClass(int entity, const char[] netClass)
func (n *testNatives) setEntityNetClass(c vm.Call) int32 {
	n.check(c, n.server.SetEntityNetClass(c.Int(1), c.String(2)))
	return 0
}

// SPTest_RunCommand(int client, const char[] command, any ...)
func (n *testNatives) runCommand(c vm.Call) int32 {
	n.check(c, n.server.RunCommand(c.Int(1), sourcemod.Format(c, 2)))
	return 0
}

// SPTest_DamageEntity(int victim, int attacker, float damage, int damageType = 0)
func (n *testNatives) damageEntity(c vm.Call) int32 {
	damageType := 0
	if c.Count() >= 4 {
		damageType = c.Int(4)
	}
	dealt, err := n.server.DamageEntity(c.Int(1), c.Int(2), c.Float(3), damageType)
	n.check(c, err)
	return vm.Float(dealt)
}

// SPTest_CallDetour(const char[] name, any &returnValue, any thisPtr = 0, any ...)
// reads each variadic argument by the type gamedata gives it: a vector is a
// float[3], a string a char[], anything else one cell.
func (n *testNatives) callDetour(c vm.Call) int32 {
	name := c.String(1)
	argTypes, ok := n.server.DetourArgTypes(name)
	if !ok {
		c.Throw("the plugin has not created a detour of %q", name)
	}
	this := int32(0)
	if c.Count() >= 3 {
		this = c.Arg(3)
	}
	if c.Count()-3 != len(argTypes) {
		c.Throw("%s takes %d arguments, got %d", name, len(argTypes), max(c.Count()-3, 0))
	}
	params := make([]any, len(argTypes))
	for i, argType := range argTypes {
		arg := 4 + i
		switch argType {
		case "vector", "vectorptr":
			cells := c.Array(arg, 3)
			params[i] = [3]float32{vm.CellFloat(cells[0]), vm.CellFloat(cells[1]), vm.CellFloat(cells[2])}
		case "charptr", "string":
			params[i] = c.String(arg)
		case "float":
			params[i] = vm.CellFloat(c.Ref(arg))
		default:
			params[i] = c.Ref(arg)
		}
	}
	result, value, err := n.server.CallDetour(name, this, params...)
	n.check(c, err)
	c.SetRef(2, value)
	return result
}

// SPTest_DefineItem(int itemDefIndex, int slot)
func (n *testNatives) defineItem(c vm.Call) int32 {
	n.server.DefineItem(c.Int(1), c.Int(2))
	return 0
}

// SPTest_SetGameRoot(const char[] path) resolves a relative path against the current game root.
func (n *testNatives) setGameRoot(c vm.Call) int32 {
	path := filepath.FromSlash(c.String(1))
	if !filepath.IsAbs(path) {
		path = filepath.Join(n.server.GameRoot(), path)
	}
	n.server.SetGameRoot(path)
	return 0
}

// SPTest_ForceRandomInt(int value)
func (n *testNatives) forceRandomInt(c vm.Call) int32 {
	n.server.ForceRandomInt(c.Int(1))
	return 0
}

// SPTest_ForceRandomFloat(float value)
func (n *testNatives) forceRandomFloat(c vm.Call) int32 {
	n.server.ForceRandomFloat(c.Float(1))
	return 0
}

// matchingCalls returns the recorded calls containing text.
func (n *testNatives) matchingCalls(text string) []string {
	var matches []string
	for _, call := range n.server.Calls() {
		if strings.Contains(call, text) {
			matches = append(matches, call)
		}
	}
	return matches
}

// SPTest_CountCalls(const char[] text)
func (n *testNatives) countCalls(c vm.Call) int32 {
	return int32(len(n.matchingCalls(c.String(1))))
}

// SPTest_AssertEntityInput(int entity, const char[] input, const char[] value = "")
func (n *testNatives) assertEntityInput(c vm.Call) int32 {
	n.assertions++
	entity, input, value := c.Int(1), c.String(2), ""
	if c.Count() >= 3 {
		value = c.String(3)
	}
	inputs := n.server.EntityInputs(entity)
	for _, received := range inputs {
		if strings.EqualFold(received.Name, input) && (value == "" || received.Value == value) {
			return 0
		}
	}
	expected := input
	if value != "" {
		expected += "(" + value + ")"
	}
	n.failure(c, 0, fmt.Sprintf("expected entity %d to receive input %s, got %v", entity, expected, inputs))
	return 0
}

// SPTest_AssertCalled(const char[] text)
func (n *testNatives) assertCalled(c vm.Call) int32 {
	n.assertions++
	if len(n.matchingCalls(c.String(1))) == 0 {
		n.failure(c, 0, fmt.Sprintf("expected a call containing %q, got %q", c.String(1), n.server.Calls()))
	}
	return 0
}

// SPTest_AssertNotCalled(const char[] text)
func (n *testNatives) assertNotCalled(c vm.Call) int32 {
	n.assertions++
	if matches := n.matchingCalls(c.String(1)); len(matches) > 0 {
		n.failure(c, 0, fmt.Sprintf("expected no call containing %q, got %q", c.String(1), matches))
	}
	return 0
}

// importedNative returns the native name string argument 1 gives, raising a
// script error unless the plugin imports it, which catches a misspelt name.
func (n *testNatives) importedNative(c vm.Call) string {
	name := c.String(1)
	if !slices.Contains(c.Plugin().Natives(), name) {
		c.Throw("the plugin does not use a native called %q", name)
	}
	return name
}

// double binds fn to the native called name, counting its calls.
func (n *testNatives) double(plugin vm.Plugin, name string, fn vm.NativeFunc) {
	n.doubles[name] = true
	plugin.Bind(name, func(c vm.Call) int32 {
		n.nativeCalls[name]++
		return fn(c)
	})
}

// SPTest_MockNative(const char[] name, Function fake) makes the native call fake
// with the arguments it was called with, cell for cell: the fake and the
// plugin share their memory, so a fake declared with the native's parameters
// reads strings and arrays and writes references as the native would.
func (n *testNatives) mockNative(c vm.Call) int32 {
	n.mock(c, n.importedNative(c))
	return 0
}

// SPTest_MockNativeIfUsed(const char[] name, Function fake) mocks the native when
// the plugin uses it and returns whether it did, for fakes of a whole
// extension, most of whose natives a plugin never calls.
func (n *testNatives) mockNativeIfUsed(c vm.Call) int32 {
	name := c.String(1)
	if !slices.Contains(c.Plugin().Natives(), name) {
		return 0
	}
	n.mock(c, name)
	return 1
}

// mock binds the native called name to the fake function argument 2 gives.
func (n *testNatives) mock(c vm.Call, name string) {
	fake := c.Func(2)
	if !c.Plugin().IsValidFunc(fake) {
		c.Throw("the fake for %s is not a function", name)
	}
	n.double(c.Plugin(), name, func(call vm.Call) int32 {
		args := make([]any, call.Count())
		for i := range args {
			args[i] = call.Arg(i + 1)
		}
		result, err := call.Plugin().Invoke(fake, args...)
		if runtimeErr := (*vm.RuntimeError)(nil); errors.As(err, &runtimeErr) {
			call.Throw("%s", runtimeErr.Message)
		} else if err != nil {
			call.Throw("%v", err)
		}
		return result
	})
}

// SPTest_AddLibrary(const char[] name)
func (n *testNatives) addLibrary(c vm.Call) int32 {
	n.server.AddLibrary(c.String(1))
	return 0
}

// SPTest_StubNative(const char[] name, any value = 0) makes the native do nothing but return value.
func (n *testNatives) stubNative(c vm.Call) int32 {
	name, value := n.importedNative(c), int32(0)
	if c.Count() >= 2 {
		value = c.Arg(2)
	}
	n.double(c.Plugin(), name, func(vm.Call) int32 { return value })
	return 0
}

// SPTest_SpyNative(const char[] name) counts the native's calls and keeps what it does.
func (n *testNatives) spyNative(c vm.Call) int32 {
	name := n.importedNative(c)
	if n.doubles[name] {
		return 0 // already counted
	}
	fn, ok := c.Plugin().Native(name)
	if !ok {
		c.Throw("%s is not implemented, so there is nothing to spy on; use SPTest_MockNative or SPTest_StubNative", name)
	}
	n.double(c.Plugin(), name, fn)
	return 0
}

// doubledNative returns the native name string argument 1 gives, raising a
// script error unless the test mocked, stubbed or spied on it, without which
// its calls are not counted.
func (n *testNatives) doubledNative(c vm.Call) string {
	name := n.importedNative(c)
	if !n.doubles[name] {
		c.Throw("calls to %s are not counted; call SPTest_SpyNative, SPTest_MockNative or SPTest_StubNative first", name)
	}
	return name
}

// SPTest_NativeCalls(const char[] name)
func (n *testNatives) countNativeCalls(c vm.Call) int32 {
	return int32(n.nativeCalls[n.doubledNative(c)])
}

// SPTest_AssertNativeCalled(const char[] name, int times = -1), where -1 means at least once.
func (n *testNatives) assertNativeCalled(c vm.Call) int32 {
	n.assertions++
	name, times := n.doubledNative(c), -1
	if c.Count() >= 2 {
		times = c.Int(2)
	}
	calls := n.nativeCalls[name]
	switch {
	case times < 0 && calls == 0:
		n.failure(c, 0, fmt.Sprintf("expected %s to be called, but it was not", name))
	case times >= 0 && calls != times:
		n.failure(c, 0, fmt.Sprintf("expected %s to be called %d times, got %d", name, times, calls))
	}
	return 0
}

// SPTest_AssertNativeNotCalled(const char[] name)
func (n *testNatives) assertNativeNotCalled(c vm.Call) int32 {
	n.assertions++
	name := n.doubledNative(c)
	if calls := n.nativeCalls[name]; calls > 0 {
		n.failure(c, 0, fmt.Sprintf("expected %s not to be called, got %d calls", name, calls))
	}
	return 0
}
