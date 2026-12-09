package sourcemod

import "slices"

func newStringMapSnapshot(keys []string) *stringMapSnapshot {
	return &stringMapSnapshot{keys: slices.Clone(keys)}
}

// stringMapSnapshot is a StringMapSnapshot: the keys a StringMap held when
// the snapshot was taken.
type stringMapSnapshot struct {
	keys []string
}
