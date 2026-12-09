package sourcemod

import "slices"

// Kinds of value a StringMap entry holds.
const (
	stringMapCell = iota
	stringMapArray
	stringMapString
)

func newStringMapEntry(kind int, cells []int32, text string) *stringMapEntry {
	return &stringMapEntry{kind: kind, cells: slices.Clone(cells), text: text}
}

// stringMapEntry is the value stored under one StringMap key: a cell (cells
// holds one), an array of cells, or a string.
type stringMapEntry struct {
	kind  int
	cells []int32
	text  string
}

// value returns the cell GetValue reads: the cell itself, or for
// compatibility the first cell of an array. It is false for a string or an
// empty array.
func (e *stringMapEntry) value() (int32, bool) {
	if e.kind == stringMapString || len(e.cells) == 0 {
		return 0, false
	}
	return e.cells[0], true
}

// array returns the cells GetArray reads: the array, or the cell as an array
// of one. It is false for a string.
func (e *stringMapEntry) array() ([]int32, bool) {
	if e.kind == stringMapString {
		return nil, false
	}
	return e.cells, true
}
