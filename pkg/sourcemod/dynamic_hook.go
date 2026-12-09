package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newDynamicHook(name string, detour bool, thisType, returnType string, argTypes []string) *dynamicHook {
	return &dynamicHook{
		name:       name,
		detour:     detour,
		thisType:   thisType,
		returnType: returnType,
		argTypes:   argTypes,
		callbacks:  map[int32]vm.FuncID{},
	}
}

// dynamicHook is a DHooks DynamicHook or DynamicDetour created from gamedata.
type dynamicHook struct {
	name       string
	detour     bool
	thisType   string              // "ignore", "entity" or "address"
	returnType string              // "void", "int", "bool", "float", "vector", ...
	argTypes   []string            // argument types, in order
	callbacks  map[int32]vm.FuncID // by HookMode (Hook_Pre, Hook_Post)
	gamerules  bool                // HookGamerules was called
}
