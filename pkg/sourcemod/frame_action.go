package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newFrameAction(callback vm.FuncID, data int32) frameAction {
	return frameAction{callback: callback, data: data}
}

// frameAction is a RequestFrame callback waiting for the next frame.
type frameAction struct {
	callback vm.FuncID
	data     int32
}
