package sourcemod

func newSDKCall(callType int32) *sdkCall {
	return &sdkCall{callType: callType}
}

// sdkCall is an SDK call prepared with StartPrepSDKCall.
type sdkCall struct {
	callType int32  // SDKCallType
	name     string // gamedata entry it was set from
	resolved bool   // the gamedata entry was found
	params   []int32
}
