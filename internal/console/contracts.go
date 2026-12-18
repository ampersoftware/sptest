// Package console builds the sptest command line on cobra and fang, with
// Laravel-style output components, after nodex-agent's console package.
package console

import (
	"context"
	"io"

	"github.com/spf13/cobra"
)

// Arguments validates the positional arguments c is run with, failing the run when they do not fit.
type Arguments func(c Command, args []string) error

// HandlerFunc runs a command with the positional arguments it was given.
type HandlerFunc func(c Command, args []string) error

// Command is a console command: what it reads and writes while it runs, and the setters that build it.
type Command interface {
	// Call runs the command with args as its arguments.
	Call(ctx context.Context, args ...string) error

	// Context returns the context of the current run.
	Context() context.Context
	// Name returns the name the command is called by.
	Name() string
	// Description returns the one-line description shown in the help.
	Description() string
	// Output returns where the command writes its output.
	Output() io.Writer
	// Components returns the components the command writes its output through.
	Components() Components

	// SetName sets the name the command is called by.
	SetName(name string) Command
	// SetUsage sets the arguments shown after the name in the help, such as "<file.sp>...".
	SetUsage(usage string) Command
	// SetDescription sets the one-line description shown in the help.
	SetDescription(description string) Command
	// SetHandler makes every later run call handler.
	SetHandler(handler HandlerFunc) Command
	// SetArguments makes every later run validate its positional arguments with validator before the handler.
	SetArguments(validator Arguments) Command
	// StringFlag binds the --name flag into target, holding fallback until it is given.
	StringFlag(target *string, name, fallback, usage string) Command
	// BoolFlagP binds a bool flag with a shorthand to target.
	BoolFlagP(target *bool, name, shorthand string, fallback bool, usage string) Command
	// StringSliceFlag binds the repeatable --name flag into target, holding fallback until it is given.
	StringSliceFlag(target *[]string, name string, fallback []string, usage string) Command
	// AddCommand adds cmds as subcommands.
	AddCommand(cmds ...Command) Command
	// SetOutput makes later runs write their output to writer.
	SetOutput(writer io.Writer) Command
	// SetComponents makes the command write its output through components.
	SetComponents(components Components) Command
	// CobraCommand returns the underlying cobra command.
	CobraCommand() *cobra.Command
}

// Components writes output on the terminal, the way Laravel's console components do.
type Components interface {
	// Info tells the operator what happened.
	Info(message string)
	// Success tells the operator that what they asked for is done.
	Success(message string)
	// Warn tells the operator about something that did not go as asked.
	Warn(message string)
	// Error tells the operator what went wrong.
	Error(message string)
	// Detail writes label and value on one line, joined by a run of dots.
	Detail(label, value string)
	// Pass writes label and value like Detail, with value marked as a success.
	Pass(label, value string)
	// Fail writes label and value like Detail, with value marked as a failure.
	Fail(label, value string)
	// Caution writes label and value like Detail, with value marked as a warning.
	Caution(label, value string)
	// Line writes text as it is, indented to line up with the other components.
	Line(text string)
	// Task runs callback while showing it is busy, then writes title with whether it succeeded.
	Task(ctx context.Context, title string, callback func(ctx context.Context) error) error
	// MultiSelect asks the operator to pick any of options, with selected
	// picked to begin with, and returns what they picked in the order of
	// options. Off a terminal it returns selected without asking.
	MultiSelect(ctx context.Context, title string, options, selected []string) ([]string, error)

	// SetOutput sets where components write to.
	SetOutput(writer io.Writer)
}
