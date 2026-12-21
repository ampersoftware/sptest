package sourcemod

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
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
	if s.unknownGame != "" {
		return nil, fmt.Errorf("%w: %q (supported: %s)", ErrUnknownGame, s.unknownGame, strings.Join(Games(), ", "))
	}
	plugin, err := vm.Load(image, s.natives())
	if err != nil {
		return nil, err
	}
	s.attach(plugin)
	return s, nil
}

// Games returns the game folders of the games a server can run, sorted:
// "tf", "cstrike", "csgo", "left4dead2" and the other games SourceMod supports.
func Games() []string {
	return slices.Sorted(maps.Keys(games))
}

// WithGame makes the server run the game whose game folder is folder, such as
// "cstrike" or "csgo" (see Games). The game decides what GetEngineVersion,
// GetGameFolderName and GetGameDescription report, which gamedata blocks
// apply, the tick rate, the default command line, and which game extension is
// loaded: TF2 Tools on "tf", CS Tools on "cstrike" and "csgo". A plugin that
// requires the other game's extension fails to load, as on a real server.
// Load fails with ErrUnknownGame for a folder that is not one of Games.
func WithGame(folder string) Option {
	return func(s *server) {
		g, ok := games[strings.ToLower(folder)]
		if !ok {
			s.unknownGame = folder
			return
		}
		if s.commandLine == s.game.commandLine() {
			s.commandLine = g.commandLine()
		}
		s.game, s.unknownGame = g, ""
	}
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

// NewMessage returns the message text sent to client on dest, as Messages
// reports one; tests build them to compare with or render what they expect.
func NewMessage(client int, dest MessageDest, text string) Message {
	return newMessage(client, dest, text)
}
