package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newEntityHook(kind int32, callback vm.FuncID) entityHook {
	return entityHook{kind: kind, callback: callback}
}

// entityHook is an SDKHook callback on an entity.
type entityHook struct {
	kind     int32 // SDKHookType
	callback vm.FuncID
}
