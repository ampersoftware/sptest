package commands

import (
	"path/filepath"

	"github.com/ampersoftware/sptest/internal/console"
	"github.com/ampersoftware/sptest/pkg/sptest"
)

// NewIncludeCommand returns `sptest include`, which writes sptest.inc and the
// extension fakes into a directory so editors can resolve #include <sptest>.
func NewIncludeCommand() console.Command {
	return console.NewCommand("include", func(c console.Command, args []string) error {
		dir := filepath.Join("scripting", "include")
		if len(args) > 0 {
			dir = args[0]
		}
		if err := sptest.WriteInclude(dir); err != nil {
			c.Components().Error(err.Error())
			return console.ErrFailure
		}
		c.Components().Info("Wrote " + filepath.Join(dir, "sptest.inc") + " and the fakes in " + filepath.Join(dir, "sptest") + ".")
		return nil
	}).
		SetUsage("[dir]").
		SetDescription("Write sptest.inc and the extension fakes into a directory (default scripting/include) for editor support.").
		SetArguments(console.MaximumArgs(1))
}
