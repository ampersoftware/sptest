package sourcemod

import "testing"

func TestDataPack_WritesOverwriteInsertOrAppendAtThePosition(t *testing.T) {
	loadServer(t, ``)
	p := newDataPack()
	entry := func(value int32) *dataPackEntry { return newDataPackEntry(dataPackCell, []int32{value}, "") }

	p.write(entry(1), false)
	p.write(entry(2), false)
	p.position = 0
	p.write(entry(3), false)
	p.write(entry(4), true)

	var got []int32
	for _, e := range p.entries {
		got = append(got, e.cells[0])
	}
	if len(got) != 3 || got[0] != 3 || got[1] != 4 || got[2] != 2 {
		t.Errorf("entries = %v, want [3 4 2]", got)
	}
	if p.position != 2 || !p.readable() {
		t.Errorf("position = %d, readable = %v; want 2, true", p.position, p.readable())
	}
	p.reset(true)
	if p.position != 0 || len(p.entries) != 0 || p.readable() {
		t.Error("reset(true) left entries behind")
	}
}
