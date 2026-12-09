package sourcemod

import (
	"slices"
	"testing"
)

func TestStringMap_KeepsKeysInTheOrderTheyWereAdded(t *testing.T) {
	loadServer(t, ``)
	m := newStringMap()

	m.set("b", newStringMapEntry(stringMapCell, []int32{1}, ""), true)
	m.set("a", newStringMapEntry(stringMapCell, []int32{2}, ""), true)
	replaced := m.set("b", newStringMapEntry(stringMapCell, []int32{3}, ""), true)
	refused := m.set("a", newStringMapEntry(stringMapCell, []int32{4}, ""), false)
	copied := m.clone()
	removed := m.remove("b")

	if !replaced || refused || !removed {
		t.Errorf("set, set, remove = %v, %v, %v; want true, false, true", replaced, refused, removed)
	}
	if !slices.Equal(m.keys, []string{"a"}) || m.entries["a"].cells[0] != 2 {
		t.Errorf("keys = %q, a = %v; want [a] holding 2", m.keys, m.entries["a"].cells)
	}
	if !slices.Equal(copied.keys, []string{"b", "a"}) || copied.entries["b"].cells[0] != 3 {
		t.Errorf("clone keys = %q, want [b a] with b replaced", copied.keys)
	}
	m.clear()
	if len(m.keys) != 0 || len(m.entries) != 0 || m.remove("a") {
		t.Error("clear() left keys behind")
	}
}
