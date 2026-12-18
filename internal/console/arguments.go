package console

import "github.com/spf13/cobra"

// NoArgs rejects any positional argument.
func NoArgs(c Command, args []string) error {
	return cobra.NoArgs(c.CobraCommand(), args)
}

// MinimumArgs accepts n or more positional arguments.
func MinimumArgs(n int) Arguments {
	return func(c Command, args []string) error {
		return cobra.MinimumNArgs(n)(c.CobraCommand(), args)
	}
}

// MaximumArgs accepts n or fewer positional arguments.
func MaximumArgs(n int) Arguments {
	return func(c Command, args []string) error {
		return cobra.MaximumNArgs(n)(c.CobraCommand(), args)
	}
}
