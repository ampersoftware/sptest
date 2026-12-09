package sourcemod

import (
	"encoding/binary"
	"slices"
)

func newArrayList(blockSize int) *arrayList {
	return &arrayList{blockSize: max(blockSize, 1)}
}

// arrayList is an ArrayList (and the storage of an ArrayStack): a list of
// fixed-size blocks of cells. Strings are stored packed, four bytes to a
// cell, like SourceMod.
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

// putString writes s and its terminator into the bytes of cells, at most
// maxBytes bytes in all, leaving the bytes after the terminator as they were.
// It returns the bytes written, not counting the terminator.
func (a *arrayList) putString(cells []int32, s string, maxBytes int) int {
	maxBytes = min(maxBytes, len(cells)*4)
	if maxBytes <= 0 {
		return 0
	}
	data := []byte(s)
	if len(data) > maxBytes-1 {
		data = data[:maxBytes-1]
	}
	for i, b := range append(data, 0) {
		shift := uint(i%4) * 8
		cells[i/4] = int32(uint32(cells[i/4])&^(0xff<<shift) | uint32(b)<<shift)
	}
	return len(data)
}

// getString returns the NUL-terminated string packed into cells.
func (a *arrayList) getString(cells []int32) string {
	data := make([]byte, len(cells)*4)
	for i, cell := range cells {
		binary.LittleEndian.PutUint32(data[i*4:], uint32(cell))
	}
	for i, b := range data {
		if b == 0 {
			return string(data[:i])
		}
	}
	return string(data)
}

// getByte returns byte offset of block index.
func (a *arrayList) getByte(index, offset int) int32 {
	return (a.blocks[index][offset/4] >> (8 * (offset % 4))) & 0xff
}

// setByte sets byte offset of block index to value's low byte.
func (a *arrayList) setByte(index, offset int, value int32) {
	shift := uint(offset%4) * 8
	cell := &a.blocks[index][offset/4]
	*cell = int32(uint32(*cell)&^(0xff<<shift) | uint32(value&0xff)<<shift)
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

// shiftUp inserts a zeroed block at index, moving the blocks from index on up by one.
func (a *arrayList) shiftUp(index int) {
	a.blocks = slices.Insert(a.blocks, index, make([]int32, a.blockSize))
}

// clone returns a deep copy.
func (a *arrayList) clone() *arrayList {
	copied := newArrayList(a.blockSize)
	for _, block := range a.blocks {
		copied.blocks = append(copied.blocks, slices.Clone(block))
	}
	return copied
}
