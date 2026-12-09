package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newArrayStackNatives(s *server) *arrayStackNatives {
	return &arrayStackNatives{s: s}
}

// arrayStackNatives implements the ArrayStack methodmap and the adt_stack.inc
// functions it replaced. The methods raise an error on an empty stack; the
// old functions return false instead.
type arrayStackNatives struct {
	s *server
}

func (n *arrayStackNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"ArrayStack.ArrayStack":    n.create,
		"CreateStack":              n.create,
		"ArrayStack.Clear":         n.clear,
		"ArrayStack.Clone":         n.clone,
		"ArrayStack.Push":          n.push,
		"PushStackCell":            n.push,
		"ArrayStack.PushString":    n.pushString,
		"PushStackString":          n.pushString,
		"ArrayStack.PushArray":     n.pushArray,
		"PushStackArray":           n.pushArray,
		"ArrayStack.Pop":           n.pop,
		"ArrayStack.Top":           n.top,
		"ArrayStack.PopString":     n.popString,
		"ArrayStack.TopString":     n.topString,
		"ArrayStack.PopArray":      n.popArray,
		"ArrayStack.TopArray":      n.topArray,
		"PopStackCell":             n.popStackCell,
		"PopStackString":           n.popStackString,
		"PopStackArray":            n.popStackArray,
		"ArrayStack.Empty.get":     n.empty,
		"IsStackEmpty":             n.empty,
		"ArrayStack.Length.get":    n.length,
		"ArrayStack.BlockSize.get": n.blockSize,
		"GetStackBlockSize":        n.blockSize,
	}
}

// stack returns the ArrayStack behind handle argument 1.
func (n *arrayStackNatives) stack(c vm.Call) *arrayStack {
	s, ok := n.s.handles.get(c, 1).(*arrayStack)
	if !ok {
		c.Throw("handle %x is not an ArrayStack", c.Arg(1))
	}
	return s
}

// take returns the top block, popping it if pop; on an empty stack it raises
// an error when strict, and otherwise returns false.
func (n *arrayStackNatives) take(c vm.Call, pop, strict bool) (*arrayStack, []int32, bool) {
	s := n.stack(c)
	block, ok := s.top(pop)
	if !ok && strict {
		c.Throw("stack is empty")
	}
	return s, block, ok
}

// optional returns argument i, or fallback when the plugin did not pass it.
func (n *arrayStackNatives) optional(c vm.Call, i int, fallback int) int {
	if c.Count() >= i {
		return c.Int(i)
	}
	return fallback
}

// cell reads a cell of block at the block offset argument i, as a byte
// when argument i+1 (asChar) is set.
func (n *arrayStackNatives) cell(c vm.Call, s *arrayStack, block []int32, i int) int32 {
	offset := n.optional(c, i, 0)
	asChar := c.Count() > i && c.Bool(i+1)
	limit := s.list.blockSize
	if asChar {
		limit *= 4
	}
	if offset < 0 || offset >= limit {
		c.Throw("invalid block %d (blocksize: %d)", offset, s.list.blockSize)
	}
	if asChar {
		return (block[offset/4] >> (8 * (offset % 4))) & 0xff
	}
	return block[offset]
}

// size returns the optional size argument i, capped at the block size.
func (n *arrayStackNatives) size(c vm.Call, s *arrayStack, i int) int {
	size := n.optional(c, i, -1)
	if size < 0 || size > s.list.blockSize {
		return s.list.blockSize
	}
	return size
}

// ArrayStack(int blocksize=1)
func (n *arrayStackNatives) create(c vm.Call) int32 {
	return n.s.handles.alloc(newArrayStack(n.optional(c, 1, 1)))
}

// Clear()
func (n *arrayStackNatives) clear(c vm.Call) int32 {
	n.stack(c).list.blocks = nil
	return 0
}

