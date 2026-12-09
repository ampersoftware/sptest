package sourcemod

import "slices"

func newDataPack() *dataPack {
	return &dataPack{}
}

// dataPack is a DataPack: a sequence of typed entries with a read/write
// position, which is the index of the next entry.
type dataPack struct {
	entries  []*dataPackEntry
	position int
}

// write stores entry at the position and moves past it: inserting before the
// entries from the position on when insert is set, else overwriting the
// entry there, or appending at the end.
func (p *dataPack) write(entry *dataPackEntry, insert bool) {
	switch {
	case insert:
		p.entries = slices.Insert(p.entries, p.position, entry)
	case p.position < len(p.entries):
		p.entries[p.position] = entry
	default:
		p.entries = append(p.entries, entry)
	}
	p.position++
}

// readable reports whether an entry is left to read.
func (p *dataPack) readable() bool {
	return p.position < len(p.entries)
}

// reset moves back to the start, dropping every entry when clear is set.
func (p *dataPack) reset(clear bool) {
	p.position = 0
	if clear {
		p.entries = nil
	}
}
