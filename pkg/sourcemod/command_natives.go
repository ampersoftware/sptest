package sourcemod

import (
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newCommandNatives(s *server) *commandNatives {
	return &commandNatives{s: s}
}

// commandNatives implements registering console commands and command listeners.
type commandNatives struct {
	s *server
}

func (n *commandNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"RegAdminCmd":        n.regAdminCmd,
		"RegConsoleCmd":      n.regConsoleCmd,
		"RegServerCmd":       n.regConsoleCmd,
		"AddCommandListener": n.addCommandListener,
	}
}

// RegAdminCmd(const char[] cmd, ConCmd callback, int adminflags, const char[] description="", ...)
func (n *commandNatives) regAdminCmd(c vm.Call) int32 {
	description := ""
	if c.Count() >= 4 {
		description = c.String(4)
	}
	name := c.String(1)
	n.s.commands[strings.ToLower(name)] = newCommand(name, c.Func(2), description, c.Arg(3))
	return 0
}

// RegConsoleCmd / RegServerCmd(const char[] cmd, ConCmd callback, const char[] description="", int flags=0)
func (n *commandNatives) regConsoleCmd(c vm.Call) int32 {
	description := ""
	if c.Count() >= 3 {
		description = c.String(3)
	}
	name := c.String(1)
	n.s.commands[strings.ToLower(name)] = newCommand(name, c.Func(2), description, 0)
	return 0
}

// AddCommandListener(CommandListener callback, const char[] command="")
func (n *commandNatives) addCommandListener(c vm.Call) int32 {
	name := ""
	if c.Count() >= 2 {
		name = strings.ToLower(c.String(2))
	}
	n.s.listeners[name] = append(n.s.listeners[name], c.Func(1))
	return 1
}
