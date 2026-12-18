package console

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

const (
	// maxWidth is the widest a line drawn across the terminal gets.
	maxWidth = 80
	// spinnerInterval is how long each spinner frame shows.
	spinnerInterval = time.Second / 12
	// promptRows is how many options a prompt shows at once; more scroll.
	promptRows = 10
)

var (
	// SourceMod's colors: the blue and the yellow of its logo.
	sourceModBlue   = lipgloss.Color("#1f5fa8")
	sourceModSky    = lipgloss.Color("#4a90e2") // the blue, light enough to read as text on a dark terminal
	sourceModYellow = lipgloss.Color("#f5b700")

	fgColor      = lipgloss.Color("#ffffff")
	darkFgColor  = lipgloss.Color("#1a1a1a")
	infoColor    = sourceModBlue
	warnColor    = sourceModYellow
	errorColor   = lipgloss.Color("#dc2626")
	successColor = lipgloss.Color("#16a34a")
	detailColor  = lipgloss.Color("#737373")

	badgeStyle        = lipgloss.NewStyle().Bold(true).Padding(0, 1).Foreground(fgColor)
	infoBadgeStyle    = badgeStyle.Background(infoColor)
	successBadgeStyle = badgeStyle.Background(successColor)
	warnBadgeStyle    = badgeStyle.Background(warnColor).Foreground(darkFgColor)
	errorBadgeStyle   = badgeStyle.Background(errorColor)
	detailDotsStyle   = lipgloss.NewStyle().Foreground(detailColor)
	detailValueStyle  = lipgloss.NewStyle().Bold(true)
	passStyle         = detailValueStyle.Foreground(successColor)
	failStyle         = detailValueStyle.Foreground(errorColor)
	cautionStyle      = detailValueStyle.Foreground(warnColor)
	spinnerStyle      = lipgloss.NewStyle().Foreground(sourceModYellow)
	spinnerFrames     = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
)

var _ Components = (*components)(nil)

func newComponents(output io.Writer) *components {
	return &components{output: output}
}

// components writes Laravel-style output: badges for messages, dotted lines for details.
type components struct {
	output io.Writer
}

func (c *components) Info(message string) { c.badge(infoBadgeStyle, "INFO", message) }

func (c *components) Success(message string) { c.badge(successBadgeStyle, "PASS", message) }

func (c *components) Warn(message string) { c.badge(warnBadgeStyle, "WARN", message) }

func (c *components) Error(message string) { c.badge(errorBadgeStyle, "FAIL", message) }

func (c *components) Detail(label, value string) { c.detail(label, value, detailValueStyle) }

func (c *components) Pass(label, value string) { c.detail(label, value, passStyle) }

func (c *components) Fail(label, value string) { c.detail(label, value, failStyle) }

func (c *components) Caution(label, value string) { c.detail(label, value, cautionStyle) }

func (c *components) Line(text string) {
	for line := range strings.SplitSeq(strings.TrimRight(text, "\n"), "\n") {
		_, _ = fmt.Fprintf(c.output, "  %s\n", line)
	}
}

// Task runs callback with a spinner beside title on a terminal, then writes title with DONE or FAIL.
func (c *components) Task(ctx context.Context, title string, callback func(ctx context.Context) error) error {
	if err := c.spin(ctx, title, callback); err != nil {
		c.detail(title, "FAIL", failStyle)
		return err
	}
	c.detail(title, "DONE", passStyle)
	return nil
}

