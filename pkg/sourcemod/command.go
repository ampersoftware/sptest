package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newCommand(name string, callback vm.FuncID, description string, adminFlags, flags int32) *command {
	return &command{name: name, callback: callback, description: description, adminFlags: adminFlags, flags: flags}
}

// command is a console command the plugin registered.
type command struct {
	name        string
	callback    vm.FuncID
	description string
	adminFlags  int32 // 0 for console and server commands
	flags       int32 // FCVAR flags
}
