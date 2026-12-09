package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newDataPackNatives(s *server) *dataPackNatives {
	return &dataPackNatives{s: s}
}

// dataPackNatives implements the DataPack methodmap and the datapack.inc
// functions it replaced. Reading an entry of another type, or past the end,
// raises SourceMod's errors.
type dataPackNatives struct {
	s *server
}

func (n *dataPackNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"DataPack.DataPack":        n.create,
		"CreateDataPack":           n.create,
		"DataPack.WriteCell":       n.writeCell,
		"WritePackCell":            n.writeCell,
		"DataPack.WriteFloat":      n.writeFloat,
		"WritePackFloat":           n.writeFloat,
		"DataPack.WriteString":     n.writeString,
		"WritePackString":          n.writeString,
		"DataPack.WriteFunction":   n.writeFunction,
		"WritePackFunction":        n.writeFunction,
		"DataPack.WriteCellArray":  n.writeCellArray,
		"DataPack.WriteFloatArray": n.writeFloatArray,
		"DataPack.ReadCell":        n.readCell,
		"ReadPackCell":             n.readCell,
		"DataPack.ReadFloat":       n.readFloat,
		"ReadPackFloat":            n.readFloat,
		"DataPack.ReadString":      n.readString,
		"ReadPackString":           n.readString,
		"DataPack.ReadFunction":    n.readFunction,
		"ReadPackFunction":         n.readFunction,
		"DataPack.ReadCellArray":   n.readCellArray,
		"DataPack.ReadFloatArray":  n.readFloatArray,
		"DataPack.Reset":           n.reset,
		"ResetPack":                n.reset,
		"DataPack.IsReadable":      n.isReadable,
		"IsPackReadable":           n.isReadable,
		"DataPack.Position.get":    n.position,
		"GetPackPosition":          n.position,
		"DataPack.Position.set":    n.setPosition,
		"SetPackPosition":          n.setPosition,
	}
}

// pack returns the DataPack behind handle argument 1.
func (n *dataPackNatives) pack(c vm.Call) *dataPack {
	p, ok := n.s.handles.get(c, 1).(*dataPack)
	if !ok {
		c.Throw("handle %x is not a DataPack", c.Arg(1))
	}
	return p
}

// write writes an entry, inserting when the optional insert argument i is set.
func (n *dataPackNatives) write(c vm.Call, i int, entry *dataPackEntry) int32 {
	n.pack(c).write(entry, c.Count() >= i && c.Bool(i))
	return 0
}

// read returns the entry at the position, which must be of kind, and moves past it.
func (n *dataPackNatives) read(c vm.Call, kind int) *dataPackEntry {
	p := n.pack(c)
	if !p.readable() {
		c.Throw("data pack operation is out of bounds")
	}
	entry := p.entries[p.position]
	if entry.kind != kind {
		c.Throw("invalid data pack type (got %d / expected %d)", entry.kind, kind)
	}
	p.position++
	return entry
}

// readArray copies an array entry of kind into buffer argument 2 of count argument 3.
func (n *dataPackNatives) readArray(c vm.Call, kind int) int32 {
	entry := n.read(c, kind)
	if len(entry.cells) > c.Int(3) {
		c.Throw("input buffer too small (needed %d, got %d)", len(entry.cells), c.Int(3))
	}
	c.SetArray(2, entry.cells)
	return 0
}

// DataPack()
func (n *dataPackNatives) create(vm.Call) int32 {
	return n.s.handles.alloc(newDataPack())
}

// WriteCell(any cell, bool insert = false)
func (n *dataPackNatives) writeCell(c vm.Call) int32 {
	return n.write(c, 3, newDataPackEntry(dataPackCell, []int32{c.Arg(2)}, ""))
}

// WriteFloat(float val, bool insert = false)
func (n *dataPackNatives) writeFloat(c vm.Call) int32 {
	return n.write(c, 3, newDataPackEntry(dataPackFloat, []int32{c.Arg(2)}, ""))
}

// WriteString(const char[] str, bool insert = false)
func (n *dataPackNatives) writeString(c vm.Call) int32 {
	return n.write(c, 3, newDataPackEntry(dataPackString, nil, c.String(2)))
}

// WriteFunction(Function fktptr, bool insert = false)
func (n *dataPackNatives) writeFunction(c vm.Call) int32 {
	return n.write(c, 3, newDataPackEntry(dataPackFunction, []int32{c.Arg(2)}, ""))
}

// WriteCellArray(const any[] array, int count, bool insert = false)
func (n *dataPackNatives) writeCellArray(c vm.Call) int32 {
	return n.write(c, 4, newDataPackEntry(dataPackCellArray, c.Array(2, max(c.Int(3), 0)), ""))
}

// WriteFloatArray(const float[] array, int count, bool insert = false)
func (n *dataPackNatives) writeFloatArray(c vm.Call) int32 {
	return n.write(c, 4, newDataPackEntry(dataPackFloatArray, c.Array(2, max(c.Int(3), 0)), ""))
}

// ReadCell()
func (n *dataPackNatives) readCell(c vm.Call) int32 {
	return n.read(c, dataPackCell).cells[0]
}

// ReadFloat()
func (n *dataPackNatives) readFloat(c vm.Call) int32 {
	return n.read(c, dataPackFloat).cells[0]
}

// ReadString(char[] buffer, int maxlen)
func (n *dataPackNatives) readString(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.read(c, dataPackString).text)
	return 0
}

// ReadFunction()
func (n *dataPackNatives) readFunction(c vm.Call) int32 {
	return n.read(c, dataPackFunction).cells[0]
}

// ReadCellArray(any[] buffer, int count)
func (n *dataPackNatives) readCellArray(c vm.Call) int32 {
	return n.readArray(c, dataPackCellArray)
}

// ReadFloatArray(float[] buffer, int count)
func (n *dataPackNatives) readFloatArray(c vm.Call) int32 {
	return n.readArray(c, dataPackFloatArray)
}

// Reset(bool clear=false)
func (n *dataPackNatives) reset(c vm.Call) int32 {
	n.pack(c).reset(c.Count() >= 2 && c.Bool(2))
	return 0
}

// IsReadable(int unused = 0)
func (n *dataPackNatives) isReadable(c vm.Call) int32 {
	return vm.Bool(n.pack(c).readable())
}

// Position.get
func (n *dataPackNatives) position(c vm.Call) int32 {
	return int32(n.pack(c).position)
}

// Position.set(DataPackPos pos)
func (n *dataPackNatives) setPosition(c vm.Call) int32 {
	p := n.pack(c)
	position := c.Int(2)
	if position < 0 || position > len(p.entries) {
		c.Throw("invalid data pack position, %d is out of bounds (%d)", position, len(p.entries))
	}
	p.position = position
	return 0
}
