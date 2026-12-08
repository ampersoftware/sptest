package sourcemod

import "testing"

func TestHandleTable_AllocatesFromFirstHandleAndFrees(t *testing.T) {
	loadServer(t, ``)
	handles := newHandleTable()

	first, second := handles.alloc("a"), handles.alloc("b")
	handles.free(first)

	if first != firstHandle || second != firstHandle+1 {
		t.Errorf("alloc() = %x, %x; want %x, %x", first, second, firstHandle, firstHandle+1)
	}
	if _, ok := handles.lookup(first); ok {
		t.Error("lookup() found a freed handle")
	}
	if object, ok := handles.lookup(second); !ok || object != "b" {
		t.Errorf("lookup() = %v, %t; want b", object, ok)
	}
	if got := handles.count(); got != 1 {
		t.Errorf("count() = %d, want 1", got)
	}
}
