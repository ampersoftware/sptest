package commands

import (
	"errors"
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/internal/console"
)

func TestNewFetchCommand_ShowsWhereTheToolchainIs(t *testing.T) {
	output, err := call(t, NewFetchCommand(), "1.12")

	if err != nil {
		t.Fatalf("Call() = %v", err)
	}
	for _, want := range []string{"Fetching SourceMod 1.12", "DONE", "Build", "Compiler", "Includes"} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
}

func TestNewFetchCommand_FailsForAnUnknownVersion(t *testing.T) {
	output, err := call(t, NewFetchCommand(), "0.1")

	if !errors.Is(err, console.ErrFailure) || !strings.Contains(output, "FAIL") {
		t.Errorf("Call() = %v, output = %q; want a failure", err, output)
	}
}
