package sourcemod

import (
	"slices"
	"testing"
)

func TestArrayList_PacksStringsIntoBlocksWithoutTouchingTheRest(t *testing.T) {
	loadServer(t, ``)
	a := newArrayList(3)
	cells := []int32{-1, -1, -1}

	written := a.putString(cells, "engineer", 6)

	if written != 5 || a.getString(cells) != "engin" {
		t.Errorf("putString() = %d, read back %q; want 5, engin", written, a.getString(cells))
	}
	if cells[2] != -1 {
		t.Errorf("cells[2] = %#x, want the cell after the terminator untouched", cells[2])
	}
	if got := a.putString(cells, "x", 0); got != 0 {
		t.Errorf("putString() into no bytes = %d, want 0", got)
	}
}

func TestArrayList_ReadsAndWritesSingleBytes(t *testing.T) {
	loadServer(t, ``)
	a := newArrayList(2)
	a.push(nil)

	a.setByte(0, 5, 0x1ff)

	if got := a.getByte(0, 5); got != 0xff {
		t.Errorf("getByte() = %#x, want 0xff", got)
	}
	if a.blocks[0][1] != 0xff00 {
		t.Errorf("block = %#x, want byte 5 to be the second byte of cell 1", a.blocks[0])
	}
}

func TestArrayList_ResizesErasesAndClones(t *testing.T) {
	loadServer(t, ``)
	a := newArrayList(0)

	a.push([]int32{1})
	a.push([]int32{2})
	a.push([]int32{3})
	a.erase(1)
	a.shiftUp(1)
	a.erase(1)
	copied := a.clone()
	a.blocks[0][0] = 9
	a.resize(4)

	if a.blockSize != 1 {
		t.Errorf("blockSize = %d, want at least 1", a.blockSize)
	}
	if len(a.blocks) != 4 || a.blocks[1][0] != 3 || a.blocks[3][0] != 0 {
		t.Errorf("blocks = %v, want [9 3 0 0]", a.blocks)
	}
	if got := [][]int32{{1}, {3}}; !slices.EqualFunc(copied.blocks, got, slices.Equal) {
		t.Errorf("clone = %v, want an independent %v", copied.blocks, got)
	}
	if a.valid(4) || !a.valid(3) || a.valid(-1) {
		t.Error("valid() disagrees with the length")
	}
}
