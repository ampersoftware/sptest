// Package sourcemod is a fake SourceMod server for running plugins in tests.
//
// It binds natives to an in-memory model of the game (entities, convars,
// events, timers, commands, gamedata) and drives the plugin through its
// forwards the way SourceMod would. Natives it does not model stay unbound,
// so a plugin calling one fails with the native's name rather than getting a
// made-up answer.
package sourcemod

import (
	"time"

	"github.com/ampersoftware/sptest/pkg/vm"
)

const (
	// DefaultGame is the game folder of the game a server runs unless WithGame changes it.
	DefaultGame = "tf"
	// DefaultMaxClients is the MaxClients a server reports unless WithMaxClients changes it.
	DefaultMaxClients = 33
	// MaxEntities is the size of the entity table.
	MaxEntities = 2048
)

const (
	// ClientHuman is a player connecting from a game client.
	ClientHuman ClientKind = iota
	// ClientBot is a bot (a fake client).
	ClientBot
	// ClientSourceTV is the SourceTV relay (a fake client).
	ClientSourceTV
	// ClientReplay is the Replay recorder (a fake client).
	ClientReplay
)

// ClientKind is the kind of client ConnectClient connects.
type ClientKind int

const (
	// MessageChat is the chat: PrintToChat, or a reply to a command run from a chat trigger.
	MessageChat MessageDest = iota
	// MessageConsole is the client's console: PrintToConsole, or a reply to a console command.
	MessageConsole
	// MessageCenter is the center of the screen: PrintCenterText.
	MessageCenter
	// MessageHint is the hint box: PrintHintText.
	MessageHint
	// MessageHud is HUD text: ShowHudText, ShowSyncHudText and ClearSyncHud (an empty one).
	MessageHud
)

