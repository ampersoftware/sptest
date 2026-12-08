package smx

import "testing"

func TestFileInfo_HoldsItsAddressAndName(t *testing.T) {
	if f := newFileInfo(64, "plugin.sp"); f.address != 64 || f.name != "plugin.sp" {
		t.Errorf("fileInfo = %+v", f)
	}
}