// Clone()
func (n *arrayStackNatives) clone(c vm.Call) int32 {
	return n.s.handles.alloc(n.stack(c).clone())
}

// Push(any value)
func (n *arrayStackNatives) push(c vm.Call) int32 {
	n.stack(c).list.push([]int32{c.Arg(2)})
	return 0
}

// PushString(const char[] value)
func (n *arrayStackNatives) pushString(c vm.Call) int32 {
	list := n.stack(c).list
	index := list.push(nil)
	list.putString(list.blocks[index], c.String(2), list.blockSize*4)
	return 0
}

// PushArray(const any[] values, int size=-1)
func (n *arrayStackNatives) pushArray(c vm.Call) int32 {
	s := n.stack(c)
	s.list.push(c.Array(2, n.size(c, s, 3)))
	return 0
}

// Pop(int block=0, bool asChar=false)
func (n *arrayStackNatives) pop(c vm.Call) int32 {
	s, block, _ := n.take(c, true, true)
	return n.cell(c, s, block, 2)
}

// Top(int block=0, bool asChar=false)
func (n *arrayStackNatives) top(c vm.Call) int32 {
	s, block, _ := n.take(c, false, true)
	return n.cell(c, s, block, 2)
}

// readString copies block's string into buffer argument 2 and stores the
// bytes written in the optional by-reference argument 4.
func (n *arrayStackNatives) readString(c vm.Call, s *arrayStack, block []int32) {
	written := c.SetString(2, c.Arg(3), s.list.getString(block))
	if c.Count() >= 4 {
		c.SetRef(4, written)
	}
}

// PopString(char[] buffer, int maxlength, int &written = 0)
func (n *arrayStackNatives) popString(c vm.Call) int32 {
	s, block, _ := n.take(c, true, true)
	n.readString(c, s, block)
	return 0
}

// TopString(char[] buffer, int maxlength, int &written = 0)
func (n *arrayStackNatives) topString(c vm.Call) int32 {
	s, block, _ := n.take(c, false, true)
	n.readString(c, s, block)
	return 0
}

// PopArray(any[] buffer, int size=-1)
func (n *arrayStackNatives) popArray(c vm.Call) int32 {
	s, block, _ := n.take(c, true, true)
	c.SetArray(2, block[:n.size(c, s, 3)])
	return 0
}

// TopArray(any[] buffer, int size=-1)
func (n *arrayStackNatives) topArray(c vm.Call) int32 {
	s, block, _ := n.take(c, false, true)
	c.SetArray(2, block[:n.size(c, s, 3)])
	return 0
}

// PopStackCell(Handle stack, any &value, int block=0, bool asChar=false)
func (n *arrayStackNatives) popStackCell(c vm.Call) int32 {
	s, block, ok := n.take(c, true, false)
	if !ok {
		return 0
	}
	c.SetRef(2, n.cell(c, s, block, 3))
	return 1
}

// PopStackString(Handle stack, char[] buffer, int maxlength, int &written=0)
func (n *arrayStackNatives) popStackString(c vm.Call) int32 {
	s, block, ok := n.take(c, true, false)
	if !ok {
		return 0
	}
	n.readString(c, s, block)
	return 1
}

// PopStackArray(Handle stack, any[] buffer, int size=-1)
func (n *arrayStackNatives) popStackArray(c vm.Call) int32 {
	s, block, ok := n.take(c, true, false)
	if !ok {
		return 0
	}
	c.SetArray(2, block[:n.size(c, s, 3)])
	return 1
}

// Empty.get
func (n *arrayStackNatives) empty(c vm.Call) int32 {
	return vm.Bool(len(n.stack(c).list.blocks) == 0)
}

// Length.get
func (n *arrayStackNatives) length(c vm.Call) int32 {
	return int32(len(n.stack(c).list.blocks))
}

// BlockSize.get
func (n *arrayStackNatives) blockSize(c vm.Call) int32 {
	return int32(n.stack(c).list.blockSize)
}
