package sourcemod

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newEntityNatives(s *server) *entityNatives {
	return &entityNatives{s: s}
}

// entityNatives implements entity creation, removal, inputs, SDKHooks and
// networked properties. Properties are a per-entity dictionary: reading one
// that was never set returns zero.
type entityNatives struct {
	s *server
}

func (n *entityNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"CreateEntityByName":    n.createEntityByName,
		"RemoveEntity":          n.removeEntity,
		"IsValidEntity":         n.isValidEntity,
		"IsValidEdict":          n.isValidEntity,
		"DispatchSpawn":         n.dispatchSpawn,
		"ActivateEntity":        n.activateEntity,
		"AcceptEntityInput":     n.acceptEntityInput,
		"SetVariantInt":         n.setVariantInt,
		"SetVariantFloat":       n.setVariantFloat,
		"SetVariantBool":        n.setVariantBool,
		"SetVariantString":      n.setVariantString,
		"FindEntityByClassname": n.findEntityByClassname,
		"GetEntityClassname":    n.getEntityClassname,
		"GetEdictClassname":     n.getEntityClassname,
		"SDKHook":               n.sdkHook,
		"SDKHookEx":             n.sdkHookEx,
		"SDKUnhook":             n.sdkUnhook,
		"SDKHooks_TakeDamage":   n.takeDamage,
		"FindSendPropInfo":      n.findSendPropInfo,
		"GetEntProp":            n.getEntProp,
		"SetEntProp":            n.setEntProp,
		"GetEntPropFloat":       n.getEntPropFloat,
		"SetEntPropFloat":       n.setEntPropFloat,
		"GetEntPropEnt":         n.getEntPropEnt,
		"SetEntPropEnt":         n.setEntPropEnt,
		"GetEntPropString":      n.getEntPropString,
		"SetEntPropString":      n.setEntPropString,
		"GetEntPropVector":      n.getEntPropVector,
		"SetEntPropVector":      n.setEntPropVector,
	}
}

// entity returns the live entity entity argument arg names, raising a script
// error like SourceMod for an invalid one.
func (n *entityNatives) entity(c vm.Call, arg int) *entity {
	index := c.Int(arg)
	ent := n.s.entities.get(index)
	if ent == nil {
		c.Throw("entity %d is invalid", index)
	}
	return ent
}

// propKey returns the dictionary key of property argument arg at element argument elementArg.
func (n *entityNatives) propKey(c vm.Call, arg, elementArg int) string {
	name := c.String(arg)
	if elementArg <= c.Count() {
		if element := c.Int(elementArg); element > 0 {
			return name + "[" + strconv.Itoa(element) + "]"
		}
	}
	return name
}

// CreateEntityByName(const char[] classname, int ForceEdictIndex=-1)
func (n *entityNatives) createEntityByName(c vm.Call) int32 {
	return int32(n.s.createEntity(c.String(1)))
}

// RemoveEntity(int entity): the engine deletes the entity at the end of the frame.
func (n *entityNatives) removeEntity(c vm.Call) int32 {
	n.s.entities.markForRemoval(n.entity(c, 1).index)
	return 0
}

// IsValidEntity(int entity)
func (n *entityNatives) isValidEntity(c vm.Call) int32 {
	return vm.Bool(n.s.entities.get(c.Int(1)) != nil)
}

// DispatchSpawn(int entity)
func (n *entityNatives) dispatchSpawn(c vm.Call) int32 {
	n.entity(c, 1).spawned = true
	return 1
}

// ActivateEntity(int entity)
func (n *entityNatives) activateEntity(c vm.Call) int32 {
	n.entity(c, 1)
	return 0
}

// AcceptEntityInput(int dest, const char[] input, int activator=-1, int caller=-1, int outputid=0)
func (n *entityNatives) acceptEntityInput(c vm.Call) int32 {
	ent := n.entity(c, 1)
	input := c.String(2)
	ent.inputs = append(ent.inputs, newEntityInput(input, n.s.variant))
	n.s.variant = ""
	if input == "Kill" || input == "KillHierarchy" {
		n.s.entities.markForRemoval(ent.index)
	}
	return 1
}

// SetVariantInt(int value)
func (n *entityNatives) setVariantInt(c vm.Call) int32 {
	n.s.variant = strconv.Itoa(c.Int(1))
	return 0
}

// SetVariantFloat(float value)
func (n *entityNatives) setVariantFloat(c vm.Call) int32 {
	n.s.variant = strconv.FormatFloat(float64(c.Float(1)), 'f', -1, 32)
	return 0
}

// SetVariantBool(bool value)
func (n *entityNatives) setVariantBool(c vm.Call) int32 {
	n.s.variant = strconv.Itoa(int(c.Arg(1) & 1))
	return 0
}

// SetVariantString(const char[] value)
func (n *entityNatives) setVariantString(c vm.Call) int32 {
	n.s.variant = c.String(1)
	return 0
}

// FindEntityByClassname(int startEnt, const char[] classname)
func (n *entityNatives) findEntityByClassname(c vm.Call) int32 {
	return int32(n.s.entities.next(c.Int(1), c.String(2)))
}

// GetEntityClassname(int entity, char[] clsname, int maxlength)
func (n *entityNatives) getEntityClassname(c vm.Call) int32 {
	ent := n.s.entities.get(c.Int(1))
	if ent == nil {
		return 0
	}
	c.SetString(2, c.Arg(3), ent.classname)
	return 1
}

// SDKHook(int entity, SDKHookType type, SDKHookCB callback)
func (n *entityNatives) sdkHook(c vm.Call) int32 {
	ent := n.entity(c, 1)
	ent.hooks = append(ent.hooks, newEntityHook(c.Arg(2), c.Func(3)))
	return 0
}

