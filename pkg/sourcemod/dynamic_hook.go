package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newDynamicHook(name string, detour bool) *dynamicHook {
	return &dynamicHook{name: name, detour: detour, callbacks: map[int32]vm.FuncID{}}
}

// dynamicHook is a DHooks DynamicHook or DynamicDetour created from gamedata.
type dynamicHook struct {
	name      string
	detour    bool
	callbacks map[int32]vm.FuncID // by HookMode (Hook_Pre, Hook_Post)
	gamerules bool                // HookGamerules was called
}
