package sourcemod

import "testing"

func TestDynamicHookReturn_StartsAtZero(t *testing.T) {
	loadServer(t, ``)

	ret := newDynamicHookReturn("bool")

	if ret.returnType != "bool" || ret.value != 0 {
		t.Errorf("newDynamicHookReturn() = %+v", ret)
	}
}
