package commands

import (
	"encoding/json"
	"testing"
)

func TestEventFileCoverage_WritesTheCountsByLineNumber(t *testing.T) {
	coverage := newEventFileCoverage("/plugin.sp", map[int]uint64{12: 0, 3: 2})

	data, err := json.Marshal(coverage)

	if err != nil || string(data) != `{"path":"/plugin.sp","lines":{"12":0,"3":2}}` {
		t.Errorf("Marshal() = %s, %v; want the counts keyed by line", data, err)
	}
}
