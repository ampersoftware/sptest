package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newArrayListNatives(s *server) *arrayListNatives {
	return &arrayListNatives{s: s}
}

// arrayListNatives implements the ArrayList methodmap.
type arrayListNatives struct {
	s *server
}

func (n *arrayListNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"ArrayList.ArrayList":     n.create,
		"CreateArray":             n.create,
		"ArrayList.Clear":         n.clear,
		"ArrayList.Clone":         n.clone,
		"ArrayList.Resize":        n.resize,
		"ArrayList.Push":          n.push,
		"ArrayList.PushString":    n.pushString,
		"ArrayList.PushArray":     n.pushArray,
		"ArrayList.Get":           n.get,
		"ArrayList.GetString":     n.getString,
		"ArrayList.GetArray":      n.getArray,
		"ArrayList.Set":           n.set,
		"ArrayList.SetString":     n.setString,
		"ArrayList.SetArray":      n.setArray,
		"ArrayList.Erase":         n.erase,
		"ArrayList.FindString":    n.findString,
		"ArrayList.FindValue":     n.findValue,
		"ArrayList.Length.get":    n.length,
		"ArrayList.BlockSize.get": n.blockSize,
		"GetArraySize":            n.length,
	}
}

// list returns the ArrayList behind handle argument 1.
func (n *arrayListNatives) list(c vm.Call) *arrayList {
	a, ok := n.s.handles.get(c, 1).(*arrayList)
	if !ok {
		c.Throw("handle %x is not an ArrayList", c.Arg(1))
	}
	return a
}

// index returns the list and the index in argument 2, raising a script error
// when it is out of range.
func (n *arrayListNatives) index(c vm.Call) (*arrayList, int) {
	a := n.list(c)
	index := c.Int(2)
	if !a.valid(index) {
		c.Throw("invalid index %d (count: %d)", index, len(a.blocks))
	}
	return a, index
}

// size returns the optional size argument i, or the block size when it is
// missing or negative.
func (n *arrayListNatives) size(c vm.Call, a *arrayList, i int) int {
	if c.Count() < i || c.Int(i) < 0 {
		return a.blockSize
	}
	return min(c.Int(i), a.blockSize)
}

// ArrayList(int blocksize=1, int startsize=0)
func (n *arrayListNatives) create(c vm.Call) int32 {
	blockSize := 1
	if c.Count() >= 1 {
		blockSize = c.Int(1)
	}
	a := newArrayList(blockSize)
	if c.Count() >= 2 && c.Int(2) > 0 {
		a.resize(c.Int(2))
	}
	return n.s.handles.alloc(a)
}

// Clear()
func (n *arrayListNatives) clear(c vm.Call) int32 {
	n.list(c).blocks = nil
	return 0
}

// Clone()
func (n *arrayListNatives) clone(c vm.Call) int32 {
	return n.s.handles.alloc(n.list(c).clone())
}

// Resize(int newsize)
func (n *arrayListNatives) resize(c vm.Call) int32 {
	if c.Int(2) < 0 {
		c.Throw("invalid size %d", c.Int(2))
	}
	n.list(c).resize(c.Int(2))
	return 0
}

// Push(any value)
func (n *arrayListNatives) push(c vm.Call) int32 {
	return int32(n.list(c).push([]int32{c.Arg(2)}))
}

// PushString(const char[] value)
func (n *arrayListNatives) pushString(c vm.Call) int32 {
	a := n.list(c)
	return int32(a.push(a.pack(c.String(2))))
}

// PushArray(const any[] values, int size=-1)
func (n *arrayListNatives) pushArray(c vm.Call) int32 {
	a := n.list(c)
	return int32(a.push(c.Array(2, n.size(c, a, 3))))
}

// Get(int index, int block=0, bool asChar=false)
func (n *arrayListNatives) get(c vm.Call) int32 {
	a, index := n.index(c)
	block := 0
	if c.Count() >= 3 {
		block = c.Int(3)
	}
	if c.Count() >= 4 && c.Bool(4) {
		if block < 0 || block >= a.blockSize*4 {
			c.Throw("invalid block %d (blocksize: %d)", block, a.blockSize)
		}
		return (a.blocks[index][block/4] >> (8 * (block % 4))) & 0xff
	}
	if block < 0 || block >= a.blockSize {
		c.Throw("invalid block %d (blocksize: %d)", block, a.blockSize)
	}
	return a.blocks[index][block]
}

// GetString(int index, char[] buffer, int maxlength)
func (n *arrayListNatives) getString(c vm.Call) int32 {
	a, index := n.index(c)
	return c.SetString(3, c.Arg(4), a.unpack(a.blocks[index]))
}

// GetArray(int index, any[] buffer, int size=-1)
func (n *arrayListNatives) getArray(c vm.Call) int32 {
	a, index := n.index(c)
	size := n.size(c, a, 4)
	c.SetArray(3, a.blocks[index][:size])
	return int32(size)
}

// Set(int index, any value, int block=0, bool asChar=false)
func (n *arrayListNatives) set(c vm.Call) int32 {
	a, index := n.index(c)
	block := 0
	if c.Count() >= 4 {
		block = c.Int(4)
	}
	if block < 0 || block >= a.blockSize {
		c.Throw("invalid block %d (blocksize: %d)", block, a.blockSize)
	}
	a.blocks[index][block] = c.Arg(3)
	return 0
}

// SetString(int index, const char[] value)
func (n *arrayListNatives) setString(c vm.Call) int32 {
	a, index := n.index(c)
	a.blocks[index] = a.pack(c.String(3))
	return 0
}

// SetArray(int index, const any[] values, int size=-1)
func (n *arrayListNatives) setArray(c vm.Call) int32 {
	a, index := n.index(c)
	size := n.size(c, a, 4)
	copy(a.blocks[index], c.Array(3, size))
	return 0
}

// Erase(int index)
func (n *arrayListNatives) erase(c vm.Call) int32 {
	a, index := n.index(c)
	a.erase(index)
	return 0
}

// FindString(const char[] item)
func (n *arrayListNatives) findString(c vm.Call) int32 {
	a := n.list(c)
	item := c.String(2)
	for i, block := range a.blocks {
		if a.unpack(block) == item {
			return int32(i)
		}
	}
	return -1
}

// FindValue(any item, int block=0)
func (n *arrayListNatives) findValue(c vm.Call) int32 {
	a := n.list(c)
	block := 0
	if c.Count() >= 3 {
		block = c.Int(3)
	}
	if block < 0 || block >= a.blockSize {
		c.Throw("invalid block %d (blocksize: %d)", block, a.blockSize)
	}
	for i, cells := range a.blocks {
		if cells[block] == c.Arg(2) {
			return int32(i)
		}
	}
	return -1
}

// Length.get
func (n *arrayListNatives) length(c vm.Call) int32 {
	return int32(len(n.list(c).blocks))
}

// BlockSize.get
func (n *arrayListNatives) blockSize(c vm.Call) int32 {
	return int32(n.list(c).blockSize)
}
