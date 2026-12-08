package sourcemod

import (
	"math/rand/v2"
	"path/filepath"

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

// WithSeed seeds the random number generator behind GetRandomInt and GetRandomFloat.
func WithSeed(seed uint64) Option {
	return func(s *server) {
		s.random = rand.New(rand.NewPCG(seed, seed))
	}
}

// Format formats the string in argument formatArg of a native call with the
// variadic arguments after it, the way Format does, for natives a test host adds.
func Format(c vm.Call, formatArg int) string {
	return newFormatter(nil).format(c, formatArg)
}
