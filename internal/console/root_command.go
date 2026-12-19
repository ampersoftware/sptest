package console

import (
	"fmt"
	"runtime/debug"
	"strings"
)

// develVersion is the module version Go records for a binary built inside its own module, such as with go run.
const develVersion = "(devel)"

var _ Command = (*rootCommand)(nil)

func newRootCommand(cmd Command, name, version string) *rootCommand {
	root := &rootCommand{Command: cmd, version: version, buildInfo: debug.ReadBuildInfo}
	cmd.SetName(name)
	cmd.SetHandler(root.run)
	cmd.BoolFlagP(&root.showVersion, "version", "v", false, "Display the current version.")
	return root
}

// rootCommand is the command the whole CLI hangs off: it prints the help, or the version with --version.
type rootCommand struct {
	Command
	version     string
	showVersion bool
	buildInfo   func() (*debug.BuildInfo, bool)
}

func (r *rootCommand) run(c Command, _ []string) error {
	if !r.showVersion {
		return c.CobraCommand().Help()
	}
	r.showVersion = false
	r.Components().Info(fmt.Sprintf("%s version %s", r.Name(), r.resolveVersion()))
	return nil
}

// resolveVersion returns the version stamped in at link time. Without one, as after go install, it falls back to the
// module version Go recorded in the binary, and to dev when there is none either.
func (r *rootCommand) resolveVersion() string {
	if r.version != "" {
		return r.version
	}
	info, ok := r.buildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == develVersion {
		return "dev"
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}
