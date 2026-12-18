package commands

import (
	"bytes"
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
