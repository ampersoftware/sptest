package sourcemod

import (
	"hash/fnv"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

const (
	// firstPropOffset and propOffsetRange bound the offsets the fake hands
	// out for properties: within SourceMod's valid range (1..32768), and
	// inside an entity's block of the address space.
	firstPropOffset int32 = 0x100
	propOffsetRange int32 = 0x2000
	// maxEntDataOffset is the largest offset GetEntData accepts.
	maxEntDataOffset int32 = 32768
	// reservedAddresses is the low memory SourceMod refuses to reach.
	reservedAddresses uint32 = 0x10000
	// invalidEntityHandle is an empty CBaseHandle (INVALID_EHANDLE_INDEX).
	invalidEntityHandle int32 = -1

	// PropFieldType values.
	propFieldUnsupported int32 = 0
	propFieldInteger     int32 = 1
	propFieldFloat       int32 = 2
	propFieldVector      int32 = 4
	propFieldString      int32 = 5
)

func newEntityDataNatives(s *server) *entityDataNatives {
	return &entityDataNatives{s: s, names: map[int32]string{}, offsets: map[string]int32{}}
}

// entityDataNatives implements reaching entity properties by offset:
// FindSendPropInfo and FindDataMapInfo, GetEntData and SetEntData, and
// entity handles in memory.
//
// The fake has no class layouts, so it hands every property name a stable
// made-up offset, the same for a send prop and a datamap field. An offset
// it handed out reaches the property GetEntProp reads; any other offset
// reaches the entity's block of the fake address space.
type entityDataNatives struct {
	s       *server
	names   map[int32]string // property names by the offset handed out
	offsets map[string]int32 // offsets handed out, by property name
}

func (n *entityDataNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"FindSendPropInfo":            n.findSendPropInfo,
		"FindSendPropOffs":            n.findSendPropOffs,
		"FindDataMapInfo":             n.findDataMapInfo,
		"FindDataMapOffs":             n.findDataMapInfo,
		"GetEntData":                  n.getEntData,
		"SetEntData":                  n.setEntData,
		"GetEntDataFloat":             n.getEntDataFloat,
		"SetEntDataFloat":             n.setEntDataFloat,
		"GetEntDataVector":            n.getEntDataVector,
		"SetEntDataVector":            n.setEntDataVector,
		"GetEntDataString":            n.getEntDataString,
		"SetEntDataString":            n.setEntDataString,
		"GetEntDataEnt2":              n.getEntDataEnt2,
		"SetEntDataEnt2":              n.setEntDataEnt2,
		"GetEntDataEnt":               n.getEntDataEnt,
		"SetEntDataEnt":               n.setEntDataEnt,
		"LoadEntityFromHandleAddress": n.loadEntityFromHandleAddress,
		"StoreEntityToHandleAddress":  n.storeEntityToHandleAddress,
	}
}

// offset returns the offset of property name, handing out the next free one
// after its hash the first time.
func (n *entityDataNatives) offset(name string) int32 {
	if offset, ok := n.offsets[name]; ok {
		return offset
	}
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(name))
	slot := int32(hash.Sum32()%uint32(propOffsetRange)) &^ 3
	for {
		offset := firstPropOffset + slot
		if _, taken := n.names[offset]; !taken {
			n.names[offset], n.offsets[name] = name, offset
			return offset
		}
		slot = (slot + 4) % propOffsetRange
	}
}

// fieldType returns the PropFieldType of the value ent holds in property name.
func (n *entityDataNatives) fieldType(ent *entity, name string) int32 {
	switch ent.props[name].(type) {
	case int32:
		return propFieldInteger
	case float32:
		return propFieldFloat
	case [3]float32:
		return propFieldVector
	case string:
		return propFieldString
	}
	return propFieldUnsupported
}

// FindSendPropInfo(const char[] cls, const char[] prop, PropFieldType &type=..., int &num_bits=..., int &local_offset=..., int &array_size=...)
// gives the property's offset; the fake cannot tell its type or size.
func (n *entityDataNatives) findSendPropInfo(c vm.Call) int32 {
	return n.offset(c.String(2))
}

// FindSendPropOffs(const char[] cls, const char[] prop)
func (n *entityDataNatives) findSendPropOffs(c vm.Call) int32 {
	return n.offset(c.String(2))
}

// FindDataMapInfo(int entity, const char[] prop, PropFieldType &type=..., int &num_bits=..., int &local_offset=...)
// and FindDataMapOffs give the property's offset and the type of the value
// the entity holds in it, PropField_Unsupported when it holds none.
func (n *entityDataNatives) findDataMapInfo(c vm.Call) int32 {
	ent := n.entity(c, 1)
	name := c.String(2)
	if c.Count() >= 3 {
		c.SetRef(3, n.fieldType(ent, name))
	}
	return n.offset(name)
}

