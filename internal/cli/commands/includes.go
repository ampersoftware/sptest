package commands

import (
	"path/filepath"
	"strings"

	"github.com/ampersoftware/sptest/internal/console"
	"github.com/ampersoftware/sptest/pkg/sptest"
)

// NewIncludesCommand returns `sptest includes`, which writes sptest.inc and
// extension fakes into a directory so editors can resolve #include <sptest>
// and #include <sptest/...>.
//
// Given fake names, it writes those. Given none, it looks for the fakes the
// plugins in the current directory need (see sptest.DetectFakes) and, on a
// terminal, lets the operator add or drop some before writing them.
func NewIncludesCommand() console.Command {
	dir := filepath.Join("scripting", "include")
	return console.NewCommand("includes", func(c console.Command, args []string) error {
		fakes := args
		if len(args) == 0 {
			detected, err := sptest.DetectFakes(".", filepath.Join(dir, "sptest"))
			if err != nil {
				c.Components().Error(err.Error())
				return console.ErrFailure
			}
			fakes, err = c.Components().MultiSelect(c.Context(), "Fakes to write into "+dir, sptest.Fakes(), detected)
			if err != nil {
				c.Components().Error(err.Error())
				return console.ErrFailure
			}
		}
		if err := sptest.WriteInclude(dir, fakes...); err != nil {
			c.Components().Error(err.Error())
			return console.ErrFailure
		}
		c.Components().Info("Wrote sptest.inc into " + dir + ".")
		c.Components().Detail("sptest.inc", filepath.Join(dir, "sptest.inc"))
		for _, fake := range fakes {
			c.Components().Detail("sptest/"+fake+".inc", filepath.Join(dir, "sptest", fake+".inc"))
		}
		if len(fakes) == 0 {
			c.Components().Line("No fakes written (there are " + strings.Join(sptest.Fakes(), ", ") + ").")
		}
		return nil
	}).
		SetUsage("[fake...]").
		SetDescription("Write sptest.inc and extension fakes (default: the ones your plugins include) for editor support.").
		StringFlag(&dir, "dir", dir, "Directory to write the includes into.")
}
