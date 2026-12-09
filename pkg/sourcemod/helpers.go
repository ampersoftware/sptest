package sourcemod

import (
	"path/filepath"
	"time"

	"github.com/ampersoftware/sptest/pkg/smx"
	"github.com/ampersoftware/sptest/pkg/vm"
)

// Load loads a compiled plugin into a new fake server. The plugin does not
// run until Start is called.
func Load(image smx.Image, opts ...Option) (Server, error) {
	s := newServer()
	for _, opt := range opts {
		opt(s)
	}
	plugin, err := vm.Load(image, s.natives())
	if err != nil {
		return nil, err
	}
	s.attach(plugin)
	return s, nil
}

// WithGameRoot sets the directory that stands in for addons/sourcemod: the
// plugin's gamedata/ and configs/ are read from it, and BuildPath(Path_SM)
// resolves against it.
func WithGameRoot(dir string) Option {
	return func(s *server) {
		if absolute, err := filepath.Abs(dir); err == nil {
			dir = absolute
		}
		s.gameRoot = dir
	}
}

// WithPluginFile sets the plugin's file name, relative to the plugins folder,
// which GetPluginFilename returns and AutoExecConfig names its config after.
func WithPluginFile(name string) Option {
	return func(s *server) {
		s.pluginFile = name
	}
}

// WithMaxClients sets the server's MaxClients.
func WithMaxClients(n int) Option {
	return func(s *server) {
		s.maxClients = n
		s.entities = newEntityList(n)
	}
}

// WithMapName sets the map the server starts on.
func WithMapName(name string) Option {
	return func(s *server) {
		s.mapName = name
	}
}

// WithTime sets the time the server's clock shows when it starts; it moves
// on with game time.
func WithTime(t time.Time) Option {
	return func(s *server) {
		s.SetTime(t)
	}
}

// WithCommandLine sets the server's command line, which GetCommandLine and
// the other commandline.inc natives read.
func WithCommandLine(line string) Option {
	return func(s *server) {
		s.commandLine = line
	}
}

// WithMapCycle sets the maps the server's map cycle lists, which ReadMapList returns.
func WithMapCycle(maps ...string) Option {
	return func(s *server) {
		s.SetMapCycle(maps)
	}
}

// WithSeed seeds the random number generator behind GetRandomInt and GetRandomFloat.
func WithSeed(seed uint64) Option {
	return func(s *server) {
		s.SetSeed(seed)
	}
}

// Format formats the string in argument formatArg of a native call with the
// variadic arguments after it, the way Format does, for natives a test host adds.
func Format(c vm.Call, formatArg int) string {
	return newFormatter(nil).format(c, formatArg)
}