// entity returns the live entity argument arg names, by index or reference.
func (n *entityDataNatives) entity(c vm.Call, arg int) *entity {
	ent := n.s.entities.resolve(c.Arg(arg))
	if ent == nil {
		c.Throw("Entity %d (%d) is invalid", c.Int(arg)&(1<<entityIndexBits-1), c.Arg(arg))
	}
	return ent
}

// field returns the entity argument 1 names and the property offset argument
// 2 reaches, "" for an offset the fake did not hand out. Offsets outside
// 1..32768 raise SourceMod's error unless allowZero lets 0 through.
func (n *entityDataNatives) field(c vm.Call, allowZero bool) (*entity, int32, string) {
	ent := n.entity(c, 1)
	offset := c.Arg(2)
	if offset < 0 || offset > maxEntDataOffset || (offset == 0 && !allowZero) {
		c.Throw("Offset %d is invalid", offset)
	}
	return ent, offset, n.names[offset]
}

// address returns where offset lies in ent's block of the address space.
func (n *entityDataNatives) address(ent *entity, offset int32) uint32 {
	return n.s.memory.entityAddress(ent.index) + uint32(offset)
}

// changed marks ent's edict changed when argument arg asks for it.
func (n *entityDataNatives) changed(c vm.Call, ent *entity, arg int) {
	if c.Count() >= arg && c.Bool(arg) {
		ent.edictFlags |= edictChanged
	}
}

// size returns integer size argument arg, 4 when it is missing, raising
// SourceMod's error for anything but 1, 2 or 4.
func (n *entityDataNatives) size(c vm.Call, arg int) int {
	size := 4
	if c.Count() >= arg {
		size = c.Int(arg)
	}
	if size != 1 && size != 2 && size != 4 {
		c.Throw("Integer size %d is invalid", size)
	}
	return size
}

// signExtend returns the low size bytes of value as a signed number, as
// SourceMod reads a short or a char.
func (n *entityDataNatives) signExtend(value int32, size int) int32 {
	switch size {
	case 1:
		return int32(int8(value))
	case 2:
		return int32(int16(value))
	}
	return value
}

// GetEntData(int entity, int offset, int size=4)
func (n *entityDataNatives) getEntData(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	size := n.size(c, 3)
	if name != "" {
		value, _ := ent.props[name].(int32)
		return n.signExtend(value, size)
	}
	return n.signExtend(n.s.memory.load(n.address(ent, offset), size), size)
}

// SetEntData(int entity, int offset, any value, int size=4, bool changeState=false)
func (n *entityDataNatives) setEntData(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	size := n.size(c, 4)
	if name != "" {
		ent.props[name] = n.signExtend(c.Arg(3), size)
	} else {
		n.s.memory.store(n.address(ent, offset), c.Arg(3), size)
	}
	n.changed(c, ent, 5)
	return 1
}

// GetEntDataFloat(int entity, int offset)
func (n *entityDataNatives) getEntDataFloat(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	if name != "" {
		value, _ := ent.props[name].(float32)
		return vm.Float(value)
	}
	return n.s.memory.load(n.address(ent, offset), 4)
}

// SetEntDataFloat(int entity, int offset, float value, bool changeState=false)
func (n *entityDataNatives) setEntDataFloat(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	if name != "" {
		ent.props[name] = c.Float(3)
	} else {
		n.s.memory.store(n.address(ent, offset), c.Arg(3), 4)
	}
	n.changed(c, ent, 4)
	return 1
}

// GetEntDataVector(int entity, int offset, float vec[3])
func (n *entityDataNatives) getEntDataVector(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	cells := make([]int32, 3)
	if name != "" {
		value, _ := ent.props[name].([3]float32)
		for i, component := range value {
			cells[i] = vm.Float(component)
		}
	} else {
		for i := range cells {
			cells[i] = n.s.memory.load(n.address(ent, offset+int32(4*i)), 4)
		}
	}
	c.SetArray(3, cells)
	return 1
}

// SetEntDataVector(int entity, int offset, const float vec[3], bool changeState=false)
func (n *entityDataNatives) setEntDataVector(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	cells := c.Array(3, 3)
	if name != "" {
		ent.props[name] = [3]float32{vm.CellFloat(cells[0]), vm.CellFloat(cells[1]), vm.CellFloat(cells[2])}
	} else {
		for i, cell := range cells {
			n.s.memory.store(n.address(ent, offset+int32(4*i)), cell, 4)
		}
	}
	n.changed(c, ent, 4)
	return 1
}

// GetEntDataString(int entity, int offset, char[] buffer, int maxlen)
func (n *entityDataNatives) getEntDataString(c vm.Call) int32 {
	ent, offset, name := n.field(c, true)
	value, _ := ent.props[name].(string)
	if name == "" {
		var b strings.Builder
		for i := range c.Arg(4) {
			ch := byte(n.s.memory.load(n.address(ent, offset+i), 1))
			if ch == 0 {
				break
			}
			b.WriteByte(ch)
		}
		value = b.String()
	}
	return c.SetString(3, c.Arg(4), value)
}

