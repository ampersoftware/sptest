package vm

func newStackFrame(function, file string, line int) StackFrame {
	return StackFrame{Function: function, File: file, Line: line}
}

// StackFrame is one entry of a RuntimeError's call stack.
type StackFrame struct {
	Function string
	File     string
	// Line is the 1-based source line, or 0 when the plugin has no debug info for it.
	Line int
}
