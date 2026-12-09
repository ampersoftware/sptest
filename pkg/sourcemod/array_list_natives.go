package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newArrayListNatives(s *server) *arrayListNatives {
	return &arrayListNatives{s: s}
}

// arrayListNatives implements the ArrayList methodmap and the adt_array.inc
// functions it replaced. Sorting is in sortingNatives.
type arrayListNatives struct {
	s *server
}

func (n *arrayListNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"ArrayList.ArrayList":     n.create,
		"CreateArray":             n.create,
		"ArrayList.Clear":         n.clear,
		"ClearArray":              n.clear,
		"ArrayList.Clone":         n.clone,
		"CloneArray":              n.clone,
		"ArrayList.Resize":        n.resize,
		"ResizeArray":             n.resize,
		"ArrayList.Push":          n.push,
		"PushArrayCell":           n.push,
		"ArrayList.PushString":    n.pushString,
		"PushArrayString":         n.pushString,
		"ArrayList.PushArray":     n.pushArray,
		"PushArrayArray":          n.pushArray,
		"ArrayList.Get":           n.get,
		"GetArrayCell":            n.get,
		"ArrayList.GetString":     n.getString,
		"GetArrayString":          n.getString,
		"ArrayList.GetArray":      n.getArray,
		"GetArrayArray":           n.getArray,
		"ArrayList.Set":           n.set,
		"SetArrayCell":            n.set,
		"ArrayList.SetString":     n.setString,
		"SetArrayString":          n.setString,
		"ArrayList.SetArray":      n.setArray,
		"SetArrayArray":           n.setArray,
		"ArrayList.ShiftUp":       n.shiftUp,
		"ShiftArrayUp":            n.shiftUp,
		"ArrayList.Erase":         n.erase,
		"RemoveFromArray":         n.erase,
		"ArrayList.SwapAt":        n.swapAt,
		"SwapArrayItems":          n.swapAt,
		"ArrayList.FindString":    n.findString,
		"FindStringInArray":       n.findString,
		"ArrayList.FindValue":     n.findValue,
		"FindValueInArray":        n.findValue,
		"ArrayList.Length.get":    n.length,
		"GetArraySize":            n.length,
		"ArrayList.BlockSize.get": n.blockSize,
		"GetArrayBlockSize":       n.blockSize,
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

// at returns the list and the index in argument i, raising a script error
// when it is out of range.
func (n *arrayListNatives) at(c vm.Call, i int) (*arrayList, int) {
	a := n.list(c)
	index := c.Int(i)
	if !a.valid(index) {
		c.Throw("invalid index %d (count: %d)", index, len(a.blocks))
	}
	return a, index
}

// optional returns argument i, or fallback when the plugin did not pass it.
func (n *arrayListNatives) optional(c vm.Call, i int, fallback int) int {
	if c.Count() >= i {
		return c.Int(i)
	}
	return fallback
}

// block returns the optional block offset argument i, raising SourceMod's
// error when it lies outside a block of a (in bytes when asChar).
func (n *arrayListNatives) block(c vm.Call, a *arrayList, i int, asChar bool) int {
	block, limit := n.optional(c, i, 0), a.blockSize
	if asChar {
		limit *= 4
	}
	if block < 0 || block >= limit {
		c.Throw("invalid block %d (blocksize: %d)", block, a.blockSize)
	}
	return block
}

// cells returns how many cells from a block offset an array operation
// covers: size argument i, or the rest of the block when it is missing,
// negative or too big.
func (n *arrayListNatives) cells(c vm.Call, a *arrayList, i, block int) int {
	size := n.optional(c, i, -1)
	if size < 0 || size > a.blockSize-block {
		return a.blockSize - block
	}
	return size
}

// ArrayList(int blocksize=1, int startsize=0)
func (n *arrayListNatives) create(c vm.Call) int32 {
	a := newArrayList(n.optional(c, 1, 1))
	if startSize := n.optional(c, 2, 0); startSize > 0 {
		a.resize(startSize)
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
	index := a.push(nil)
	a.putString(a.blocks[index], c.String(2), a.blockSize*4)
	return int32(index)
}

// PushArray(const any[] values, int size=-1)
func (n *arrayListNatives) pushArray(c vm.Call) int32 {
	a := n.list(c)
	return int32(a.push(c.Array(2, n.cells(c, a, 3, 0))))
}

// Get(int index, int block=0, bool asChar=false)
func (n *arrayListNatives) get(c vm.Call) int32 {
	a, index := n.at(c, 2)
	asChar := c.Count() >= 4 && c.Bool(4)
	block := n.block(c, a, 3, asChar)
	if asChar {
		return a.getByte(index, block)
	}
	return a.blocks[index][block]
}

// GetString(int index, char[] buffer, int maxlength, int block=0) returns the bytes written.
func (n *arrayListNatives) getString(c vm.Call) int32 {
	a, index := n.at(c, 2)
	block := n.block(c, a, 5, false)
	return c.SetString(3, c.Arg(4), a.getString(a.blocks[index][block:]))
}

// GetArray(int index, any[] buffer, int size=-1, int block=0) returns the cells written.
func (n *arrayListNatives) getArray(c vm.Call) int32 {
	a, index := n.at(c, 2)
	block := n.block(c, a, 5, false)
	size := n.cells(c, a, 4, block)
	c.SetArray(3, a.blocks[index][block:block+size])
	return int32(size)
}

// Set(int index, any value, int block=0, bool asChar=false)
func (n *arrayListNatives) set(c vm.Call) int32 {
	a, index := n.at(c, 2)
	asChar := c.Count() >= 5 && c.Bool(5)
	block := n.block(c, a, 4, asChar)
	if asChar {
		a.setByte(index, block, c.Arg(3))
		return 0
	}
	a.blocks[index][block] = c.Arg(3)
	return 0
}

// SetString(int index, const char[] value, int size=-1, int block=0) returns the bytes written.
func (n *arrayListNatives) setString(c vm.Call) int32 {
	a, index := n.at(c, 2)
	block := n.block(c, a, 5, false)
	maxBytes := (a.blockSize - block) * 4
	if size := n.optional(c, 4, -1); size >= 0 && size < maxBytes {
		maxBytes = size
	}
	return int32(a.putString(a.blocks[index][block:], c.String(3), maxBytes))
}

// SetArray(int index, const any[] values, int size=-1, int block=0) returns the cells written.
func (n *arrayListNatives) setArray(c vm.Call) int32 {
	a, index := n.at(c, 2)
	block := n.block(c, a, 5, false)
	size := n.cells(c, a, 4, block)
	copy(a.blocks[index][block:], c.Array(3, size))
	return int32(size)
}

// ShiftUp(int index)
func (n *arrayListNatives) shiftUp(c vm.Call) int32 {
	a, index := n.at(c, 2)
	a.shiftUp(index)
	return 0
}

// Erase(int index)
func (n *arrayListNatives) erase(c vm.Call) int32 {
	a, index := n.at(c, 2)
	a.erase(index)
	return 0
}

// SwapAt(int index1, int index2)
func (n *arrayListNatives) swapAt(c vm.Call) int32 {
	a, first := n.at(c, 2)
	_, second := n.at(c, 3)
	a.blocks[first], a.blocks[second] = a.blocks[second], a.blocks[first]
	return 0
}

// FindString(const char[] item, int block=0)
func (n *arrayListNatives) findString(c vm.Call) int32 {
	a := n.list(c)
	block := n.block(c, a, 3, false)
	item := c.String(2)
	for i, cells := range a.blocks {
		if a.getString(cells[block:]) == item {
			return int32(i)
		}
	}
	return -1
}

// FindValue(any item, int block=0)
func (n *arrayListNatives) findValue(c vm.Call) int32 {
	a := n.list(c)
	block := n.block(c, a, 3, false)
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
