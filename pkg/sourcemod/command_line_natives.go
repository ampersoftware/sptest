package sourcemod

import (
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newCommandLineNatives(s *server) *commandLineNatives {
	return &commandLineNatives{s: s}
}

// commandLineNatives implements commandline.inc over the server's command
// line (SetCommandLine). A parameter's value is the argument after it, unless
// that starts another parameter with - or +.
type commandLineNatives struct {
	s *server
}

func (n *commandLineNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GetCommandLine":           n.getCommandLine,
		"GetCommandLineParam":      n.getCommandLineParam,
		"GetCommandLineParamInt":   n.getCommandLineParamInt,
		"GetCommandLineParamFloat": n.getCommandLineParamFloat,
		"FindCommandLineParam":     n.findCommandLineParam,
	}
}

// param returns the value of command line parameter name (case-insensitive),
// and whether the parameter is there.
func (n *commandLineNatives) param(name string) (string, bool) {
	args := n.s.splitCommand(n.s.commandLine)
	for i, arg := range args {
		if !strings.EqualFold(arg, name) {
			continue
		}
		if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && !strings.HasPrefix(args[i+1], "+") {
			return args[i+1], true
		}
		return "", true
	}
	return "", false
}

// GetCommandLine(char[] commandLine, int maxlen)
func (n *commandLineNatives) getCommandLine(c vm.Call) int32 {
	c.SetString(1, c.Arg(2), n.s.commandLine)
	return 1
}

// GetCommandLineParam(const char[] param, char[] value, int maxlen, const char[] defValue="")
func (n *commandLineNatives) getCommandLineParam(c vm.Call) int32 {
	value, ok := n.param(c.String(1))
	if !ok && c.Count() >= 4 {
		value = c.String(4)
	}
	c.SetString(2, c.Arg(3), value)
	return 0
}

// GetCommandLineParamInt(const char[] param, int defValue=0)
func (n *commandLineNatives) getCommandLineParamInt(c vm.Call) int32 {
	if value, ok := n.param(c.String(1)); ok {
		return n.s.formatter.atoi(value)
	}
	if c.Count() >= 2 {
		return c.Arg(2)
	}
	return 0
}

// GetCommandLineParamFloat(const char[] param, float defValue=0.0)
func (n *commandLineNatives) getCommandLineParamFloat(c vm.Call) int32 {
	if value, ok := n.param(c.String(1)); ok {
		return vm.Float(n.s.formatter.atof(value))
	}
	if c.Count() >= 2 {
		return c.Arg(2)
	}
	return 0
}

// FindCommandLineParam(const char[] param)
func (n *commandLineNatives) findCommandLineParam(c vm.Call) int32 {
	_, ok := n.param(c.String(1))
	return vm.Bool(ok)
}
