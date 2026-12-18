package commands

import (
	"encoding/json"
	"testing"
)

func TestEventDiagnostic_WritesWhereAndWhatTheCompilerReported(t *testing.T) {
	diagnostic := newEventDiagnostic("/p.sp", 3, "warning", "204", "symbol is assigned a value that is never used")

	data, err := json.Marshal(diagnostic)

	want := `{"file":"/p.sp","line":3,"severity":"warning","code":"204","message":"symbol is assigned a value that is never used"}`
	if err != nil || string(data) != want {
		t.Errorf("Marshal() = %s, %v; want %s", data, err, want)
	}
}
