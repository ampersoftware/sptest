package sourcemod

import "testing"

func TestForwardCall_StartsWithNoArguments(t *testing.T) {
	f := newForward("", execHook, nil)

	call := newForwardCall(f, 5)

	if call.fwd != f || call.fn != 5 || len(call.args) != 0 {
		t.Errorf("newForwardCall() = %+v, want the forward and function with no arguments", call)
	}
}
