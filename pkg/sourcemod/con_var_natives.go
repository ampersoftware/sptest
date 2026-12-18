package sourcemod

import (
	"slices"

	"github.com/ampersoftware/sptest/pkg/vm"
)

// ConVarBounds values.
const (
	conVarBoundUpper int32 = 0
	conVarBoundLower int32 = 1
)

func newConVarNatives(s *server) *conVarNatives {
	return &conVarNatives{s: s}
}

// conVarNatives implements convar creation, lookup, reading and writing.
type conVarNatives struct {
	s *server
}

func (n *conVarNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"CreateConVar":             n.createConVar,
		"FindConVar":               n.findConVar,
		"AutoExecConfig":           n.autoExecConfig,
		"ConVar.IntValue.get":      n.intValue,
		"ConVar.IntValue.set":      n.setInt,
		"ConVar.FloatValue.get":    n.floatValue,
		"ConVar.FloatValue.set":    n.setFloat,
		"ConVar.BoolValue.get":     n.boolValue,
		"ConVar.BoolValue.set":     n.setBool,
		"ConVar.SetString":         n.setString,
		"ConVar.SetInt":            n.setInt,
		"ConVar.SetFloat":          n.setFloat,
		"ConVar.SetBool":           n.setBool,
		"ConVar.GetString":         n.getString,
		"ConVar.GetDefault":        n.getDefault,
		"ConVar.GetName":           n.getName,
		"ConVar.RestoreDefault":    n.restoreDefault,
		"ConVar.AddChangeHook":     n.addChangeHook,
		"GetConVarInt":             n.intValue,
		"GetConVarFloat":           n.floatValue,
		"GetConVarBool":            n.boolValue,
		"GetConVarString":          n.getString,
		"SetConVarInt":             n.setInt,
		"SetConVarFloat":           n.setFloat,
		"SetConVarBool":            n.setBool,
		"SetConVarString":          n.setString,
		"HookConVarChange":         n.addChangeHook,
		"ConVar.Flags.get":         n.getFlags,
		"GetConVarFlags":           n.getFlags,
		"ConVar.Flags.set":         n.setFlags,
		"SetConVarFlags":           n.setFlags,
		"ConVar.GetBounds":         n.getBounds,
		"GetConVarBounds":          n.getBounds,
		"ConVar.SetBounds":         n.setBounds,
		"SetConVarBounds":          n.setBounds,
		"ConVar.GetDescription":    n.getDescription,
		"ConVar.Plugin.get":        n.getPlugin,
		"GetConVarDefault":         n.getDefault,
		"GetConVarName":            n.getName,
		"ResetConVar":              n.restoreDefault,
		"ConVar.RemoveChangeHook":  n.removeChangeHook,
		"UnhookConVarChange":       n.removeChangeHook,
		"ConVar.ReplicateToClient": n.replicateToClient,
		"SendConVarValue":          n.sendConVarValue,
		"QueryClientConVar":        n.queryClientConVar,
	}
}

// conVar returns the convar behind handle argument 1.
func (n *conVarNatives) conVar(c vm.Call) *conVar {
	cv, ok := n.s.handles.get(c, 1).(*conVar)
	if !ok {
		c.Throw("handle %x is not a ConVar", c.Arg(1))
	}
	return cv
}

// CreateConVar(const char[] name, const char[] defaultValue, const char[] description="", int flags=0, ...)
// returns the existing convar when one already has the name, like SourceMod.
func (n *conVarNatives) createConVar(c vm.Call) int32 {
	description, flags := "", int32(0)
	if c.Count() >= 3 {
		description = c.String(3)
	}
	if c.Count() >= 4 {
		flags = c.Arg(4)
	}
	name := c.String(1)
	if name == "" {
		c.Throw("Convar with blank name is not permitted")
	}
	_, existed := n.s.ConVar(name)
	cv := n.s.registerConVar(name, c.String(2), description, flags)
	if !existed {
		cv.plugin = true
		if c.Count() >= 6 {
			cv.hasMin, cv.minimum = c.Bool(5), c.Float(6)
		}
		if c.Count() >= 8 {
			cv.hasMax, cv.maximum = c.Bool(7), c.Float(8)
		}
	}
	return cv.handle
}

// FindConVar(const char[] name) returns null for a convar that does not exist.
func (n *conVarNatives) findConVar(c vm.Call) int32 {
	cv, ok := n.s.ConVar(c.String(1))
	if !ok {
		return 0
	}
	return cv.(*conVar).handle
}

// AutoExecConfig(bool autoCreate=true, const char[] name="", const char[] folder="sourcemod")
// does nothing: the fake has no cfg files to execute.
func (n *conVarNatives) autoExecConfig(c vm.Call) int32 {
	return 0
}

func (n *conVarNatives) intValue(c vm.Call) int32 { return int32(n.conVar(c).Int()) }

func (n *conVarNatives) floatValue(c vm.Call) int32 { return vm.Float(n.conVar(c).Float()) }

func (n *conVarNatives) boolValue(c vm.Call) int32 { return vm.Bool(n.conVar(c).Bool()) }

func (n *conVarNatives) setString(c vm.Call) int32 {
	n.conVar(c).SetString(c.String(2))
	return 0
}

func (n *conVarNatives) setInt(c vm.Call) int32 {
	n.conVar(c).setInt(c.Arg(2))
	return 0
}

func (n *conVarNatives) setFloat(c vm.Call) int32 {
	n.conVar(c).setFloat(c.Float(2))
	return 0
}

