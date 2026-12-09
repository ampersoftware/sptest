package sourcemod

import (
	"cmp"
	"slices"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

// SortOrder and SortType values.
const (
	sortDescending int32 = 1
	sortRandom     int32 = 2

	sortFloat  int32 = 1
	sortString int32 = 2
)

func newSortingNatives(s *server) *sortingNatives {
	return &sortingNatives{s: s}
}

// sortingNatives implements sorting.inc and the ArrayList sort methods.
// Sorts are stable, and custom sorts call the plugin's comparison function.
type sortingNatives struct {
	s *server
}

func (n *sortingNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"SortIntegers":         n.sortIntegers,
		"SortFloats":           n.sortFloats,
		"SortStrings":          n.sortStrings,
		"SortCustom1D":         n.sortCustom1D,
		"SortCustom2D":         n.sortCustom2D,
		"SortADTArray":         n.sortADTArray,
		"ArrayList.Sort":       n.sortADTArray,
		"SortADTArrayCustom":   n.sortADTArrayCustom,
		"ArrayList.SortCustom": n.sortADTArrayCustom,
	}
}

// order returns the optional SortOrder argument i, ascending when missing.
func (n *sortingNatives) order(c vm.Call, i int) int32 {
	if c.Count() >= i {
		return c.Arg(i)
	}
	return 0
}

// handle returns the optional Handle argument i passed through to comparisons.
func (n *sortingNatives) handle(c vm.Call, i int) int32 {
	if c.Count() >= i {
		return c.Arg(i)
	}
	return 0
}

// arrange returns the order to put count items in: shuffled for
// Sort_Random, else sorted by compare (of two item indexes), reversed for
// Sort_Descending.
func (n *sortingNatives) arrange(count int, order int32, compare func(i, j int) int) []int {
	indexes := make([]int, count)
	for i := range indexes {
		indexes[i] = i
	}
	if order == sortRandom {
		n.s.urandom.Shuffle(count, func(i, j int) { indexes[i], indexes[j] = indexes[j], indexes[i] })
		return indexes
	}
	slices.SortStableFunc(indexes, func(i, j int) int {
		if order == sortDescending {
			return compare(j, i)
		}
		return compare(i, j)
	})
	return indexes
}

// cells returns values put in the order arrange gave.
func (n *sortingNatives) cells(values []int32, order []int) []int32 {
	arranged := make([]int32, len(values))
	for i, index := range order {
		arranged[i] = values[index]
	}
	return arranged
}

// rows returns the addresses of the first count sub-arrays of the 2D array
// argument 1, and the size in bytes of each, which must all be the same size.
func (n *sortingNatives) rows(c vm.Call, count int) ([]int32, int32) {
	rows := make([]int32, count)
	for i := range rows {
		rows[i] = c.Plugin().SubArray(c.Arg(1), i)
	}
	if count < 2 {
		return rows, 0
	}
	size := rows[1] - rows[0]
	for i := 1; i < count; i++ {
		if rows[i]-rows[i-1] != size || size <= 0 {
			c.Throw("the sub-arrays of the array are not laid out one after another")
		}
	}
	return rows, size
}

// SortIntegers(int[] array, int array_size, SortOrder order = Sort_Ascending)
func (n *sortingNatives) sortIntegers(c vm.Call) int32 {
	values := c.Array(1, c.Int(2))
	order := n.arrange(len(values), n.order(c, 3), func(i, j int) int { return cmp.Compare(values[i], values[j]) })
	c.SetArray(1, n.cells(values, order))
	return 0
}

// SortFloats(float[] array, int array_size, SortOrder order = Sort_Ascending)
func (n *sortingNatives) sortFloats(c vm.Call) int32 {
	values := c.Array(1, c.Int(2))
	order := n.arrange(len(values), n.order(c, 3), func(i, j int) int {
		return cmp.Compare(vm.CellFloat(values[i]), vm.CellFloat(values[j]))
	})
	c.SetArray(1, n.cells(values, order))
	return 0
}

