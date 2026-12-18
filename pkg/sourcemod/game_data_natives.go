package sourcemod

import (
	"os"
	"path/filepath"

	"github.com/ampersoftware/sptest/internal/keyvalues"
	"github.com/ampersoftware/sptest/pkg/vm"
)

const (
	sdkConfVirtual   int32 = 0
	sdkConfSignature int32 = 1
	sdkConfAddress   int32 = 2

	// gameDataAddressPrefix and gameDataSignaturePrefix tell apart the
	// symbols of Addresses and Signatures entries with the same name.
	gameDataAddressPrefix   = "address:"
	gameDataSignaturePrefix = "signature:"

	// SDKCallType values with a this pointer.
	sdkCallEntity int32 = 1
	sdkCallPlayer int32 = 2
	sdkCallRaw    int32 = 5

	// SDKType values.
	sdkTypeCBaseEntity int32 = 0
	sdkTypeCBasePlayer int32 = 1
	sdkTypeVector      int32 = 2
	sdkTypeQAngle      int32 = 3
	sdkTypeFloat       int32 = 5
	sdkTypeEdict       int32 = 6
	sdkTypeString      int32 = 7
)

func newGameDataNatives(s *server) *gameDataNatives {
	return &gameDataNatives{s: s}
}

// gameDataNatives implements gamedata files, SDK call preparation and DHooks
// setup. Entries are checked against the plugin's real gamedata, so a missing
// or misspelled entry fails the way it would on a server. Calling into the
// game itself is not faked: SDKCall is recorded and returns null (-1 for an
// entity, 0 otherwise), and detours run only when the test calls them.
type gameDataNatives struct {
	s *server
}

func (n *gameDataNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GameData.GameData":         n.loadGameData,
		"LoadGameConfigFile":        n.loadGameData,
		"GameData.GetOffset":        n.getOffset,
		"GameConfGetOffset":         n.getOffset,
		"GameData.GetKeyValue":      n.getKeyValue,
		"GameConfGetKeyValue":       n.getKeyValue,
		"GameData.GetAddress":       n.getAddress,
		"GameConfGetAddress":        n.getAddress,
		"GameData.GetMemSig":        n.getMemSig,
		"StartPrepSDKCall":          n.startPrepSDKCall,
		"PrepSDKCall_SetFromConf":   n.prepSDKCallSetFromConf,
		"PrepSDKCall_AddParameter":  n.prepSDKCallAddParameter,
		"PrepSDKCall_SetReturnInfo": n.prepSDKCallSetReturnInfo,
		"EndPrepSDKCall":            n.endPrepSDKCall,
		"SDKCall":                   n.sdkCall,
		"DynamicHook.FromConf":      n.dynamicHookFromConf,
		"DynamicDetour.FromConf":    n.dynamicDetourFromConf,
		"DynamicDetour.Enable":      n.enableDetour,
		"DynamicDetour.Disable":     n.disableDetour,
		"DynamicHook.HookGamerules": n.hookGamerules,
	}
}

// gameData returns the gamedata behind handle argument arg.
func (n *gameDataNatives) gameData(c vm.Call, arg int) *gameData {
	g, ok := n.s.handles.get(c, arg).(*gameData)
	if !ok {
		c.Throw("handle %x is not a GameData", c.Arg(arg))
	}
	return g
}

// hook returns the DynamicHook or DynamicDetour behind handle argument 1.
func (n *gameDataNatives) hook(c vm.Call) *dynamicHook {
	hook, ok := n.s.handles.get(c, 1).(*dynamicHook)
	if !ok {
		c.Throw("handle %x is not a DynamicHook or DynamicDetour", c.Arg(1))
	}
	return hook
}

