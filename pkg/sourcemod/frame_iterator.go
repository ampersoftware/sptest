package sourcemod

import (
	"slices"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newFrameIterator(frames []vm.StackFrame) *frameIterator {
	return &frameIterator{frames: slices.Clone(frames)}
}

// frameIterator walks the call stack that created it, innermost function
// first: it starts on the function that called FrameIterator().
type frameIterator struct {
	frames  []vm.StackFrame
	current int
}

// next moves to the calling frame and reports whether there is one.
func (it *frameIterator) next() bool {
	if it.current+1 >= len(it.frames) {
		return false
	}
	it.current++
	return true
}

// frame returns the frame the iterator is on.
func (it *frameIterator) frame() vm.StackFrame {
	return it.frames[it.current]
}
