package console

import "testing"

func TestNewCommand_NamesTheCommandAndSetsTheHandler(t *testing.T) {
	ran := false
	cmd := NewCommand("build", func(Command, []string) error {
		ran = true
		return nil
	})

	if _, err := call(t, cmd); err != nil || !ran {
		t.Errorf("Call() = %v, ran = %t; want the handler run", err, ran)
	}
	if cmd.Name() != "build" {
		t.Errorf("Name() = %q, want build", cmd.Name())
	}
}

func TestNewRootCommand_AddsTheVersionFlag(t *testing.T) {
	root := NewRootCommand("sptest", "1.0.0")
	call(t, root, "--help")

	if root.CobraCommand().Flags().Lookup("version") == nil {
		t.Error("--version flag missing")
	}
}