// GameData(const char[] file) reads gamedata/<file>.txt under the game root.
func (n *gameDataNatives) loadGameData(c vm.Call) int32 {
	file := c.String(1)
	path := filepath.Join(n.s.gameRoot, "gamedata", file+".txt")
	if _, err := os.Stat(path); err != nil {
		c.Throw("unable to open gamedata file %q: %v", file, err)
	}
	root, err := keyvalues.ParseFile(path)
	if err != nil {
		c.Throw("unable to parse gamedata file %q: %v", file, err)
	}
	return n.s.handles.alloc(newGameData(file, root, n.s.game))
}

// GameData.GetOffset(const char[] key)
func (n *gameDataNatives) getOffset(c vm.Call) int32 {
	return n.gameData(c, 1).offset(c.String(2))
}

// StartPrepSDKCall(SDKCallType type)
func (n *gameDataNatives) startPrepSDKCall(c vm.Call) int32 {
	n.s.sdkCall = newSDKCall(c.Arg(1))
	return 0
}

// preparing returns the SDK call being prepared.
func (n *gameDataNatives) preparing(c vm.Call) *sdkCall {
	if n.s.sdkCall == nil {
		c.Throw("no SDK call is being prepared (call StartPrepSDKCall first)")
	}
	return n.s.sdkCall
}

// PrepSDKCall_SetFromConf(Handle gameconf, SDKFuncConfSource source, const char[] name)
func (n *gameDataNatives) prepSDKCallSetFromConf(c vm.Call) int32 {
	call := n.preparing(c)
	g := n.gameData(c, 1)
	name := c.String(3)
	section := map[int32]string{sdkConfVirtual: "Offsets", sdkConfSignature: "Signatures", sdkConfAddress: "Addresses"}[c.Arg(2)]
	call.name = name
	call.resolved = section != "" && g.entry(section, name) != nil
	return vm.Bool(call.resolved)
}

// PrepSDKCall_AddParameter(SDKType type, SDKPassMethod pass, int decflags=0, int encflags=0)
func (n *gameDataNatives) prepSDKCallAddParameter(c vm.Call) int32 {
	call := n.preparing(c)
	call.params = append(call.params, c.Arg(1))
	return 0
}

// PrepSDKCall_SetReturnInfo(SDKType type, SDKPassMethod pass, int decflags=0, int encflags=0)
func (n *gameDataNatives) prepSDKCallSetReturnInfo(c vm.Call) int32 {
	n.preparing(c).returnType = c.Arg(1)
	return 0
}

// EndPrepSDKCall() returns null when the call's gamedata entry was not found, like SourceMod.
func (n *gameDataNatives) endPrepSDKCall(c vm.Call) int32 {
	call := n.preparing(c)
	n.s.sdkCall = nil
	if !call.resolved {
		return 0
	}
	return n.s.handles.alloc(call)
}

// DynamicHook.FromConf(GameData gameconf, const char[] name) returns null when
// the function or its offset is missing from gamedata.
func (n *gameDataNatives) dynamicHookFromConf(c vm.Call) int32 {
	name := c.String(2)
	g := n.gameData(c, 1)
	if !g.resolvesFunction(name, false) {
		return 0
	}
	thisType, returnType, argTypes := g.signature(name)
	return n.s.handles.alloc(newDynamicHook(name, false, thisType, returnType, argTypes))
}

// DynamicDetour.FromConf(GameData gameconf, const char[] name) returns null when
// the function or its signature is missing from gamedata.
func (n *gameDataNatives) dynamicDetourFromConf(c vm.Call) int32 {
	name := c.String(2)
	g := n.gameData(c, 1)
	if !g.resolvesFunction(name, true) {
		return 0
	}
	thisType, returnType, argTypes := g.signature(name)
	hook := newDynamicHook(name, true, thisType, returnType, argTypes)
	n.s.detours[name] = hook
	return n.s.handles.alloc(hook)
}

// DynamicDetour.Enable(HookMode mode, DHookCallback callback)
func (n *gameDataNatives) enableDetour(c vm.Call) int32 {
	n.hook(c).callbacks[c.Arg(2)] = c.Func(3)
	return 1
}

