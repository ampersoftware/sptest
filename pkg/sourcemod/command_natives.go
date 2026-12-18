package sourcemod

import (
	"maps"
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
		"RegAdminCmd":                     n.regAdminCmd,
		"RegConsoleCmd":                   n.regConsoleCmd,
		"RegServerCmd":                    n.regConsoleCmd,
		"AddCommandListener":              n.addCommandListener,
		"RemoveCommandListener":           n.removeCommandListener,
		"GetCmdArgs":                      n.getCmdArgs,
		"GetCmdArg":                       n.getCmdArg,
		"GetCmdArgString":                 n.getCmdArgString,
		"ReplyToCommand":                  n.replyToCommand,
		"GetCmdReplySource":               n.getCmdReplySource,
		"SetCmdReplySource":               n.setCmdReplySource,
		"ServerCommand":                   n.serverCommand,
		"InsertServerCommand":             n.insertServerCommand,
		"ServerExecute":                   n.serverExecute,
		"ServerCommandEx":                 n.serverCommandEx,
		"GetCommandFlags":                 n.getCommandFlags,
		"SetCommandFlags":                 n.setCommandFlags,
		"FindFirstConCommand":             n.findFirstConCommand,
		"FindNextConCommand":              n.findNextConCommand,
		"GetCommandIterator":              n.getCommandIterator,
		"ReadCommandIterator":             n.readCommandIterator,
		"CommandIterator.CommandIterator": n.getCommandIterator,
		"CommandIterator.Next":            n.iteratorNext,
		"CommandIterator.GetName":         n.iteratorName,
		"CommandIterator.GetDescription":  n.iteratorDescription,
		"CommandIterator.Plugin.get":      n.iteratorPlugin,
		"CommandIterator.Flags.get":       n.iteratorAdminFlags,
		"CommandIterator.AdminFlags.get":  n.iteratorAdminFlags,
		"CommandIterator.ConVarFlags.get": n.iteratorConVarFlags,
		"IsChatTrigger":                   n.isChatTrigger,
		"GetPublicChatTriggers":           n.getPublicChatTriggers,
		"GetSilentChatTriggers":           n.getSilentChatTriggers,
		"AddServerTag":                    n.serverTag,
		"RemoveServerTag":                 n.serverTag,
		"FakeClientCommandKeyValues":      n.fakeClientCommandKeyValues,
	}
}

// RegAdminCmd(const char[] cmd, ConCmd callback, int adminflags, const char[] description="", const char[] group="", int flags=0)
func (n *commandNatives) regAdminCmd(c vm.Call) int32 {
	description, flags := "", int32(0)
	if c.Count() >= 4 {
		description = c.String(4)
	}
	if c.Count() >= 6 {
		flags = c.Arg(6)
	}
	name := c.String(1)
	n.s.commands[strings.ToLower(name)] = newCommand(name, c.Func(2), description, c.Arg(3), flags)
	return 0
}

