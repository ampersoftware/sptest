package sourcemod

func newDynamicHookParams(types []string, values []any) *dynamicHookParams {
	return &dynamicHookParams{types: types, values: values}
}

// dynamicHookParams is the DHookParam a detour callback receives. Each value
// is an int32, a float32, a string or a [3]float32, by its type.
type dynamicHookParams struct {
	types  []string
	values []any
}
