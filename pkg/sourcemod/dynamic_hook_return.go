package sourcemod

func newDynamicHookReturn(returnType string) *dynamicHookReturn {
	return &dynamicHookReturn{returnType: returnType}
}

// dynamicHookReturn is the DHookReturn a detour callback receives.
type dynamicHookReturn struct {
	returnType string
	value      int32
	vector     [3]int32 // float cells, for a vector return
}
