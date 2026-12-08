package vm

import "testing"

func TestFrame_StartsAtTheFunctionsFirstInstruction(t *testing.T) {
	if f := newFrame(0x40); f.function != 0x40 || f.instruction != 0x40 {
		t.Errorf("frame = %+v, want function and instruction at 0x40", f)
	}
}
