package sourcemod

import "slices"

// Types of value a DataPack entry holds, numbered like SourceMod's
// CDataPackType so error messages match.
const (
	dataPackCell       = 1
	dataPackFloat      = 2
	dataPackString     = 3
	dataPackFunction   = 4
	dataPackCellArray  = 5
	dataPackFloatArray = 6
)

func newDataPackEntry(kind int, cells []int32, text string) *dataPackEntry {
	return &dataPackEntry{kind: kind, cells: slices.Clone(cells), text: text}
}

// dataPackEntry is one value written to a DataPack: a cell, float or
// function (cells holds one), an array of cells or floats, or a string.
type dataPackEntry struct {
	kind  int
	cells []int32
	text  string
}
