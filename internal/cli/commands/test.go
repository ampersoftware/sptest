package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ampersoftware/sptest/pkg/console"
	"github.com/ampersoftware/sptest/pkg/sptest"
)

// NewTestCommand returns `sptest test`, which compiles SourcePawn test files
// and runs their Test_ functions.
func NewTestCommand() console.Command {
	var (
		version  string
		includes []string
		gameRoot string
		filter   string
	)
	return console.NewCommand("test", func(c console.Command, args []string) error {
		var opts []sptest.Option
		if version != "" {
			opts = append(opts, sptest.WithVersion(version))
		}
		if len(includes) > 0 {
			opts = append(opts, sptest.WithIncludeURL(includes...))
		}
		if gameRoot != "" {
			opts = append(opts, sptest.WithGameRoot(gameRoot))
		}

		var failed []sptest.Result
		total := 0
		start := time.Now()
		for _, source := range args {
			var suite sptest.Suite
			err := c.Components().Task(c.Context(), "Compiling "+source, func(context.Context) error {
				var compileErr error
				suite, compileErr = sptest.Compile(source, opts...)
				return compileErr
			})
			if err != nil {
				c.Components().Error(err.Error())
				return console.ErrFailure
			}
			for _, name := range suite.Tests() {
				if filter != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(filter)) {
					continue
				}
				total++
				result := suite.Run(name)
				duration := result.Duration.Round(time.Millisecond).String()
				if result.Passed() {
					c.Components().Pass(name, duration)
					continue
				}
				c.Components().Fail(name, duration)
				failed = append(failed, result)
			}
		}

		for _, result := range failed {
			c.Components().Error(result.Name)
			c.Components().Line(result.Err.Error())
		}
		elapsed := time.Since(start).Round(time.Millisecond)
		switch {
		case total == 0:
			c.Components().Warn("No tests matched.")
		case len(failed) > 0:
			c.Components().Error(fmt.Sprintf("%d of %d tests failed (%s).", len(failed), total, elapsed))
			return console.ErrFailure
		default:
			c.Components().Success(fmt.Sprintf("%d tests passed (%s).", total, elapsed))
		}
		return nil
	}).
		SetUsage("<file.sp>...").
		SetDescription("Run the Test_ functions of SourcePawn test files.").
		SetArguments(console.MinimumArgs(1)).
		StringFlag(&version, "sm", "", "SourceMod version to compile with (default from sptest.json, else "+sptest.DefaultVersion+").").
		StringSliceFlag(&includes, "include", nil, "URL of a third-party .inc to download onto the include path (repeatable).").
		StringFlag(&gameRoot, "game-root", "", "Directory standing in for addons/sourcemod (gamedata/, configs/).").
		StringFlag(&filter, "filter", "", "Only run tests whose name contains this text.")
}
