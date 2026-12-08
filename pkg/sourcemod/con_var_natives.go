package sourcemod

import (
	"strconv"

	"github.com/ampersoftware/sptest/pkg/vm"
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
		"CreateConVar":          n.createConVar,
		"FindConVar":            n.findConVar,
		"AutoExecConfig":        n.autoExecConfig,
		"ConVar.IntValue.get":   n.intValue,
		"ConVar.IntValue.set":   n.setInt,
		"ConVar.FloatValue.get": n.floatValue,
		"ConVar.FloatValue.set": n.setFloat,
		"ConVar.BoolValue.get":  n.boolValue,
		"ConVar.BoolValue.set":  n.setBool,
		"ConVar.SetString":      n.setString,
		"ConVar.SetInt":         n.setInt,
		"ConVar.SetFloat":       n.setFloat,
		"ConVar.SetBool":        n.setBool,
		"ConVar.GetString":      n.getString,
		"ConVar.GetDefault":     n.getDefault,
		"ConVar.GetName":        n.getName,
		"ConVar.RestoreDefault": n.restoreDefault,
		"ConVar.AddChangeHook":  n.addChangeHook,
		"GetConVarInt":          n.intValue,
		"GetConVarFloat":        n.floatValue,
		"GetConVarBool":         n.boolValue,
		"GetConVarString":       n.getString,
		"SetConVarInt":          n.setInt,
		"SetConVarFloat":        n.setFloat,
		"SetConVarBool":         n.setBool,
		"SetConVarString":       n.setString,
		"HookConVarChange":      n.addChangeHook,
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
	return n.s.registerConVar(c.String(1), c.String(2), description, flags).handle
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
	n.conVar(c).SetString(strconv.Itoa(c.Int(2)))
	return 0
}

func (n *conVarNatives) setFloat(c vm.Call) int32 {
	n.conVar(c).SetString(strconv.FormatFloat(float64(c.Float(2)), 'f', 6, 32))
	return 0
}

func (n *conVarNatives) setBool(c vm.Call) int32 {
	n.conVar(c).SetString(strconv.Itoa(int(vm.Bool(c.Bool(2)))))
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
	return 0
}

// ConVar.AddChangeHook(ConVarChanged callback)
func (n *conVarNatives) addChangeHook(c vm.Call) int32 {
	cv := n.conVar(c)
	cv.changeHooks = append(cv.changeHooks, c.Func(2))
	return 0
}
