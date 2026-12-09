package sourcemod

const (
	// entityAddressBase is the fake address of entity 0; each entity owns
	// entityAddressStride bytes from its own address.
	entityAddressBase   uint32 = 0x10000000
	entityAddressStride uint32 = 0x10000
)

func newAddressSpace() *addressSpace {
	return &addressSpace{bytes: map[uint32]byte{}}
}

// addressSpace is the game memory LoadFromAddress and StoreToAddress reach:
// a block per entity, which reads zero until written, and whatever the test
// stores. Every other address is unmapped.
type addressSpace struct {
	bytes map[uint32]byte
}

// entityAddress returns the address of entity index.
func (a *addressSpace) entityAddress(index int) uint32 {
	return entityAddressBase + uint32(index)*entityAddressStride
}

// entityAt returns the entity whose block holds address, or -1.
func (a *addressSpace) entityAt(address uint32) int {
	if address < entityAddressBase || address >= entityAddressBase+MaxEntities*entityAddressStride {
		return -1
	}
	return int((address - entityAddressBase) / entityAddressStride)
}

// mapped reports whether size bytes at address were stored or lie in a live
// entity's block, as isLive reports it.
func (a *addressSpace) mapped(address uint32, size int, isLive func(index int) bool) bool {
	for offset := range uint32(size) {
		if _, ok := a.bytes[address+offset]; ok {
			continue
		}
		if index := a.entityAt(address + offset); index < 0 || !isLive(index) {
			return false
		}
	}
	return true
}

// store writes the low size bytes of value at address, little-endian.
func (a *addressSpace) store(address uint32, value int32, size int) {
	for offset := range size {
		a.bytes[address+uint32(offset)] = byte(uint32(value) >> (8 * offset))
	}
}

// load reads size bytes at address, little-endian and zero-extended.
func (a *addressSpace) load(address uint32, size int) int32 {
	var value uint32
	for offset := range size {
		value |= uint32(a.bytes[address+uint32(offset)]) << (8 * offset)
	}
	return int32(value)
}

// clearEntity forgets what was stored in entity index's block, when the
// entity is deleted.
func (a *addressSpace) clearEntity(index int) {
	start := a.entityAddress(index)
	for address := range a.bytes {
		if address >= start && address < start+entityAddressStride {
			delete(a.bytes, address)
		}
	}
}
