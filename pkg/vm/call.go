package vm

import "fmt"

func newCall(plugin Plugin, in *interpreter, mem *memory, params int32, name string) *call {
	return &call{plugin: plugin, in: in, mem: mem, params: params, name: name}
}

// call is one native invocation.
type call struct {
	plugin Plugin
	in     *interpreter
	mem    *memory
	params int32 // address of params[0], the argument count
	name   string
}

func (c *call) Plugin() Plugin { return c.plugin }

func (c *call) Name() string { return c.name }

func (c *call) Count() int { return int(c.mem.load(c.params)) }

func (c *call) Arg(i int) int32 {
	if i < 1 || i > c.Count() {
		c.Throw("argument %d out of range (%d passed)", i, c.Count())
	}
	return c.mem.load(c.params + int32(i)*cellBytes)
}

func (c *call) Int(i int) int { return int(c.Arg(i)) }

func (c *call) Bool(i int) bool { return c.Arg(i) != 0 }

func (c *call) Float(i int) float32 { return CellFloat(c.Arg(i)) }

func (c *call) Func(i int) FuncID { return FuncID(c.Arg(i)) }

func (c *call) String(i int) string { return c.mem.readString(c.Arg(i)) }

func (c *call) SetString(i int, maxBytes int32, s string) int32 {
	return c.mem.writeString(c.Arg(i), maxBytes, s)
}

// LocalCount reads the calling function's argument count, which sits two
// cells above its frame like GetLocalParams in the reference VM.
func (c *call) LocalCount() int { return int(c.mem.load(c.mem.frm + 2*cellBytes)) }

func (c *call) LocalArg(i int) int32 {
	if i < 1 || i > c.LocalCount() {
		c.Throw("local argument %d out of range (%d passed)", i, c.LocalCount())
	}
	return c.mem.load(c.mem.frm + int32(2+i)*cellBytes)
}

func (c *call) Ref(i int) int32 { return c.mem.load(c.Arg(i)) }

func (c *call) SetRef(i int, value int32) { c.mem.store(c.Arg(i), value) }

func (c *call) SetRefFloat(i int, value float32) { c.mem.store(c.Arg(i), Float(value)) }

func (c *call) Array(i int, n int) []int32 {
	address := c.Arg(i)
	c.mem.checkRange(address, int32(n)*cellBytes)
	values := make([]int32, n)
	for j := range values {
		values[j] = c.mem.load(address + int32(j)*cellBytes)
	}
	return values
}

func (c *call) SetArray(i int, values []int32) {
	address := c.Arg(i)
	c.mem.checkRange(address, int32(len(values))*cellBytes)
	for j, value := range values {
		c.mem.store(address+int32(j)*cellBytes, value)
	}
}

func (c *call) Stack() []StackFrame { return c.in.runtimeError("").Stack }

func (c *call) Throw(format string, args ...any) {
	panic(newScriptPanic(c.name + ": " + fmt.Sprintf(format, args...)))
}
