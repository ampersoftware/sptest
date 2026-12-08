package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewApplication_RegistersEveryCommand(t *testing.T) {
	app := NewApplication("1.0.0")
	var output bytes.Buffer
	app.SetOutput(&output)

	if err := app.Call(t.Context(), "--help"); err != nil {
		t.Fatalf("Call(--help) = %v", err)
	}

	for _, want := range []string{"test", "fetch", "include"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("help = %q, want %q listed", output.String(), want)
		}
	}
}
