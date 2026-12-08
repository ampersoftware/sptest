package sourcemod

import (
	"bytes"
	"encoding/binary"
	"slices"
)

func newArrayList(blockSize int) *arrayList {
	return &arrayList{blockSize: max(blockSize, 1)}
}

// arrayList is an ArrayList: a list of fixed-size blocks of cells. Strings are
// stored packed, four bytes to a cell, like SourceMod.
type arrayList struct {
	blockSize int
	blocks    [][]int32
}

// valid reports whether index is in range.
func (a *arrayList) valid(index int) bool {
	return index >= 0 && index < len(a.blocks)
}

// push appends a block holding cells (truncated or zero-padded) and returns its index.
func (a *arrayList) push(cells []int32) int {
	a.blocks = append(a.blocks, a.block(cells))
	return len(a.blocks) - 1
}

// block returns a new block holding cells.
func (a *arrayList) block(cells []int32) []int32 {
	block := make([]int32, a.blockSize)
	copy(block, cells)
	return block
}

// pack returns s as packed cells, truncated to fit a block with a terminator.
func (a *arrayList) pack(s string) []int32 {
	data := []byte(s)
	if limit := a.blockSize*4 - 1; len(data) > limit {
		data = data[:limit]
	}
	padded := make([]byte, a.blockSize*4)
	copy(padded, data)
	cells := make([]int32, a.blockSize)
	for i := range cells {
		cells[i] = int32(binary.LittleEndian.Uint32(padded[i*4:]))
	}
	return cells
}

// unpack returns the string packed into block.
func (a *arrayList) unpack(block []int32) string {
	data := make([]byte, len(block)*4)
	for i, cell := range block {
		binary.LittleEndian.PutUint32(data[i*4:], uint32(cell))
	}
	if end := bytes.IndexByte(data, 0); end >= 0 {
		data = data[:end]
	}
	return string(data)
}

// resize grows (with zeroed blocks) or shrinks the list to length blocks.
func (a *arrayList) resize(length int) {
	for len(a.blocks) < length {
		a.blocks = append(a.blocks, make([]int32, a.blockSize))
	}
	a.blocks = a.blocks[:length]
}

// erase removes the block at index.
func (a *arrayList) erase(index int) {
	a.blocks = slices.Delete(a.blocks, index, index+1)
}

// clone returns a deep copy.
func (a *arrayList) clone() *arrayList {
	copied := newArrayList(a.blockSize)
	for _, block := range a.blocks {
		copied.blocks = append(copied.blocks, slices.Clone(block))
	}
	return copied
}
