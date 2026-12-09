package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

// maxForwardParams is the most parameters a call can push, as in SourceMod.
const maxForwardParams = 32

func newForwardCall(fwd *forward, fn vm.FuncID) *forwardCall {
	return &forwardCall{fwd: fwd, fn: fn}
}

// forwardCall is a call being built with Call_StartForward or
// Call_StartFunction and the Call_Push natives, until Call_Finish runs it.
// Arguments are passed to the function as plugin.Invoke takes them; a
// by-reference argument is the address of the caller's variable, which the
// function then reads and writes directly, since both share one plugin.
type forwardCall struct {
	fwd  *forward // nil for a call to a single function
	fn   vm.FuncID
	args []any
}
