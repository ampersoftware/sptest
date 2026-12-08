package console

import "os"

// NewCommand returns a command named name that runs handler, writing to stdout.
func NewCommand(name string, handler HandlerFunc) Command {
	return newCommand(newComponents(os.Stdout), os.Stdout).
		SetName(name).
		SetHandler(handler)
}

// NewRootCommand returns the command a CLI called name hangs off. It prints
// the help, or version with --version.
func NewRootCommand(name, version string) Command {
	return newRootCommand(newCommand(newComponents(os.Stdout), os.Stdout), name, version)
}
