package console

import (
	"strings"
	"testing"
)

func TestRootCommand_PrintsTheVersion(t *testing.T) {
	output, err := call(t, NewRootCommand("sptest", "1.2.3"), "--version")

	if err != nil || !strings.Contains(output, "sptest version 1.2.3") {
		t.Errorf("Call(--version) = %v, %q; want the version", err, output)
	}
}

func TestRootCommand_PrintsDevWithoutAVersion(t *testing.T) {
	output, err := call(t, NewRootCommand("sptest", ""), "-v")

	if err != nil || !strings.Contains(output, "sptest version dev") {
		t.Errorf("Call(-v) = %v, %q; want version dev", err, output)
	}
}

func TestRootCommand_PrintsTheHelpByDefault(t *testing.T) {
	root := NewRootCommand("sptest", "1.0.0").
		SetDescription("Test plugins.").
		AddCommand(NewCommand("test", func(Command, []string) error { return nil }).SetDescription("Run tests."))

	output, err := call(t, root)

	if err != nil || !strings.Contains(output, "Run tests.") {
		t.Errorf("Call() = %v, %q; want the help listing test", err, output)
	}
}
