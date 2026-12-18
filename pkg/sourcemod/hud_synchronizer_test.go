package sourcemod

import "testing"

func TestHudSynchronizer_EachIsADistinctOwner(t *testing.T) {
	loadServer(t, ``)

	first, second := newHudSynchronizer(1), newHudSynchronizer(2)

	if first == second || first.id == second.id {
		t.Errorf("newHudSynchronizer() = %+v and %+v, want two distinct synchronizers", first, second)
	}
}
