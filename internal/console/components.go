package console

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

const (
	// maxWidth is the widest a line drawn across the terminal gets.
	maxWidth = 80
	// spinnerInterval is how long each spinner frame shows.
	spinnerInterval = time.Second / 12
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

func (c *components) SetOutput(writer io.Writer) { c.output = writer }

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
