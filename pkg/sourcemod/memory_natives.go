package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newMemoryNatives(s *server) *memoryNatives {
	return &memoryNatives{s: s}
}

// memoryNatives implements reading and writing game memory, against the
// fake address space: each entity has a block of its own, and the test can
// store values anywhere. Reaching any other address is a script error, where
// a real server would read garbage or crash.
type memoryNatives struct {
	s *server
}

func (n *memoryNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GetEntityAddress": n.getEntityAddress,
		"LoadFromAddress":  n.loadFromAddress,
		"StoreToAddress":   n.storeToAddress,
	}
}

// size returns the byte size of NumberType argument arg.
func (n *memoryNatives) size(c vm.Call, arg int) int {
	switch c.Arg(arg) {
	case 0:
		return 1
	case 1:
		return 2
	case 2:
		return 4
	}
	c.Throw("invalid number type %d", c.Arg(arg))
	return 0
}

// address returns address argument 1, raising an error unless size bytes there are mapped.
func (n *memoryNatives) address(c vm.Call, size int) uint32 {
	address := uint32(c.Arg(1))
	if address == 0 {
		c.Throw("address is null")
	}
	if !n.s.memory.mapped(address, size, func(index int) bool { return n.s.entities.get(index) != nil }) {
		c.Throw("address %#x is not mapped (the fake server maps entity memory and what the test stores)", address)
	}
	return address
}

// GetEntityAddress(int entity)
func (n *memoryNatives) getEntityAddress(c vm.Call) int32 {
	index := c.Int(1)
	if n.s.entities.get(index) == nil {
		c.Throw("entity %d is invalid", index)
	}
	return int32(n.s.memory.entityAddress(index))
}

// LoadFromAddress(Address addr, NumberType size)
func (n *memoryNatives) loadFromAddress(c vm.Call) int32 {
	size := n.size(c, 2)
	return n.s.memory.load(n.address(c, size), size)
}

// StoreToAddress(Address addr, any data, NumberType size, bool updateMemAccess=true)
func (n *memoryNatives) storeToAddress(c vm.Call) int32 {
	size := n.size(c, 3)
	n.s.memory.store(n.address(c, size), c.Arg(2), size)
	return 0
}
