// Package sourcemod is a fake SourceMod server for running plugins in tests.
//
// It binds natives to an in-memory model of the game (entities, convars,
// events, timers, commands, gamedata) and drives the plugin through its
// forwards the way SourceMod would. Natives it does not model stay unbound,
// so a plugin calling one fails with the native's name rather than getting a
// made-up answer.
package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

const (
	// TickInterval is the length of one server frame in seconds (TF2's 66.67 tick rate).
	TickInterval float32 = 0.015
	// DefaultMaxClients is the MaxClients a server reports unless WithMaxClients changes it.
	DefaultMaxClients = 33
	// MaxEntities is the size of the entity table.
	MaxEntities = 2048
)

// Option configures a server.
type Option func(s *server)

// ConVar is a console variable, created by the plugin or registered by the test as a game convar.
type ConVar interface {
	// Name returns the convar's name.
	Name() string
	// String returns the current value.
	String() string
	// Int returns the current value as an integer.
	Int() int
	// Float returns the current value as a float.
	Float() float32
	// Bool returns whether the current value is non-zero.
	Bool() bool
	// Default returns the default value.
	Default() string
	// SetString sets the value, firing the plugin's change hooks.
	SetString(value string)
}

// Server is a fake SourceMod server running one plugin.
type Server interface {
	// Plugin returns the loaded plugin.
	Plugin() vm.Plugin

	// Start runs OnPluginStart and OnAllPluginsLoaded.
	Start() error
	// StartMap changes to map name and runs OnMapStart and OnConfigsExecuted.
	StartMap(name string) error
	// MapName returns the current map's name.
	MapName() string

	// RunFrames advances the server n frames: due timers fire, OnGameFrame runs,
	// and entities marked for removal are deleted at the end of each frame.
	RunFrames(n int) error
	// Advance runs as many frames as it takes for seconds of game time to pass.
	Advance(seconds float32) error
	// GameTime returns the seconds of game time since the server started.
	GameTime() float32

	// CreateEntity creates an entity the way the engine does when a map
	// spawns one, firing OnEntityCreated, and returns its index.
	CreateEntity(classname string) (int, error)
	// IsValidEntity reports whether index is a live entity.
	IsValidEntity(index int) bool
	// EntityClassname returns the classname of entity index, or "" if it is not valid.
	EntityClassname(index int) string
	// Entities returns the indexes of live entities of classname, in index order.
	Entities(classname string) []int

	// ConVar returns the convar called name.
	ConVar(name string) (ConVar, bool)
	// AddConVar registers a game convar (one the game defines, such as
	// tf_bot_quota) so the plugin can find it.
	AddConVar(name, value string) ConVar
	// SetConVar sets an existing convar's value, running the plugin's change hooks.
	SetConVar(name, value string) error

	// FireEvent fires a game event with the given fields to the plugin's hooks.
	FireEvent(name string, fields map[string]any) error

	// Output returns every line the plugin printed to the server console or logged.
	Output() []string
	// Errors returns every script error raised while the server ran plugin code.
	Errors() []error
	// FailState returns the message the plugin passed to SetFailState, if it did.
	FailState() (string, bool)
}
