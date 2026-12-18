package commands

import (
	"encoding/json"
	"testing"
)

func TestEventFrame_LeavesOutTheLineWhenThePluginHasNoDebugInfo(t *testing.T) {
	frame := newEventFrame("Helper", "", 0)

	data, err := json.Marshal(frame)

	if err != nil || string(data) != `{"function":"Helper"}` {
		t.Errorf("Marshal() = %s, %v; want only the function", data, err)
	}
}
