package smx

import "testing"

func TestLineInfo_HoldsItsAddressAndLine(t *testing.T) {
	if l := newLineInfo(64, 7); l.address != 64 || l.line != 7 {
		t.Errorf("lineInfo = %+v", l)
	}
}