// MessageDest is where a message to a client is shown.
type MessageDest int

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

	// Start loads the plugin: AskPluginLoad2 (which can refuse, failing the
	// plugin with its error), OnPluginStart, OnLibraryAdded for every
	// library, then OnAllPluginsLoaded.
	Start() error
	// StartMap changes to map name: OnMapEnd for the map running, if any,
	// then OnMapInit, OnMapStart, OnAutoConfigsBuffered and OnConfigsExecuted.
	StartMap(name string) error
	// MapName returns the current map's name.
	MapName() string
	// SetMapCycle sets the maps of the server's map cycle, which ReadMapList
	// returns. These maps and the one running are the maps the server has,
	// which IsMapValid and FindMap find.
	SetMapCycle(maps []string)
	// MapCycle returns the maps of the server's map cycle.
	MapCycle() []string

	// RunFrames advances the server n frames: RequestFrame callbacks run, due
	// timers fire, OnGameFrame runs,
	// and entities marked for removal are deleted at the end of each frame.
	RunFrames(n int) error
	// Advance runs as many frames as it takes for seconds of game time to pass.
	Advance(seconds float32) error
	// GameTime returns the seconds of game time since the server started.
	GameTime() float32
	// Game returns the game folder of the game the server runs, such as "tf" or "csgo".
	Game() string
	// TickInterval returns the length of one server frame in seconds, the
	// game's default tick rate: 0.015 on TF2 and CS:S, 1/64 on CS:GO.
	TickInterval() float32
	// SetTime sets the time the server's clock shows now, which GetTime and
	// FormatTime read. The clock moves on with game time and starts at
	// 2025-01-01 00:00:00 UTC.
	SetTime(t time.Time)
	// Time returns the time the server's clock shows, to the second.
	Time() time.Time
	// SetCommandLine sets the command line the server was started with.
	SetCommandLine(line string)
	// CommandLine returns the command line the server was started with.
	CommandLine() string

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
	// AddLibrary registers a library, as a loaded plugin or extension does,
	// so LibraryExists finds it, running OnLibraryAdded once the plugin has
	// started. Names are case-sensitive, as in SourceMod.
	AddLibrary(name string)
	// RemoveLibrary unregisters a library, as an unloading plugin or
	// extension does, running OnLibraryRemoved once the plugin has started.
	RemoveLibrary(name string)
	// LibraryExists reports whether a library called name was added.
	LibraryExists(name string) bool
	// AddConVar registers a game convar (one the game defines, such as
	// tf_bot_quota) so the plugin can find it.
	AddConVar(name, value string) ConVar
	// SetConVar sets an existing convar's value, running the plugin's change hooks.
	SetConVar(name, value string) error

	// SetEntityNetClass sets the server class of entity index, such as
	// CTFPlayer, which GetEntityNetClass gives. Entities have none until set.
	SetEntityNetClass(index int, netClass string) error
	// EntityNetClass returns the server class of entity index, or "".
	EntityNetClass(index int) string
	// EntityInputs returns the inputs the plugin sent entity index with
	// AcceptEntityInput, in order.
	EntityInputs(index int) []EntityInput
	// EntityAddress returns the fake address of entity index, as
	// GetEntityAddress returns it.
	EntityAddress(index int) int32
	// DamageEntity deals damage to victim the way the game does, running its
	// SDKHook_OnTakeDamage hooks (which can change or block it) and then the
	// post hooks. It returns the damage dealt, 0 when a hook blocked it.
	DamageEntity(victim, attacker int, damage float32, damageType int) (float32, error)

	// ConnectClient connects a client to the lowest free slot and puts it in
	// game, running OnClientConnect, OnClientConnected, OnClientPutInServer,
	// OnClientAuthorized and OnClientPostAdminCheck. A human with accountID 0
	// gets one derived from its userid. It returns the client's index, or
	// ErrClientRejected when OnClientConnect refused it.
	ConnectClient(name string, kind ClientKind, accountID int) (int, error)
	// DisconnectClient disconnects a client, running OnClientDisconnect and
	// OnClientDisconnect_Post.
	DisconnectClient(client int) error
	// IsClientInGame reports whether a client is connected and in game in slot client.
	IsClientInGame(client int) bool
	// ClientUserID returns the userid of the client in slot client, or 0.
	ClientUserID(client int) int
	// ClientName returns the name of the client in slot client, or "".
	ClientName(client int) string
	// SetClientIP sets the address the client connects from, "a.b.c.d:port",
	// which GetClientIP reads. Humans connect from "192.0.2.<index>:27005"
	// and fake clients from "127.0.0.1" unless it is changed.
	SetClientIP(client int, ip string) error
	// ClientIP returns the address the client connects from, or "".
	ClientIP(client int) string
	// SetClientFlags sets the client's admin flags, ADMFLAG_* bits, which
	// GetUserFlagBits reads and admin commands and CheckCommandAccess check.
	// Clients connect with none; a client with any is an admin.
	SetClientFlags(client int, flags int) error
	// ClientFlags returns the client's admin flags, 0 for an empty slot.
	ClientFlags(client int) int
	// SetClientConVar sets a convar on the client's own game, which
	// QueryClientConVar and GetClientInfo read.
	SetClientConVar(client int, name, value string) error
	// ClientConVar returns a convar the client's own game holds, as
	// SetClientConVar or SetFakeClientConVar set it.
	ClientConVar(client int, name string) (string, bool)

	// RunCommand runs a console command line as client (0 for the server
	// console): OnClientCommand, then command listeners, then the command the
	// plugin registered, any of which can block what follows.
	RunCommand(client int, line string) error

	// FireEvent fires a game event with the given fields to the plugin's hooks.
	FireEvent(name string, fields map[string]any) error
	// CallDetour runs the callbacks the plugin enabled on the DHooks detour of
	// gamedata function name, as if the game called it with this and params
	// (int32, float32, string or [3]float32, by the function's argument types).
	// It returns the MRESReturn of the pre callback and the return value a
	// callback set.
	CallDetour(name string, this int32, params ...any) (result int32, value int32, err error)
	// DetourArgTypes returns the argument types of the detour of gamedata
	// function name, as its gamedata declares them, and whether the plugin
	// created that detour.
	DetourArgTypes(name string) ([]string, bool)

	// DefineItem adds an item to the game's item schema: EquipPlayerWeapon
	// puts a weapon whose m_iItemDefinitionIndex is itemDefIndex in slot.
	DefineItem(itemDefIndex int, slot int)
	// StoreMemory writes value (size 1, 2 or 4 bytes, little-endian) to the
	// fake address space, which LoadFromAddress reads.
	StoreMemory(address int32, value int32, size int)
	// GameDataAddress returns the fake address GameData.GetAddress returns
	// for the gamedata Addresses entry called name. The block there reads
	// zero until the test stores to it, so a test can lay out what the
	// plugin will find.
	GameDataAddress(name string) int32
	// GameDataSignature returns the fake address GameData.GetMemSig returns
	// for the gamedata Signatures entry called name, like GameDataAddress.
	GameDataSignature(name string) int32
	// LoadMemory reads size bytes from the fake address space.
	LoadMemory(address int32, size int) int32

	// SetGameRoot changes the directory that stands in for addons/sourcemod.
	SetGameRoot(dir string)
	// GameRoot returns the directory that stands in for addons/sourcemod.
	GameRoot() string
	// SetSeed reseeds the random number generator behind GetRandomInt and GetRandomFloat.
	SetSeed(seed uint64)
	// Seed returns the seed SetSeed or WithSeed last set.
	Seed() uint64
	// ForceRandomInt makes the next GetRandomInt call return value, which
	// must be within that call's bounds.
	ForceRandomInt(value int)
	// ForceRandomFloat makes the next GetRandomFloat call return value, which
	// must be within that call's bounds.
	ForceRandomFloat(value float32)

	// Output returns every line the plugin printed to the server console or
	// logged. Messages to clients are not in it: Messages returns them.
	Output() []string
	// Messages returns every message the plugin sent a client, in order.
	Messages() []Message
	// Calls returns the calls the plugin made to natives whose effect lives
	// outside the fake server (SDKCall, ClientCommand, TF2, Counter-Strike
	// and other extension natives), rendered as `Name(arg, "string", 1.5)`.
	Calls() []string
	// Errors returns every script error raised while the server ran plugin code.
	Errors() []error
	// FailState returns the message the plugin passed to SetFailState, if it did.
	FailState() (string, bool)
}
