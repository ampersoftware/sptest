package console

import (
	"context"
	"errors"
	"image/color"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
)

var _ Command = (*command)(nil)

func newCommand(components Components, output io.Writer) *command {
	c := &command{cobra: &cobra.Command{SilenceUsage: true, Args: cobra.ArbitraryArgs}, components: components}
	c.SetOutput(output)
	return c
}

// command is a cobra command with components to write through.
type command struct {
	cobra      *cobra.Command
	components Components
	name       string
	usage      string
}

// Call runs the command with args, rendering errors other than ErrFailure through fang.
func (c *command) Call(ctx context.Context, args ...string) error {
	cmd := c.CobraCommand()
	cmd.SetArgs(args)
	defer cmd.SetArgs(nil)

	return fang.Execute(
		ctx,
		cmd,
		fang.WithoutVersion(),
		fang.WithColorSchemeFunc(c.colorScheme),
		fang.WithErrorHandler(func(w io.Writer, styles fang.Styles, err error) {
			if !errors.Is(err, ErrFailure) {
				fang.DefaultErrorHandler(w, styles, err)
			}
		}),
	)
}

// colorScheme styles fang's help and errors in SourceMod's blue and yellow.
func (c *command) colorScheme(lightDark lipgloss.LightDarkFunc) fang.ColorScheme {
	base := lightDark(lipgloss.Color("#1a1a1a"), lipgloss.Color("#d4d4d4"))
	blue := lightDark(sourceModBlue, sourceModSky)
	yellow := lightDark(lipgloss.Color("#b38600"), sourceModYellow)
	return fang.ColorScheme{
		Base:           base,
		Title:          yellow,
		Description:    base,
		Codeblock:      lightDark(lipgloss.Color("#f1f5fb"), lipgloss.Color("#16243a")),
		Program:        blue,
		Command:        yellow,
		DimmedArgument: detailColor,
		Comment:        detailColor,
		Flag:           blue,
		FlagDefault:    detailColor,
		Argument:       base,
		QuotedString:   yellow,
		Help:           base,
		Dash:           detailColor,
		ErrorHeader:    [2]color.Color{fgColor, errorColor},
		ErrorDetails:   errorColor,
	}
}

func (c *command) Context() context.Context { return c.cobra.Context() }

func (c *command) Name() string { return c.name }

func (c *command) Description() string { return c.cobra.Short }

func (c *command) Output() io.Writer { return c.cobra.OutOrStdout() }

func (c *command) Components() Components { return c.components }

func (c *command) SetName(name string) Command {
	c.name = name
	c.updateUse()
	return c
}

func (c *command) SetUsage(usage string) Command {
	c.usage = usage
	c.updateUse()
	return c
}

// updateUse sets cobra's use line from the name and usage.
func (c *command) updateUse() {
	c.cobra.Use = strings.TrimSpace(c.name + " " + c.usage)
}

func (c *command) SetDescription(description string) Command {
	c.cobra.Short = description
	return c
}

func (c *command) SetHandler(handler HandlerFunc) Command {
	c.cobra.RunE = func(cmd *cobra.Command, args []string) error {
		return handler(c, args)
	}
	return c
}

func (c *command) SetArguments(validator Arguments) Command {
	c.cobra.Args = func(_ *cobra.Command, args []string) error {
		return validator(c, args)
	}
	return c
}

func (c *command) StringFlag(target *string, name, fallback, usage string) Command {
	c.cobra.Flags().StringVar(target, name, fallback, usage)
	return c
}

func (c *command) BoolFlagP(target *bool, name, shorthand string, fallback bool, usage string) Command {
	c.cobra.Flags().BoolVarP(target, name, shorthand, fallback, usage)
	return c
}

func (c *command) StringSliceFlag(target *[]string, name string, fallback []string, usage string) Command {
	c.cobra.Flags().StringSliceVar(target, name, fallback, usage)
	return c
}

func (c *command) AddCommand(cmds ...Command) Command {
	for _, cmd := range cmds {
		c.cobra.AddCommand(cmd.CobraCommand())
	}
	return c
}

func (c *command) SetOutput(writer io.Writer) Command {
	c.components.SetOutput(writer)
	c.cobra.SetOut(writer)
	c.cobra.SetErr(writer)
	return c
}

func (c *command) SetComponents(components Components) Command {
	c.components = components
	return c
}

func (c *command) CobraCommand() *cobra.Command { return c.cobra }
