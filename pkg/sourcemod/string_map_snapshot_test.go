package sourcemod

import (
	"slices"
	"testing"
)

func TestStringMapSnapshot_KeepsItsOwnCopyOfTheKeys(t *testing.T) {
	loadServer(t, ``)
	keys := []string{"a", "b"}

	snapshot := newStringMapSnapshot(keys)
	keys[0] = "changed"

	if !slices.Equal(snapshot.keys, []string{"a", "b"}) {
		t.Errorf("keys = %q, want [a b]", snapshot.keys)
	}
}
