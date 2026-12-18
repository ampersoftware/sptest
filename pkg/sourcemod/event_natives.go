package sourcemod

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newEventNatives(s *server) *eventNatives {
	return &eventNatives{s: s}
}

// eventNatives implements game event hooks and reading the fields of an
// event the test fired.
type eventNatives struct {
	s *server
}

func (n *eventNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"HookEvent":                   n.hookEvent,
		"HookEventEx":                 n.hookEvent,
		"UnhookEvent":                 n.unhookEvent,
		"Event.GetInt":                n.getInt,
		"Event.GetFloat":              n.getFloat,
		"Event.GetBool":               n.getBool,
		"Event.GetString":             n.getString,
		"Event.SetInt":                n.set,
		"Event.SetFloat":              n.setFloat,
		"Event.SetBool":               n.set,
		"Event.SetString":             n.setString,
		"Event.GetName":               n.getName,
		"GetEventName":                n.getName,
		"Event.FireToClient":          n.fireToClient,
		"GetEventInt":                 n.getInt,
		"GetEventFloat":               n.getFloat,
		"GetEventBool":                n.getBool,
		"GetEventString":              n.getString,
		"SetEventInt":                 n.set,
		"SetEventFloat":               n.setFloat,
		"SetEventBool":                n.set,
		"SetEventString":              n.setString,
		"CreateEvent":                 n.createEvent,
		"Event.Fire":                  n.fire,
		"FireEvent":                   n.fire,
		"Event.Cancel":                n.cancel,
		"CancelCreatedEvent":          n.cancel,
		"Event.BroadcastDisabled.get": n.broadcastDisabled,
		"Event.BroadcastDisabled.set": n.setBroadcastDisabled,
		"SetEventBroadcast":           n.setBroadcastDisabled,
	}
}

// event returns the event behind handle argument 1.
func (n *eventNatives) event(c vm.Call) *event {
	e, ok := n.s.handles.get(c, 1).(*event)
	if !ok {
		c.Throw("handle %x is not an Event", c.Arg(1))
	}
	return e
}

// field returns the text of field key, or "" when the event lacks it.
func (n *eventNatives) field(c vm.Call) (string, bool) {
	value, ok := n.event(c).fields[c.String(2)]
	if !ok {
		return "", false
	}
	switch v := value.(type) {
	case bool:
		return strconv.Itoa(int(vm.Bool(v))), true
	default:
		return fmt.Sprint(v), true
	}
}

// HookEvent(const char[] name, EventHook callback, EventHookMode mode=EventHookMode_Post)
func (n *eventNatives) hookEvent(c vm.Call) int32 {
	mode := eventHookModePost
	if c.Count() >= 3 {
		mode = c.Arg(3)
	}
	name := strings.ToLower(c.String(1))
	n.s.events[name] = append(n.s.events[name], newEventHook(c.Func(2), mode))
	return 1
}

// CreateEvent(const char[] name, bool force=false) creates an event to fill
// in and fire. Every event name exists, since the fake has no game resource files.
func (n *eventNatives) createEvent(c vm.Call) int32 {
	return n.s.handles.alloc(newEvent(c.String(1), nil))
}

// Event.Fire(bool dontBroadcast=false) / FireEvent(Handle event, bool dontBroadcast=false)
// runs the event's hooks and closes it.
func (n *eventNatives) fire(c vm.Call) int32 {
	e := n.event(c)
	if c.Count() >= 2 && c.Bool(2) {
		e.dontBroadcast = true // the argument only adds to BroadcastDisabled
	}
	n.s.dispatchEvent(e, c.Arg(1))
	return 1
}

// Event.Cancel() / CancelCreatedEvent(Handle event) closes an event without firing it.
func (n *eventNatives) cancel(c vm.Call) int32 {
	n.event(c)
	n.s.handles.free(c.Arg(1))
	return 0
}

// Event.BroadcastDisabled.get
func (n *eventNatives) broadcastDisabled(c vm.Call) int32 {
	return vm.Bool(n.event(c).dontBroadcast)
}

// Event.BroadcastDisabled.set
func (n *eventNatives) setBroadcastDisabled(c vm.Call) int32 {
	n.event(c).dontBroadcast = c.Bool(2)
	return 0
}

// UnhookEvent(const char[] name, EventHook callback, EventHookMode mode=EventHookMode_Post)
func (n *eventNatives) unhookEvent(c vm.Call) int32 {
	name := strings.ToLower(c.String(1))
	hooks := n.s.events[name]
	for i, hook := range hooks {
		if hook.callback == c.Func(2) {
			n.s.events[name] = append(hooks[:i], hooks[i+1:]...)
			return 0
		}
	}
	c.Throw("game event %q has no hook for %s", name, n.s.plugin.FuncName(c.Func(2)))
	return 0
}

// Event.GetInt(const char[] key, int defValue=0)
func (n *eventNatives) getInt(c vm.Call) int32 {
	text, ok := n.field(c)
	if !ok {
		return n.defaultArg(c, 3)
	}
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0
	}
	return int32(number)
}

// Event.GetFloat(const char[] key, float defValue=0.0)
func (n *eventNatives) getFloat(c vm.Call) int32 {
	text, ok := n.field(c)
	if !ok {
		return n.defaultArg(c, 3)
	}
	number, err := strconv.ParseFloat(text, 32)
	if err != nil {
		return 0
	}
	return vm.Float(float32(number))
}

// Event.GetBool(const char[] key, bool defValue=false)
func (n *eventNatives) getBool(c vm.Call) int32 {
	text, ok := n.field(c)
	if !ok {
		return n.defaultArg(c, 3)
	}
	return vm.Bool(text != "" && text != "0" && text != "false")
}

// Event.GetString(const char[] key, char[] value, int maxlength, const char[] defvalue="")
func (n *eventNatives) getString(c vm.Call) int32 {
	text, ok := n.field(c)
	if !ok && c.Count() >= 5 {
		text = c.String(5)
	}
	c.SetString(3, c.Arg(4), text)
	return 0
}

// Event.SetInt / Event.SetBool(const char[] key, int value)
func (n *eventNatives) set(c vm.Call) int32 {
	n.event(c).fields[c.String(2)] = c.Arg(3)
	return 0
}

// Event.SetFloat(const char[] key, float value)
func (n *eventNatives) setFloat(c vm.Call) int32 {
	n.event(c).fields[c.String(2)] = c.Float(3)
	return 0
}

// Event.SetString(const char[] key, const char[] value)
func (n *eventNatives) setString(c vm.Call) int32 {
	n.event(c).fields[c.String(2)] = c.String(3)
	return 0
}

// Event.GetName(char[] name, int maxlength)
func (n *eventNatives) getName(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.event(c).name)
	return 0
}

// defaultArg returns the default value argument arg, or 0 when it was not passed.
func (n *eventNatives) defaultArg(c vm.Call, arg int) int32 {
	if c.Count() >= arg {
		return c.Arg(arg)
	}
	return 0
}

// FireToClient(int client) sends the event to one client's game, which the
// fake records; the event stays open, unlike Fire.
func (n *eventNatives) fireToClient(c vm.Call) int32 {
	e := n.event(c)
	cl := newClientNatives(n.s).inGame(c, 2)
	n.s.record("Event.FireToClient", cl.index, e.name)
	return 0
}
