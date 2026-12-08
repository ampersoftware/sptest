package sourcemod

import "testing"

func TestEventHook_HoldsTheCallbackAndMode(t *testing.T) {
	loadServer(t, ``)

	hook := newEventHook(5, eventHookModePre)

	if hook.callback != 5 || hook.mode != eventHookModePre {
		t.Errorf("newEventHook() = %+v", hook)
	}
}
