package console

import "fmt"

var _ Command = (*rootCommand)(nil)

func newRootCommand(cmd Command, name, version string) *rootCommand {
	root := &rootCommand{Command: cmd, version: version}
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
}

func (r *rootCommand) run(c Command, _ []string) error {
	if !r.showVersion {
		return c.CobraCommand().Help()
	}
	r.showVersion = false
	version := r.version
	if version == "" {
		version = "dev"
	}
	r.Components().Info(fmt.Sprintf("%s version %s", r.Name(), version))
	return nil
}
