package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

const (
	eventHookModePre        int32 = 0
	eventHookModePost       int32 = 1
	eventHookModePostNoCopy int32 = 2

	pluginHandled int32 = 3
)

func newEventHook(callback vm.FuncID, mode int32) *eventHook {
	return &eventHook{callback: callback, mode: mode}
}

// eventHook is a HookEvent callback.
type eventHook struct {
	callback vm.FuncID
	mode     int32 // EventHookMode
}
