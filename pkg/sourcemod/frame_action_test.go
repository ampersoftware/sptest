package sourcemod

import "testing"

func TestFrameAction_HoldsTheCallbackAndItsData(t *testing.T) {
	action := newFrameAction(7, 42)

	if action.callback != 7 || action.data != 42 {
		t.Errorf("newFrameAction() = %+v, want callback 7 with data 42", action)
	}
}
