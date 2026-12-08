package sourcemod

import "testing"

func TestDynamicHook_StartsWithNoCallbacks(t *testing.T) {
	loadServer(t, ``)

	hook := newDynamicHook("CTFPlayer::DropAmmoPack", true)

	if hook.name != "CTFPlayer::DropAmmoPack" || !hook.detour || hook.gamerules || hook.callbacks == nil || len(hook.callbacks) != 0 {
		t.Errorf("newDynamicHook() = %+v", hook)
	}
}
