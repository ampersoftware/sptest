package smx

import "testing"

func TestLineRange_HoldsItsFileLineAndAddresses(t *testing.T) {
	r := newLineRange("plugin.sp", 7, 64, 96)

	if r.File != "plugin.sp" || r.Line != 7 || r.Start != 64 || r.End != 96 {
		t.Errorf("newLineRange() = %+v", r)
	}
}