// DynamicDetour.Disable(HookMode mode, DHookCallback callback)
func (n *gameDataNatives) disableDetour(c vm.Call) int32 {
	hook := n.hook(c)
	if _, ok := hook.callbacks[c.Arg(2)]; !ok {
		return 0
	}
	delete(hook.callbacks, c.Arg(2))
	return 1
}

// DynamicHook.HookGamerules(HookMode mode, DHookCallback callback, DHookRemovalCB removalcb=INVALID_FUNCTION)
func (n *gameDataNatives) hookGamerules(c vm.Call) int32 {
	hook := n.hook(c)
	hook.gamerules = true
	hook.callbacks[c.Arg(2)] = c.Func(3)
	return 1
}

// SDKCall(Handle call, any ...) records the call with its this pointer and
// arguments, read by the types it was prepared with. A string return takes a
// buffer and its size before the arguments, a vector return a buffer.
func (n *gameDataNatives) sdkCall(c vm.Call) int32 {
	call, ok := n.s.handles.get(c, 1).(*sdkCall)
	if !ok {
		c.Throw("handle %x is not an SDK call", c.Arg(1))
	}
	next := 2
	switch call.returnType {
	case sdkTypeString:
		next += 2
	case sdkTypeVector, sdkTypeQAngle:
		next++
	}
	cell := func() int32 {
		if next > c.Count() {
			c.Throw("SDKCall %s expects more arguments", call.name)
		}
		next++
		return c.Plugin().ReadCell(c.Arg(next - 1))
	}
	args := []any{call.name}
	if call.callType == sdkCallEntity || call.callType == sdkCallPlayer || call.callType == sdkCallRaw {
		args = append(args, cell())
	}
	for _, param := range call.params {
		switch param {
		case sdkTypeString:
			if next > c.Count() {
				c.Throw("SDKCall %s expects more arguments", call.name)
			}
			args = append(args, c.String(next))
			next++
		case sdkTypeFloat:
			args = append(args, vm.CellFloat(cell()))
		case sdkTypeVector, sdkTypeQAngle:
			if next > c.Count() {
				c.Throw("SDKCall %s expects more arguments", call.name)
			}
			cells := c.Array(next, 3)
			args = append(args, [3]float32{vm.CellFloat(cells[0]), vm.CellFloat(cells[1]), vm.CellFloat(cells[2])})
			next++
		default:
			args = append(args, cell())
		}
	}
	n.s.record("SDKCall", args...)
	switch call.returnType {
	case sdkTypeCBaseEntity, sdkTypeCBasePlayer, sdkTypeEdict:
		return -1
	case sdkTypeString:
		c.SetString(2, c.Plugin().ReadCell(c.Arg(3)), "")
	}
	return 0
}

// GetKeyValue(const char[] key, char[] buffer, int maxlen)
func (n *gameDataNatives) getKeyValue(c vm.Call) int32 {
	value, ok := n.gameData(c, 1).keyValue(c.String(2))
	if !ok {
		return 0
	}
	c.SetString(3, c.Arg(4), value)
	return 1
}

// GetAddress(const char[] name) returns the fake address of an Addresses
// entry, or null when the entry is missing or its signature is not defined.
func (n *gameDataNatives) getAddress(c vm.Call) int32 {
	name := c.String(2)
	if !n.gameData(c, 1).resolvesAddress(name) {
		return 0
	}
	return int32(n.s.memory.symbol(gameDataAddressPrefix + name))
}

// GetMemSig(const char[] name) returns the fake address of a Signatures
// entry, or null when it is missing.
func (n *gameDataNatives) getMemSig(c vm.Call) int32 {
	name := c.String(2)
	if n.gameData(c, 1).entry("Signatures", name) == nil {
		return 0
	}
	return int32(n.s.memory.symbol(gameDataSignaturePrefix + name))
}
