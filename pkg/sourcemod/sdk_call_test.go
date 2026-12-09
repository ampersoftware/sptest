package sourcemod

import "testing"

func TestSDKCall_StartsUnresolved(t *testing.T) {
	loadServer(t, ``)

	call := newSDKCall(2)

	if call.callType != 2 || call.resolved || call.name != "" || len(call.params) != 0 || call.returnType != sdkReturnNone {
		t.Errorf("newSDKCall() = %+v", call)
	}
}