func (n *conVarNatives) setBool(c vm.Call) int32 {
	n.conVar(c).setInt(vm.Bool(c.Bool(2)))
	return 0
}

// ConVar.GetString(char[] value, int maxlength)
func (n *conVarNatives) getString(c vm.Call) int32 {
	return c.SetString(2, c.Arg(3), n.conVar(c).String())
}

// ConVar.GetDefault(char[] value, int maxlength)
func (n *conVarNatives) getDefault(c vm.Call) int32 {
	return c.SetString(2, c.Arg(3), n.conVar(c).Default())
}

// ConVar.GetName(char[] name, int maxlength)
func (n *conVarNatives) getName(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.conVar(c).Name())
	return 0
}

// ConVar.RestoreDefault(bool replicate=false, bool notify=false)
func (n *conVarNatives) restoreDefault(c vm.Call) int32 {
	cv := n.conVar(c)
	cv.SetString(cv.Default())
	return 1
}

// ConVar.AddChangeHook(ConVarChanged callback)
func (n *conVarNatives) addChangeHook(c vm.Call) int32 {
	cv := n.conVar(c)
	cv.changeHooks = append(cv.changeHooks, c.Func(2))
	return 0
}

// Flags.get
func (n *conVarNatives) getFlags(c vm.Call) int32 { return n.conVar(c).flags }

// Flags.set(int flags)
func (n *conVarNatives) setFlags(c vm.Call) int32 {
	n.conVar(c).flags = c.Arg(2)
	return 0
}

// GetBounds(ConVarBounds type, float &value) writes the bound even when the
// convar has none, like SourceMod.
func (n *conVarNatives) getBounds(c vm.Call) int32 {
	cv := n.conVar(c)
	switch c.Arg(2) {
	case conVarBoundUpper:
		c.SetRefFloat(3, cv.maximum)
		return vm.Bool(cv.hasMax)
	case conVarBoundLower:
		c.SetRefFloat(3, cv.minimum)
		return vm.Bool(cv.hasMin)
	}
	c.Throw("Invalid ConVarBounds value %d", c.Arg(2))
	return 0
}

// SetBounds(ConVarBounds type, bool set, float value=0.0) leaves the value
// as it is, like Source.
func (n *conVarNatives) setBounds(c vm.Call) int32 {
	cv := n.conVar(c)
	value := float32(0)
	if c.Count() >= 4 {
		value = c.Float(4)
	}
	switch c.Arg(2) {
	case conVarBoundUpper:
		cv.hasMax, cv.maximum = c.Bool(3), value
	case conVarBoundLower:
		cv.hasMin, cv.minimum = c.Bool(3), value
	default:
		c.Throw("Invalid ConVarBounds value %d", c.Arg(2))
	}
	return 1
}

// GetDescription(char[] buffer, int maxlength)
func (n *conVarNatives) getDescription(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.conVar(c).description)
	return 0
}

// Plugin.get returns the plugin that created the convar, null for a game convar.
func (n *conVarNatives) getPlugin(c vm.Call) int32 {
	if n.conVar(c).plugin {
		return n.s.self
	}
	return 0
}

// RemoveChangeHook(ConVarChanged callback) raises SourceMod's errors for a
// convar with no hooks or a callback that is not one of them.
func (n *conVarNatives) removeChangeHook(c vm.Call) int32 {
	cv := n.conVar(c)
	if len(cv.changeHooks) == 0 {
		c.Throw("Convar \"%s\" has no active hook", cv.name)
	}
	i := slices.Index(cv.changeHooks, c.Func(2))
	if i < 0 {
		c.Throw("Invalid hook callback specified for convar \"%s\"", cv.name)
	}
	cv.changeHooks = slices.Delete(cv.changeHooks, i, i+1)
	return 1
}

// replicate records sending a convar's value to a client's game, which
// only a connected human can receive.
func (n *conVarNatives) replicate(c vm.Call, cv *conVar, clientArg int, value string) int32 {
	cl := newClientNatives(n.s).connected(c, clientArg)
	if cl.fake() {
		c.Throw("Client %d is fake and cannot be targeted", cl.index)
	}
	n.s.record("SendConVarValue", cl.index, cv.name, value)
	return 1
}

// ReplicateToClient(int client, const char[] value)
func (n *conVarNatives) replicateToClient(c vm.Call) int32 {
	return n.replicate(c, n.conVar(c), 2, c.String(3))
}

// SendConVarValue(int client, Handle convar, const char[] value)
func (n *conVarNatives) sendConVarValue(c vm.Call) int32 {
	cv, ok := n.s.handles.get(c, 2).(*conVar)
	if !ok {
		c.Throw("handle %x is not a ConVar", c.Arg(2))
	}
	return n.replicate(c, cv, 1, c.String(3))
}

// QueryClientConVar(int client, const char[] cvarName, ConVarQueryFinished callback, any value=0)
// returns a cookie, and the client answers on the next frame with the value
// SetClientConVar gave it. Fake clients cannot be queried: it returns 0.
func (n *conVarNatives) queryClientConVar(c vm.Call) int32 {
	cl := newClientNatives(n.s).connected(c, 1)
	if cl.fake() {
		return 0
	}
	value := int32(0)
	if c.Count() >= 4 {
		value = c.Arg(4)
	}
	n.s.nextCookie++
	n.s.queries = append(n.s.queries, newConVarQuery(n.s.nextCookie, cl.index, c.String(2), c.Func(3), value))
	return n.s.nextCookie
}
