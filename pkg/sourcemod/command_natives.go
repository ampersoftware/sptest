package sourcemod

import (
	"slices"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newCommandNatives(s *server) *commandNatives {
	return &commandNatives{s: s}
}

// commandNatives implements console commands: registering them and command
// listeners, reading the arguments of the one running, replying to it and
// queueing server commands.
type commandNatives struct {
	s *server
}

func (n *commandNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"RegAdminCmd":           n.regAdminCmd,
		"RegConsoleCmd":         n.regConsoleCmd,
		"RegServerCmd":          n.regConsoleCmd,
		"AddCommandListener":    n.addCommandListener,
		"RemoveCommandListener": n.removeCommandListener,
		"GetCmdArgs":            n.getCmdArgs,
		"GetCmdArg":             n.getCmdArg,
		"GetCmdArgString":       n.getCmdArgString,
		"ReplyToCommand":        n.replyToCommand,
		"GetCmdReplySource":     n.getCmdReplySource,
		"SetCmdReplySource":     n.setCmdReplySource,
		"ServerCommand":         n.serverCommand,
		"InsertServerCommand":   n.insertServerCommand,
		"ServerExecute":         n.serverExecute,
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

// RemoveCommandListener(CommandListener callback, const char[] command="")
func (n *commandNatives) removeCommandListener(c vm.Call) int32 {
	name := ""
	if c.Count() >= 2 {
		name = strings.ToLower(c.String(2))
	}
	callback := c.Func(1)
	n.s.listeners[name] = slices.DeleteFunc(n.s.listeners[name], func(listener vm.FuncID) bool { return listener == callback })
	return 0
}

// GetCmdArgs() returns the number of arguments of the command running.
func (n *commandNatives) getCmdArgs(vm.Call) int32 {
	return int32(max(len(n.s.command)-1, 0))
}

// GetCmdArg(int argnum, char[] buffer, int maxlength): argument 0 is the command's name.
func (n *commandNatives) getCmdArg(c vm.Call) int32 {
	value := ""
	if index := c.Int(1); index >= 0 && index < len(n.s.command) {
		value = n.s.command[index]
	}
	return c.SetString(2, c.Arg(3), value)
}

// GetCmdArgString(char[] buffer, int maxlength) returns the arguments joined by spaces.
func (n *commandNatives) getCmdArgString(c vm.Call) int32 {
	value := ""
	if len(n.s.command) > 1 {
		value = strings.Join(n.s.command[1:], " ")
	}
	return c.SetString(1, c.Arg(2), value)
}

// ReplyToCommand(int client, const char[] format, any ...)
func (n *commandNatives) replyToCommand(c vm.Call) int32 {
	client := c.Int(1)
	if client != 0 && n.s.clients[client] == nil {
		c.Throw("client %d is not connected", client)
	}
	n.s.reply(client, n.s.formatter.format(c, 2))
	return 0
}

// GetCmdReplySource()
func (n *commandNatives) getCmdReplySource(vm.Call) int32 {
	return n.s.replySource
}

// SetCmdReplySource(ReplySource source) returns the previous source.
func (n *commandNatives) setCmdReplySource(c vm.Call) int32 {
	previous := n.s.replySource
	n.s.replySource = c.Arg(1)
	return previous
}

// ServerCommand(const char[] format, any ...) queues a command for the server
// to run at the start of the next frame.
func (n *commandNatives) serverCommand(c vm.Call) int32 {
	n.s.queued = append(n.s.queued, n.s.formatter.format(c, 1))
	return 0
}

// InsertServerCommand(const char[] format, any ...) queues a command ahead of the others.
func (n *commandNatives) insertServerCommand(c vm.Call) int32 {
	n.s.queued = append([]string{n.s.formatter.format(c, 1)}, n.s.queued...)
	return 0
}

// ServerExecute() runs the queued server commands now.
func (n *commandNatives) serverExecute(vm.Call) int32 {
	n.s.executeQueued()
	return 0
}
