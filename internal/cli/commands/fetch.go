package commands

import (
	"context"

	"github.com/ampersoftware/sptest/internal/console"
	"github.com/ampersoftware/sptest/internal/toolchain"
	"github.com/ampersoftware/sptest/pkg/sptest"
)

// NewFetchCommand returns `sptest fetch`, which downloads a SourceMod compiler
// and its includes into the cache ahead of time.
func NewFetchCommand() console.Command {
	return console.NewCommand("fetch", func(c console.Command, args []string) error {
		version := sptest.DefaultVersion
		if len(args) > 0 {
			version = args[0]
		}
		var tc toolchain.Toolchain
		err := c.Components().Task(c.Context(), "Fetching SourceMod "+version, func(context.Context) error {
			var fetchErr error
			tc, fetchErr = toolchain.Fetch(version)
			return fetchErr
		})
		if err != nil {
			c.Components().Error(err.Error())
			return console.ErrFailure
		}
		c.Components().Detail("Build", tc.Build())
		c.Components().Detail("Compiler", tc.CompilerPath())
		c.Components().Detail("Includes", tc.IncludeDir())
		return nil
	}).
		SetUsage("[version]").
		SetDescription("Download a SourceMod compiler and its includes into the cache.").
		SetArguments(console.MaximumArgs(1))
}
