package sourcemod

import "testing"

func TestEntityHook_HoldsTheKindAndCallback(t *testing.T) {
	loadServer(t, ``)

	hook := newEntityHook(2, 5)

	if hook.kind != 2 || hook.callback != 5 {
		t.Errorf("newEntityHook() = %+v", hook)
	}
}