// FindSendPropInfo(const char[] cls, const char[] prop, ...) returns a made-up
// but stable positive offset, since the fake has no real class layouts.
func (n *entityNatives) findSendPropInfo(c vm.Call) int32 {
	hash := fnv.New32a()
	_, _ = fmt.Fprintf(hash, "%s::%s", c.String(1), c.String(2))
	return int32(hash.Sum32()%0x2000) + 0x100
}

// GetEntProp(int entity, PropType type, const char[] prop, int size=4, int element=0)
func (n *entityNatives) getEntProp(c vm.Call) int32 {
	value, _ := n.entity(c, 1).props[n.propKey(c, 3, 5)].(int32)
	return value
}

// SetEntProp(int entity, PropType type, const char[] prop, any value, int size=4, int element=0)
func (n *entityNatives) setEntProp(c vm.Call) int32 {
	n.entity(c, 1).props[n.propKey(c, 3, 6)] = c.Arg(4)
	return 0
}

// GetEntPropFloat(int entity, PropType type, const char[] prop, int element=0)
func (n *entityNatives) getEntPropFloat(c vm.Call) int32 {
	value, _ := n.entity(c, 1).props[n.propKey(c, 3, 4)].(float32)
	return vm.Float(value)
}

// SetEntPropFloat(int entity, PropType type, const char[] prop, float value, int element=0)
func (n *entityNatives) setEntPropFloat(c vm.Call) int32 {
	n.entity(c, 1).props[n.propKey(c, 3, 5)] = c.Float(4)
	return 0
}

// GetEntPropEnt(int entity, PropType type, const char[] prop, int element=0)
// returns -1 for a property that was never set.
func (n *entityNatives) getEntPropEnt(c vm.Call) int32 {
	if value, ok := n.entity(c, 1).props[n.propKey(c, 3, 4)].(int32); ok {
		return value
	}
	return -1
}

// SetEntPropEnt(int entity, PropType type, const char[] prop, int other, int element=0)
func (n *entityNatives) setEntPropEnt(c vm.Call) int32 {
	n.entity(c, 1).props[n.propKey(c, 3, 5)] = c.Arg(4)
	return 0
}

// GetEntPropString(int entity, PropType type, const char[] prop, char[] buffer, int maxlen, int element=0)
func (n *entityNatives) getEntPropString(c vm.Call) int32 {
	ent := n.entity(c, 1)
	key := n.propKey(c, 3, 6)
	value, _ := ent.props[key].(string)
	if key == classnameProp {
		value = ent.classname
	}
	return c.SetString(4, c.Arg(5), value)
}

// SetEntPropString(int entity, PropType type, const char[] prop, const char[] buffer, int element=0)
func (n *entityNatives) setEntPropString(c vm.Call) int32 {
	ent := n.entity(c, 1)
	key := n.propKey(c, 3, 5)
	value := c.String(4)
	if key == classnameProp {
		ent.classname = value
		return int32(len(value))
	}
	ent.props[key] = value
	return int32(len(value))
}

// GetEntPropVector(int entity, PropType type, const char[] prop, float vec[3], int element=0)
func (n *entityNatives) getEntPropVector(c vm.Call) int32 {
	value, _ := n.entity(c, 1).props[n.propKey(c, 3, 5)].([3]float32)
	c.SetArray(4, []int32{vm.Float(value[0]), vm.Float(value[1]), vm.Float(value[2])})
	return 0
}

// SetEntPropVector(int entity, PropType type, const char[] prop, const float vec[3], int element=0)
func (n *entityNatives) setEntPropVector(c vm.Call) int32 {
	cells := c.Array(4, 3)
	n.entity(c, 1).props[n.propKey(c, 3, 5)] = [3]float32{vm.CellFloat(cells[0]), vm.CellFloat(cells[1]), vm.CellFloat(cells[2])}
	return 0
}

// SDKHookEx(int entity, SDKHookType type, SDKHookCB callback) returns whether it hooked.
func (n *entityNatives) sdkHookEx(c vm.Call) int32 {
	ent := n.s.entities.get(c.Int(1))
	if ent == nil {
		return 0
	}
	ent.hooks = append(ent.hooks, newEntityHook(c.Arg(2), c.Func(3)))
	return 1
}

// SDKUnhook(int entity, SDKHookType type, SDKHookCB callback)
func (n *entityNatives) sdkUnhook(c vm.Call) int32 {
	ent := n.s.entities.get(c.Int(1))
	if ent == nil {
		return 0
	}
	kind, callback := c.Arg(2), c.Func(3)
	ent.hooks = slices.DeleteFunc(ent.hooks, func(hook entityHook) bool { return hook.kind == kind && hook.callback == callback })
	return 0
}

// SDKHooks_TakeDamage(int entity, int inflictor, int attacker, float damage,
// int damageType=DMG_GENERIC, int weapon=-1, const float damageForce[3]=NULL_VECTOR,
// const float damagePosition[3]=NULL_VECTOR, bool bypassHooks=true) runs the
// entity's damage hooks unless bypassHooks is set.
func (n *entityNatives) takeDamage(c vm.Call) int32 {
	victim := n.entity(c, 1)
	damageType, weapon := int32(0), int32(-1)
	if c.Count() >= 5 {
		damageType = c.Arg(5)
	}
	if c.Count() >= 6 {
		weapon = c.Arg(6)
	}
	n.s.record("SDKHooks_TakeDamage", victim.index, c.Arg(2), c.Arg(3), c.Float(4), damageType)
	if c.Count() >= 9 && c.Bool(9) {
		return 0
	}
	n.s.takeDamage(victim.index, c.Arg(3), c.Arg(2), c.Float(4), damageType, weapon)
	return 0
}
