package sourcemod

import (
	"slices"
	"testing"
)

func TestArrayList_PacksStringsIntoBlocks(t *testing.T) {
	loadServer(t, ``)
	a := newArrayList(2)

	packed := a.pack("engineer")

	if len(packed) != 2 {
		t.Fatalf("pack() = %d cells, want the block size", len(packed))
	}
	if got := a.unpack(packed); got != "enginee" {
		t.Errorf("unpack() = %q, want the string cut to fit a terminator", got)
	}
	if got := a.unpack(a.pack("ok")); got != "ok" {
		t.Errorf("unpack() = %q, want ok", got)
	}
}

func TestArrayList_ResizesErasesAndClones(t *testing.T) {
	loadServer(t, ``)
	a := newArrayList(0)

	a.push([]int32{1})
	a.push([]int32{2})
	a.push([]int32{3})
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
