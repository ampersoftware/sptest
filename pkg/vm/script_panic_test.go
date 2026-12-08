package vm

import "testing"

func TestScriptPanic_CarriesItsMessage(t *testing.T) {
	if sp := newScriptPanic("stack overflow"); sp.message != "stack overflow" {
		t.Errorf("message = %q", sp.message)
	}
}