// MultiSelect shows a checklist of options on a terminal, with selected ticked.
func (c *components) MultiSelect(ctx context.Context, title string, options, selected []string) ([]string, error) {
	if !c.isTerminal() || !term.IsTerminal(os.Stdin.Fd()) {
		return selected, nil
	}
	choices := make([]huh.Option[string], 0, len(options))
	for _, option := range options {
		choices = append(choices, huh.NewOption(option, option).Selected(slices.Contains(selected, option)))
	}
	var picked []string
	field := huh.NewMultiSelect[string]().
		Title(title).
		Options(choices...).
		Value(&picked).
		Height(promptRows + lipgloss.Height(title)) // the height counts the title row too
	err := huh.NewForm(huh.NewGroup(field)).
		WithTheme(huh.ThemeFunc(c.promptTheme)).
		WithOutput(c.output).
		WithShowHelp(true).
		RunWithContext(ctx)
	if err != nil {
		return nil, err
	}
	return picked, nil
}

func (c *components) SetOutput(writer io.Writer) { c.output = writer }

// promptTheme styles prompts in SourceMod's blue and yellow.
func (c *components) promptTheme(isDark bool) *huh.Styles {
	t := huh.ThemeBase(isDark)
	lightDark := lipgloss.LightDark(isDark)
	blue := lightDark(sourceModBlue, sourceModSky)
	yellow := lightDark(lipgloss.Color("#b38600"), sourceModYellow)

	t.Focused.Base = t.Focused.Base.BorderForeground(blue)
	t.Focused.Card = t.Focused.Base
	t.Focused.Title = t.Focused.Title.Foreground(yellow).Bold(true)
	t.Focused.Description = t.Focused.Description.Foreground(detailColor)
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(yellow)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(yellow)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(blue)
	t.Focused.SelectedPrefix = lipgloss.NewStyle().Foreground(blue).SetString("[•] ")
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().Foreground(detailColor).SetString("[ ] ")
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(errorColor)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(errorColor)

	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.MultiSelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Help.ShortKey = t.Help.ShortKey.Foreground(yellow)
	t.Help.ShortDesc = t.Help.ShortDesc.Foreground(detailColor)
	return t
}

// badge writes message behind a badge naming its level.
func (c *components) badge(style lipgloss.Style, label, message string) {
	_, _ = lipgloss.Fprintf(c.output, "\n  %s %s\n\n", style.Render(label), message)
}

// detail writes label and value on one line, joined by a run of dots, with value in style.
func (c *components) detail(label, value string, style lipgloss.Style) {
	dots := max(c.terminalWidth()-lipgloss.Width(label)-lipgloss.Width(value)-4, 1)
	_, _ = lipgloss.Fprintf(c.output, "  %s %s %s\n", label, detailDotsStyle.Render(strings.Repeat(".", dots)), style.Render(value))
}

// spin runs callback, animating a spinner beside title until it returns when the output is a terminal.
func (c *components) spin(ctx context.Context, title string, callback func(ctx context.Context) error) error {
	if !c.isTerminal() {
		return callback(ctx)
	}
	done := make(chan error, 1)
	go func() { done <- callback(ctx) }()

	ticker := time.NewTicker(spinnerInterval)
	defer ticker.Stop()
	_, _ = fmt.Fprint(c.output, ansi.HideCursor)
	defer func() { _, _ = fmt.Fprint(c.output, "\r"+ansi.EraseEntireLine+ansi.ShowCursor) }()
	for frame := 0; ; frame++ {
		_, _ = lipgloss.Fprintf(c.output, "\r  %s %s", spinnerStyle.Render(spinnerFrames[frame%len(spinnerFrames)]), title)
		select {
		case err := <-done:
			return err
		case <-ticker.C:
		}
	}
}

// terminalWidth returns the terminal's width up to maxWidth, or maxWidth when the output is not a terminal.
func (c *components) terminalWidth() int {
	if file, ok := c.output.(*os.File); ok {
		if width, _, err := term.GetSize(file.Fd()); err == nil && width > 0 {
			return min(width, maxWidth)
		}
	}
	return maxWidth
}

// isTerminal reports whether the output is a terminal.
func (c *components) isTerminal() bool {
	file, ok := c.output.(*os.File)
	return ok && term.IsTerminal(file.Fd())
}
