// Package cli assembles the sptest command line.
package cli

import (
	"github.com/ampersoftware/sptest/internal/cli/commands"
	"github.com/ampersoftware/sptest/internal/console"
)

// NewApplication returns the sptest root command with every subcommand.
func NewApplication(version string) console.Command {
	return console.NewRootCommand("sptest", version).
		SetDescription("Test SourceMod plugins.").
		AddCommand(
			commands.NewTestCommand(),
			commands.NewFetchCommand(),
			commands.NewIncludeCommand(),
		)
}
