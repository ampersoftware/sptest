package vm

import "testing"

func TestRuntimeError_ErrorListsTheStackWithKnownLines(t *testing.T) {
	err := newRuntimeError("boom", []StackFrame{
		newStackFrame("Inner", "plugin.sp", 12),
		newStackFrame("Outer", "", 0),
	})

	want := "boom\n    at Inner (plugin.sp:12)\n    at Outer"
	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
}