// RegConsoleCmd / RegServerCmd(const char[] cmd, ConCmd callback, const char[] description="", int flags=0)
func (n *commandNatives) regConsoleCmd(c vm.Call) int32 {
	description, flags := "", int32(0)
	if c.Count() >= 3 {
		description = c.String(3)
	}
	if c.Count() >= 4 {
		flags = c.Arg(4)
	}
	name := c.String(1)
	n.s.commands[strings.ToLower(name)] = newCommand(name, c.Func(2), description, 0, flags)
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

// ServerCommandEx(char[] buffer, int maxlen, const char[] format, any ...)
// runs the queued commands and then the command straight away, capturing
// the console output the command printed.
func (n *commandNatives) serverCommandEx(c vm.Call) int32 {
	line := n.s.formatter.format(c, 3)
	n.s.executeQueued()
	start := len(n.s.output)
	for statement := range strings.SplitSeq(line, ";") {
		n.s.runCommand(0, statement)
	}
	var captured strings.Builder
	for _, printed := range n.s.output[start:] {
		captured.WriteString(printed + "\n")
	}
	n.s.executeQueued()
	c.SetString(1, c.Arg(2), captured.String())
	return 1
}

// commandFlags returns a pointer to the FCVAR flags of the command or convar
// called name, or nil.
func (n *commandNatives) commandFlags(name string) *int32 {
	key := strings.ToLower(name)
	if cmd, ok := n.s.commands[key]; ok {
		return &cmd.flags
	}
	if cv, ok := n.s.conVars[key]; ok {
		return &cv.flags
	}
	return nil
}

// GetCommandFlags(const char[] name) returns -1 for an unknown command.
func (n *commandNatives) getCommandFlags(c vm.Call) int32 {
	if flags := n.commandFlags(c.String(1)); flags != nil {
		return *flags
	}
	return -1
}

// SetCommandFlags(const char[] name, int flags)
func (n *commandNatives) setCommandFlags(c vm.Call) int32 {
	flags := n.commandFlags(c.String(1))
	if flags == nil {
		return 0
	}
	*flags = c.Arg(2)
	return 1
}

// iterator returns the command iterator behind handle argument i.
func (n *commandNatives) iterator(c vm.Call, i int) *commandIterator {
	it, ok := n.s.handles.get(c, i).(*commandIterator)
	if !ok {
		c.Throw("Invalid CommandIterator Handle %x", c.Arg(i))
	}
	return it
}

// describeConCommand writes the command or convar called key to the name,
// isCommand, flags and description arguments starting at argument first.
func (n *commandNatives) describeConCommand(c vm.Call, key string, first int) {
	name, description, flags := "", "", int32(0)
	cmd, isCommand := n.s.commands[key]
	if isCommand {
		name, description, flags = cmd.name, cmd.description, cmd.flags
	} else if cv := n.s.conVars[key]; cv != nil {
		name, description, flags = cv.name, cv.description, cv.flags
	}
	c.SetString(first, c.Arg(first+1), name)
	c.SetRef(first+2, vm.Bool(isCommand))
	if c.Count() >= first+3 {
		c.SetRef(first+3, flags)
	}
	if c.Count() >= first+5 {
		c.SetString(first+4, c.Arg(first+5), description)
	}
}

// FindFirstConCommand(char[] buffer, int max_size, bool &isCommand, int &flags=0, char[] description="", int descrmax_size=0)
// starts a search of every command and convar, in name order.
func (n *commandNatives) findFirstConCommand(c vm.Call) int32 {
	names := slices.Concat(slices.Collect(maps.Keys(n.s.commands)), slices.Collect(maps.Keys(n.s.conVars)))
	slices.Sort(names)
	it := newCommandIterator(names)
	key, ok := it.next()
	if !ok {
		return 0
	}
	n.describeConCommand(c, key, 1)
	return n.s.handles.alloc(it)
}

// FindNextConCommand(Handle search, char[] buffer, int max_size, bool &isCommand, int &flags=0, char[] description="", int descrmax_size=0)
func (n *commandNatives) findNextConCommand(c vm.Call) int32 {
	key, ok := n.iterator(c, 1).next()
	if !ok {
		return 0
	}
	n.describeConCommand(c, key, 2)
	return 1
}

// GetCommandIterator() and CommandIterator() iterate the plugin's commands, in name order.
func (n *commandNatives) getCommandIterator(c vm.Call) int32 {
	return n.s.handles.alloc(newCommandIterator(slices.Sorted(maps.Keys(n.s.commands))))
}

// ReadCommandIterator(Handle iter, char[] name, int nameLen, int &eflags=0, char[] desc="", int descLen=0)
func (n *commandNatives) readCommandIterator(c vm.Call) int32 {
	key, ok := n.iterator(c, 1).next()
	if !ok {
		return 0
	}
	cmd := n.s.commands[key]
	c.SetString(2, c.Arg(3), cmd.name)
	if c.Count() >= 4 {
		c.SetRef(4, cmd.adminFlags)
	}
	if c.Count() >= 6 {
		c.SetString(5, c.Arg(6), cmd.description)
	}
	return 1
}

// Next()
func (n *commandNatives) iteratorNext(c vm.Call) int32 {
	_, ok := n.iterator(c, 1).next()
	return vm.Bool(ok)
}

// current returns the command a CommandIterator is on, raising SourceMod's
// error before the first and past the last.
func (n *commandNatives) current(c vm.Call) *command {
	key, ok := n.iterator(c, 1).current()
	if !ok {
		c.Throw("Invalid CommandIterator position")
	}
	return n.s.commands[key]
}

// GetName(char[] buffer, int maxlen)
func (n *commandNatives) iteratorName(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.current(c).name)
	return 0
}

// GetDescription(char[] buffer, int maxlen)
func (n *commandNatives) iteratorDescription(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.current(c).description)
	return 0
}

// Plugin.get: every command belongs to the plugin.
func (n *commandNatives) iteratorPlugin(c vm.Call) int32 {
	n.current(c)
	return n.s.self
}

// AdminFlags.get and Flags.get
func (n *commandNatives) iteratorAdminFlags(c vm.Call) int32 { return n.current(c).adminFlags }

// ConVarFlags.get
func (n *commandNatives) iteratorConVarFlags(c vm.Call) int32 { return n.current(c).flags }

// IsChatTrigger() reports whether the chat message being handled runs a command.
func (n *commandNatives) isChatTrigger(c vm.Call) int32 { return vm.Bool(n.s.chatTrigger) }

// GetPublicChatTriggers(char[] buffer, int maxlength)
func (n *commandNatives) getPublicChatTriggers(c vm.Call) int32 {
	return c.SetString(1, c.Arg(2), publicChatTrigger)
}

// GetSilentChatTriggers(char[] buffer, int maxlength)
func (n *commandNatives) getSilentChatTriggers(c vm.Call) int32 {
	return c.SetString(1, c.Arg(2), silentChatTrigger)
}

// AddServerTag and RemoveServerTag(const char[] tag) do nothing, as in SourceMod 1.12.
func (n *commandNatives) serverTag(c vm.Call) int32 { return 0 }

// FakeClientCommandKeyValues(int client, KeyValues kv) hands the game a
// KeyValues command as if the client sent it, which every game the server
// runs supports; the call is recorded with the command's name, the KeyValues
// root section.
func (n *commandNatives) fakeClientCommandKeyValues(c vm.Call) int32 {
	cl := newClientNatives(n.s).inGame(c, 1)
	kv := newKeyValuesNatives(n.s).kvArg(c, 2)
	n.s.record("FakeClientCommandKeyValues", cl.index, kv.root.Key)
	return 0
}
