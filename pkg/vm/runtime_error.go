package vm

import (
	"fmt"
	"strings"
)

func newRuntimeError(message string, stack []StackFrame) *RuntimeError {
	return &RuntimeError{Message: message, Stack: stack}
}

// RuntimeError is a script error with the call stack at the point it was
// raised, innermost frame first.
type RuntimeError struct {
	Message string
	Stack   []StackFrame
}

func (e *RuntimeError) Error() string {
	var b strings.Builder
	b.WriteString(e.Message)
	for _, frame := range e.Stack {
		b.WriteString("\n    at ")
		b.WriteString(frame.Function)
		if frame.Line > 0 {
			fmt.Fprintf(&b, " (%s:%d)", frame.File, frame.Line)
		}
	}
	return b.String()
}
