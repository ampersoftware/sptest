package console

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestRootCommand_PrintsTheVersion(t *testing.T) {
	output, err := call(t, NewRootCommand("sptest", "1.2.3"), "--version")

	if err != nil || !strings.Contains(output, "sptest version 1.2.3") {
		t.Errorf("Call(--version) = %v, %q; want the version", err, output)
	}
}

func TestRootCommand_PrefersTheStampedVersionOverTheModuleVersion(t *testing.T) {
	root := NewRootCommand("sptest", "1.2.3")
	root.(*rootCommand).buildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "v9.9.9"}}, true
	}

	output, err := call(t, root, "--version")

	if err != nil || !strings.Contains(output, "sptest version 1.2.3") {
		t.Errorf("Call(--version) = %v, %q; want version 1.2.3", err, output)
	}
}

func TestRootCommand_FallsBackToTheModuleVersionWithoutAStampedOne(t *testing.T) {
	root := NewRootCommand("sptest", "")
	root.(*rootCommand).buildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "v1.4.0"}}, true
	}

	output, err := call(t, root, "--version")

	if err != nil || !strings.Contains(output, "sptest version 1.4.0") {
		t.Errorf("Call(--version) = %v, %q; want version 1.4.0", err, output)
	}
}

func TestRootCommand_PrintsDevForADevelopmentBuild(t *testing.T) {
	root := NewRootCommand("sptest", "")
	root.(*rootCommand).buildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, true
	}

	output, err := call(t, root, "-v")

	if err != nil || !strings.Contains(output, "sptest version dev") {
		t.Errorf("Call(-v) = %v, %q; want version dev", err, output)
	}
}

func TestRootCommand_PrintsDevWithoutBuildInfo(t *testing.T) {
	root := NewRootCommand("sptest", "")
	root.(*rootCommand).buildInfo = func() (*debug.BuildInfo, bool) { return nil, false }

	output, err := call(t, root, "-v")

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