// SetEntDataString(int entity, int offset, const char[] buffer, int maxlen, bool changeState=false)
// copies at most maxlen-1 bytes and returns how many it copied.
func (n *entityDataNatives) setEntDataString(c vm.Call) int32 {
	ent, offset, name := n.field(c, true)
	value := c.String(3)
	if maxlen := int(c.Arg(4)); len(value) >= maxlen {
		value = value[:max(maxlen-1, 0)]
	}
	if name != "" {
		ent.props[name] = value
	} else {
		for i := range len(value) {
			n.s.memory.store(n.address(ent, offset+int32(i)), int32(value[i]), 1)
		}
		n.s.memory.store(n.address(ent, offset+int32(len(value))), 0, 1)
	}
	n.changed(c, ent, 5)
	return int32(len(value))
}

// handleAt returns the entity index the handle at offset holds, -1 for none
// or one that is gone.
func (n *entityDataNatives) handleAt(ent *entity, offset int32, name string) int32 {
	if name != "" {
		index, ok := ent.props[name].(int32)
		if !ok || n.s.entities.get(int(index)) == nil {
			return -1
		}
		return index
	}
	return n.loadHandle(n.address(ent, offset))
}

// loadHandle reads the CBaseHandle at address, returning the index of the
// entity it names, or -1 for an empty or stale handle.
func (n *entityDataNatives) loadHandle(address uint32) int32 {
	handle := n.s.memory.load(address, 4)
	if handle == invalidEntityHandle {
		return -1
	}
	if target := n.s.entities.resolve(handle | entityRefFlag); target != nil {
		return int32(target.index)
	}
	return -1
}

// storeHandle writes a CBaseHandle to other at address: its serial above its
// index, or an empty handle for nil.
func (n *entityDataNatives) storeHandle(address uint32, other *entity) {
	handle := invalidEntityHandle
	if other != nil {
		handle = n.s.entities.reference(other) &^ entityRefFlag
	}
	n.s.memory.store(address, handle, 4)
}

// setHandle points the handle at offset to other, nil to empty it.
func (n *entityDataNatives) setHandle(ent *entity, offset int32, name string, other *entity) {
	if name != "" {
		index := int32(-1)
		if other != nil {
			index = int32(other.index)
		}
		ent.props[name] = index
		return
	}
	n.storeHandle(n.address(ent, offset), other)
}

// GetEntDataEnt2(int entity, int offset) returns -1 for an empty handle.
func (n *entityDataNatives) getEntDataEnt2(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	return n.handleAt(ent, offset, name)
}

// SetEntDataEnt2(int entity, int offset, int other, bool changeState=false):
// -1 empties the handle.
func (n *entityDataNatives) setEntDataEnt2(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	var other *entity
	if c.Arg(3) != -1 {
		other = n.entity(c, 3)
	}
	n.setHandle(ent, offset, name, other)
	n.changed(c, ent, 4)
	return 1
}

// GetEntDataEnt(int entity, int offset) is the old form, returning 0 for an
// empty handle.
func (n *entityDataNatives) getEntDataEnt(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	return max(n.handleAt(ent, offset, name), 0)
}

// SetEntDataEnt(int entity, int offset, int other, bool changeState=false)
// is the old form: 0 or -1 empties the handle.
func (n *entityDataNatives) setEntDataEnt(c vm.Call) int32 {
	ent, offset, name := n.field(c, false)
	var other *entity
	if c.Arg(3) != 0 && c.Arg(3) != -1 {
		other = n.entity(c, 3)
	}
	n.setHandle(ent, offset, name, other)
	n.changed(c, ent, 4)
	return 1
}

// handleAddress returns address argument 1, raising SourceMod's errors for
// null and reserved memory and the fake's for unmapped memory.
func (n *entityDataNatives) handleAddress(c vm.Call) uint32 {
	address := uint32(c.Arg(1))
	switch {
	case address == 0:
		c.Throw("Address cannot be null")
	case address < reservedAddresses:
		c.Throw("Invalid address 0x%x is pointing to reserved memory.", address)
	case !n.s.memory.mapped(address, 4, func(index int) bool { return n.s.entities.get(index) != nil }):
		c.Throw("address %#x is not mapped (the fake server maps entity memory and what the test stores)", address)
	}
	return address
}

// LoadEntityFromHandleAddress(Address addr)
func (n *entityDataNatives) loadEntityFromHandleAddress(c vm.Call) int32 {
	return n.loadHandle(n.handleAddress(c))
}

// StoreEntityToHandleAddress(Address addr, int entity): -1 empties the handle.
func (n *entityDataNatives) storeEntityToHandleAddress(c vm.Call) int32 {
	address := n.handleAddress(c)
	var other *entity
	if c.Arg(2) != -1 {
		other = n.entity(c, 2)
	}
	n.storeHandle(address, other)
	return 1
}