// SortStrings(char[][] array, int array_size, SortOrder order = Sort_Ascending)
func (n *sortingNatives) sortStrings(c vm.Call) int32 {
	rows, size := n.rows(c, c.Int(2))
	texts := make([]string, len(rows))
	for i, row := range rows {
		texts[i] = c.Plugin().ReadString(row)
	}
	order := n.arrange(len(texts), n.order(c, 3), func(i, j int) int { return strings.Compare(texts[i], texts[j]) })
	for i, row := range rows {
		c.Plugin().WriteString(row, size, texts[order[i]])
	}
	return 0
}

// SortCustom1D(int[] array, int array_size, SortFunc1D sortfunc, Handle hndl=INVALID_HANDLE)
func (n *sortingNatives) sortCustom1D(c vm.Call) int32 {
	values := c.Array(1, c.Int(2))
	fn, array, hndl := c.Func(3), c.Arg(1), n.handle(c, 4)
	slices.SortStableFunc(values, func(a, b int32) int { return int(n.s.call(fn, a, b, array, hndl)) })
	c.SetArray(1, values)
	return 0
}

// SortCustom2D(any[][] array, int array_size, SortFunc2D sortfunc, Handle hndl=INVALID_HANDLE)
// compares sub-arrays in place, then moves their contents into the order found.
func (n *sortingNatives) sortCustom2D(c vm.Call) int32 {
	rows, size := n.rows(c, c.Int(2))
	fn, array, hndl := c.Func(3), c.Arg(1), n.handle(c, 4)
	sorted := slices.Clone(rows)
	slices.SortStableFunc(sorted, func(a, b int32) int { return int(n.s.call(fn, a, b, array, hndl)) })
	contents := make([][]int32, len(rows))
	for i, row := range sorted {
		contents[i] = make([]int32, size/4)
		for j := range contents[i] {
			contents[i][j] = c.Plugin().ReadCell(row + int32(j)*4)
		}
	}
	for i, row := range rows {
		for j, cell := range contents[i] {
			c.Plugin().WriteCell(row+int32(j)*4, cell)
		}
	}
	return 0
}

// list returns the ArrayList behind handle argument 1.
func (n *sortingNatives) list(c vm.Call) *arrayList {
	a, ok := n.s.handles.get(c, 1).(*arrayList)
	if !ok {
		c.Throw("handle %x is not an ArrayList", c.Arg(1))
	}
	return a
}

// SortADTArray(Handle array, SortOrder order, SortType type) and
// ArrayList.Sort(SortOrder order, SortType type) sort by each block's first
// cell, or by the string it holds.
func (n *sortingNatives) sortADTArray(c vm.Call) int32 {
	a := n.list(c)
	blocks := a.blocks
	compare := func(i, j int) int { return cmp.Compare(blocks[i][0], blocks[j][0]) }
	switch c.Arg(3) {
	case sortFloat:
		compare = func(i, j int) int { return cmp.Compare(vm.CellFloat(blocks[i][0]), vm.CellFloat(blocks[j][0])) }
	case sortString:
		compare = func(i, j int) int { return strings.Compare(a.getString(blocks[i]), a.getString(blocks[j])) }
	}
	a.blocks = make([][]int32, len(blocks))
	for i, index := range n.arrange(len(blocks), c.Arg(2), compare) {
		a.blocks[i] = blocks[index]
	}
	return 0
}

// SortADTArrayCustom(Handle array, SortFuncADTArray sortfunc, Handle hndl=INVALID_HANDLE)
// and ArrayList.SortCustom: the comparison gets indexes into the unsorted list.
func (n *sortingNatives) sortADTArrayCustom(c vm.Call) int32 {
	a := n.list(c)
	fn, array, hndl := c.Func(2), c.Arg(1), n.handle(c, 3)
	indexes := make([]int32, len(a.blocks))
	for i := range indexes {
		indexes[i] = int32(i)
	}
	slices.SortStableFunc(indexes, func(x, y int32) int { return int(n.s.call(fn, x, y, array, hndl)) })
	sorted := make([][]int32, len(indexes))
	for i, index := range indexes {
		sorted[i] = a.blocks[index]
	}
	a.blocks = sorted
	return 0
}
