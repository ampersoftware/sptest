package sourcemod

import "testing"

func TestDynamicHook_StartsWithNoCallbacks(t *testing.T) {
	loadServer(t, ``)

	hook := newDynamicHook("CTFPlayer::DropAmmoPack", true, "entity", "void", []string{"bool"})

	if hook.name != "CTFPlayer::DropAmmoPack" || !hook.detour || hook.gamerules || hook.callbacks == nil || len(hook.callbacks) != 0 ||
		hook.thisType != "entity" || hook.returnType != "void" || len(hook.argTypes) != 1 {
		t.Errorf("newDynamicHook() = %+v", hook)
	}
}
