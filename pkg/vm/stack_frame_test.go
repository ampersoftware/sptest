package vm

import "testing"

func TestStackFrame_HoldsTheFunctionAndItsLocation(t *testing.T) {
	frame := newStackFrame("OnPluginStart", "plugin.sp", 4)

	if frame.Function != "OnPluginStart" || frame.File != "plugin.sp" || frame.Line != 4 {
		t.Errorf("frame = %+v", frame)
	}
}
