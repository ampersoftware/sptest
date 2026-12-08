package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

const (
	timerRepeat          int32 = 1 << 0
	timerFlagNoMapChange int32 = 1 << 1
	timerDataHandleClose int32 = 1 << 9

	pluginStop int32 = 4
)

func newTimer(interval float32, callback vm.FuncID, data, flags int32, next float32) *timer {
	return &timer{interval: interval, callback: callback, data: data, flags: flags, next: next}
}

// timer is a CreateTimer timer.
type timer struct {
	handle   int32
	interval float32
	callback vm.FuncID
	data     int32
	flags    int32
	next     float32 // game time it fires at
	killed   bool
}
