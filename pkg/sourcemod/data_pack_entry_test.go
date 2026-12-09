package sourcemod

import "testing"

func TestDataPackEntry_KeepsItsOwnCopyOfTheCells(t *testing.T) {
	loadServer(t, ``)
	cells := []int32{1, 2}

	entry := newDataPackEntry(dataPackCellArray, cells, "")
	cells[0] = 9

	if entry.cells[0] != 1 || entry.kind != dataPackCellArray {
		t.Errorf("entry = %+v, want its own [1 2]", entry)
	}
}
