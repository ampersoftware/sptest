package sourcemod

// sdkReturnNone marks an SDK call without PrepSDKCall_SetReturnInfo.
const sdkReturnNone int32 = -1

func newSDKCall(callType int32) *sdkCall {
	return &sdkCall{callType: callType, returnType: sdkReturnNone}
}

// sdkCall is an SDK call prepared with StartPrepSDKCall.
type sdkCall struct {
	callType   int32  // SDKCallType
	name       string // gamedata entry it was set from
	resolved   bool   // the gamedata entry was found
	params     []int32
	returnType int32 // SDKType, or sdkReturnNone
}
