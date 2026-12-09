package sourcemod

import "testing"

func TestDynamicHookParams_HoldsTypesAndValues(t *testing.T) {
	loadServer(t, ``)

	params := newDynamicHookParams([]string{"int"}, []any{int32(3)})

	if len(params.types) != 1 || params.values[0] != int32(3) {
		t.Errorf("newDynamicHookParams() = %+v", params)
	}
}
