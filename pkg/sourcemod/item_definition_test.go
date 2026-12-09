package sourcemod

import "testing"

func TestItemDefinition_HoldsTheWeaponSlot(t *testing.T) {
	loadServer(t, ``)

	item := newItemDefinition(2)

	if item.slot != 2 {
		t.Errorf("newItemDefinition() = %+v", item)
	}
}
