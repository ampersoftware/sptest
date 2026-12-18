package console

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestComponents_WriteBadgesAndDetails(t *testing.T) {
	call(t, NewCommand("noop", func(Command, []string) error { return nil }))
	var output bytes.Buffer
	c := newComponents(&output)

	c.Info("info message")
	c.Success("success message")
	c.Warn("warn message")
	c.Error("error message")
	c.Detail("Compiler", "spcomp")
	c.Pass("Test_A", "1ms")
	c.Fail("Test_B", "2ms")
	c.Caution("Test_C", "3ms")
	c.Line("first\nsecond\n")

	text := output.String()
	for _, want := range []string{
		"INFO  info message", "PASS  success message", "WARN  warn message", "FAIL  error message",
		"Compiler ...", "spcomp", "Test_A ...", "Test_B ...", "Test_C ...", "  first\n  second\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("output = %q, want %q", text, want)
		}
	}
	if line, _, _ := strings.Cut(strings.TrimSpace(text[strings.Index(text, "Compiler"):]), "\n"); len(line) != maxWidth-2 {
		t.Errorf("detail line is %d wide, want %d", len(line), maxWidth-2)
	}
}

func TestComponents_TaskReportsTheOutcome(t *testing.T) {
	call(t, NewCommand("noop", func(Command, []string) error { return nil }))
	var output bytes.Buffer
	c := newComponents(&output)
	failure := errors.New("broken")

	done := c.Task(t.Context(), "Working", func(context.Context) error { return nil })
	failed := c.Task(t.Context(), "Breaking", func(context.Context) error { return failure })

	if done != nil || !errors.Is(failed, failure) {
		t.Errorf("Task() = %v, %v; want nil and the callback's error", done, failed)
	}
	if text := output.String(); !strings.Contains(text, "DONE") || !strings.Contains(text, "FAIL") {
		t.Errorf("output = %q, want DONE and FAIL", text)
	}
}

func TestComponents_MultiSelectReturnsTheSelectionOffATerminal(t *testing.T) {
	var output bytes.Buffer
	c := newComponents(&output)

	picked, err := c.MultiSelect(t.Context(), "Fakes", []string{"a", "b", "c"}, []string{"b"})

	if err != nil || len(picked) != 1 || picked[0] != "b" || output.Len() != 0 {
		t.Errorf("MultiSelect() = %q, %v, output %q; want [b] without asking", picked, err, output.String())
	}
}

func TestComponents_PromptThemeUsesSourceModColors(t *testing.T) {
	styles := newComponents(nil).promptTheme(true)

	if styles.Focused.Title.GetForeground() != sourceModYellow || styles.Focused.Base.GetBorderLeftForeground() != sourceModSky {
		t.Errorf("prompt theme title %v, border %v; want SourceMod yellow and blue", styles.Focused.Title.GetForeground(), styles.Focused.Base.GetBorderLeftForeground())
	}
}
