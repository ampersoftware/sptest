// Package sptest tests SourceMod plugins.
//
// Tests are written either in SourcePawn, as a test file that includes the
// plugin source and sptest.inc (see Compile, RunFile and `sptest test`), or in
// Go. For Go tests, Load compiles the plugin with a SourceMod compiler fetched on demand, runs
// it on a fake server and returns a Plugin to drive it and assert on what it
// did:
//
//	func TestCleanup(t *testing.T) {
//		p := sptest.Load(t, "../scripting/myplugin.sp")
//		p.CreateEntity("func_smokevolume")
//		p.Wait().AssertEntityDoesntExist("func_smokevolume")
//	}
//
// Every method fails the test (with t.Fatalf) when the plugin raises a script
// error, so a test only has to state what it expects.
package sptest

import (
	"testing"

	"github.com/ampersoftware/sptest/pkg/sourcemod"
)

const (
	// DefaultVersion is the SourceMod version plugins are compiled with unless WithVersion changes it.
	DefaultVersion = "1.12"
	// DefaultMap is the map the server is on unless WithMap changes it.
	DefaultMap = "itemtest"
	// ConfigFile is the file sptest reads settings from: the nearest one at or
	// above the source file's directory. It holds JSON:
	//
	//	{
	//	  "version": "1.12",
	//	  "includes": ["https://.../tf2items.inc"],
	//	  "includeDirs": ["scripting/include"],
	//	  "gameRoot": ".",
	//	  "map": "ctf_2fort",
	//	  "game": "tf",
	//	  "convars": {"tf_bot_quota": "0"}
	//	}
	//
	// Relative paths are relative to the file. GameEnv and options passed in
	// code apply after it.
	ConfigFile = "sptest.json"
	// GameEnv is the environment variable that sets the game the server runs,
	// such as "csgo", over sptest.json's "game": a CI matrix can run the same
	// tests once per game. WithGame (and sptest test --game) apply after it.
	GameEnv = "SPTEST_GAME"
)

// Option configures Load.
type Option func(c *config)

// Suite is a compiled SourcePawn test file.
type Suite interface {
	// Source returns the test file's path.
	Source() string
	// Tests returns the names of the file's Test_ functions, sorted.
	Tests() []string
	// Run runs one test on a fresh server and returns how it went.
	Run(name string) Result
	// Coverage returns which lines of the plugin the tests run so far ran,
	// file by file in path order. The test file and files found on the include
	// path (SourceMod's includes, sptest.inc, include/ directories and
	// downloaded includes) are left out.
	Coverage() []FileCoverage
}

// Plugin is a plugin running on a fake server inside a test. Methods that
// return Plugin can be chained.
type Plugin interface {
	// T returns the test the plugin belongs to.
	T() testing.TB
	// Server returns the fake server, for anything the Plugin methods do not cover.
	Server() sourcemod.Server

	// StartMap changes map, running OnMapStart and OnConfigsExecuted.
	StartMap(name string) Plugin
	// Wait runs one server frame, which is when removed entities disappear.
	Wait() Plugin
	// RunFrames runs n server frames.
	RunFrames(n int) Plugin
	// Advance runs frames until seconds of game time pass, firing due timers.
	Advance(seconds float32) Plugin

	// CreateEntity spawns an entity the way the map would and returns its index.
	CreateEntity(classname string) int
	// FireEvent fires a game event to the plugin's hooks.
	FireEvent(name string, fields map[string]any) Plugin
	// SetConVar sets a convar's value, firing the plugin's change hooks.
	SetConVar(name, value string) Plugin
	// ConnectClient connects a client and puts it in game, returning its index.
	ConnectClient(name string, kind sourcemod.ClientKind) int
	// DisconnectClient disconnects a client.
	DisconnectClient(client int) Plugin
	// RunCommand runs a console command line as client (0 for the server console).
	RunCommand(client int, line string) Plugin
	// DamageEntity deals damage through the victim's SDKHooks and returns
	// the damage dealt, 0 if a hook blocked it.
	DamageEntity(victim, attacker int, damage float32) float32

	// AssertEntityExists fails the test unless an entity of classname exists.
	AssertEntityExists(classname string) Plugin
	// AssertEntityDoesntExist fails the test if an entity of classname exists.
	AssertEntityDoesntExist(classname string) Plugin
	// AssertEntityCount fails the test unless exactly n entities of classname exist.
	AssertEntityCount(classname string, n int) Plugin
	// AssertConVar fails the test unless convar name has value.
	AssertConVar(name, value string) Plugin
	// AssertOutputContains fails the test unless a line the plugin printed to
	// the server console or logged contains text. Messages to clients are not
	// output: assert them with AssertMessage.
	AssertOutputContains(text string) Plugin
	// AssertMessage fails the test unless the plugin sent client a message on
	// dest that contains text.
	AssertMessage(client int, dest sourcemod.MessageDest, text string) Plugin
	// AssertNoMessage fails the test if the plugin sent client a message on
	// dest that contains text, or any message on dest when text is "".
	AssertNoMessage(client int, dest sourcemod.MessageDest, text string) Plugin
	// AssertFailState fails the test unless the plugin called SetFailState with a message containing text.
	AssertFailState(text string) Plugin
	// AssertEntityInput fails the test unless entity received input with
	// value (any value when value is "").
	AssertEntityInput(entity int, input, value string) Plugin
	// AssertCalled fails the test unless a recorded call (see
	// sourcemod.Server.Calls) contains text.
	AssertCalled(text string) Plugin
	// AssertNotCalled fails the test if a recorded call contains text.
	AssertNotCalled(text string) Plugin
}
