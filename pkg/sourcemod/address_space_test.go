package sourcemod

import "testing"

func TestAddressSpace_LoadsWhatWasStoredLittleEndian(t *testing.T) {
	loadServer(t, ``)
	a := newAddressSpace()

	a.store(0x1000, 0x11223344, 4)

	if got := a.load(0x1000, 4); got != 0x11223344 {
		t.Errorf("load(4) = %#x, want 0x11223344", got)
	}
	if got := a.load(0x1001, 1); got != 0x33 {
		t.Errorf("load(1) = %#x, want 0x33", got)
	}
}

func TestAddressSpace_MapsLiveEntityBlocksAndStoredBytesOnly(t *testing.T) {
	loadServer(t, ``)
	a := newAddressSpace()
	a.store(0x1000, 1, 1)
	live := func(index int) bool { return index == 40 }

	if !a.mapped(a.entityAddress(40)+8, 4, live) {
		t.Error("a live entity's block is not mapped")
	}
	if a.mapped(a.entityAddress(41), 4, live) {
		t.Error("a dead entity's block is mapped")
	}
	if !a.mapped(0x1000, 1, live) || a.mapped(0x1000, 2, live) {
		t.Error("stored bytes are not mapped exactly")
	}
	if got := a.entityAt(a.entityAddress(40) + 12); got != 40 {
		t.Errorf("entityAt() = %d, want 40", got)
	}
}

func TestAddressSpace_ClearEntityForgetsItsBlock(t *testing.T) {
	loadServer(t, ``)
	a := newAddressSpace()
	a.store(a.entityAddress(40), 7, 4)

	a.clearEntity(40)

	if got := a.load(a.entityAddress(40), 4); got != 0 {
		t.Errorf("load() = %d after clearEntity, want 0", got)
	}
}
