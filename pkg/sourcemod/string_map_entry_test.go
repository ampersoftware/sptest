package sourcemod

import "testing"

func TestStringMapEntry_ReadsCellsAsArraysButNeverStrings(t *testing.T) {
	loadServer(t, ``)
	cell := newStringMapEntry(stringMapCell, []int32{5}, "")
	array := newStringMapEntry(stringMapArray, []int32{6, 7}, "")
	empty := newStringMapEntry(stringMapArray, nil, "")
	text := newStringMapEntry(stringMapString, nil, "x")

	if value, ok := array.value(); !ok || value != 6 {
		t.Errorf("array.value() = %d, %v; want its first cell", value, ok)
	}
	if cells, ok := cell.array(); !ok || len(cells) != 1 || cells[0] != 5 {
		t.Errorf("cell.array() = %v, %v; want [5]", cells, ok)
	}
	if _, ok := empty.value(); ok {
		t.Error("empty.value() is ok, want false")
	}
	if _, ok := text.value(); ok {
		t.Error("text.value() is ok, want false")
	}
	if _, ok := text.array(); ok {
		t.Error("text.array() is ok, want false")
	}
}
