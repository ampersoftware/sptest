package sourcemod

import (
	"testing"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func TestFrameIterator_WalksFromTheInnermostFrameOut(t *testing.T) {
	frames := []vm.StackFrame{{Function: "Inner"}, {Function: "Outer"}}
	it := newFrameIterator(frames)
	frames[0].Function = "changed"

	first := it.frame().Function
	moved := it.next()
	second := it.frame().Function

	if first != "Inner" || !moved || second != "Outer" || it.next() {
		t.Errorf("frames = %q then %q (moved %v), want Inner then Outer and no more", first, second, moved)
	}
}
