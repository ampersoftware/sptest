package commands

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/internal/console"
)

// call runs cmd with args, writing to a buffer, and returns what it wrote.
func call(t *testing.T, cmd console.Command, args ...string) (string, error) {
	t.Helper()
	var output bytes.Buffer
	cmd.SetOutput(&output)
	err := cmd.Call(t.Context(), args...)
	return output.String(), err
}

// decodeEvents reads the testEvents `sptest test --json` wrote, one per line.
func decodeEvents(t *testing.T, output string) []testEvent {
	t.Helper()
	var events []testEvent
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		var event testEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("line %q is not JSON: %v", line, err)
		}
		events = append(events, event)
	}
	return events
}
