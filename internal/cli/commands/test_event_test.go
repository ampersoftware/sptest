package commands

import (
	"encoding/json"
	"testing"
)

func TestTestEvent_LeavesOutTheFieldsItsActionDoesNotFill(t *testing.T) {
	event := newTestEvent("compile", "/tests/plugin_test.sp")

	data, err := json.Marshal(event)

	if err != nil || string(data) != `{"action":"compile","file":"/tests/plugin_test.sp"}` {
		t.Errorf("Marshal() = %s, %v; want only action and file", data, err)
	}
}
