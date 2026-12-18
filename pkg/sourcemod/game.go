package sourcemod

import (
	"slices"
	"strings"
)

// EngineVersion values (halflife.inc) of the games the fake server can run.
const (
	engineLeft4Dead   int32 = 4
	engineLeft4Dead2  int32 = 7
	engineAlienSwarm  int32 = 8
	enginePortal2     int32 = 11
	engineCSGO        int32 = 12
	engineCSS         int32 = 13
	engineHL2DM       int32 = 15
	engineDODS        int32 = 16
	engineTF2         int32 = 17
	engineNuclearDawn int32 = 18
	engineBlade       int32 = 20
	engineInsurgency  int32 = 21
	engineContagion   int32 = 22
	engineBlackMesa   int32 = 23
	engineDOI         int32 = 24
	enginePVKII       int32 = 26
	engineMCV         int32 = 27
)

// SOURCE_SDK_* values GuessSDKVersion returns. SourceMod stopped adding
// games to it, so newer engines give SOURCE_SDK_UNKNOWN.
const (
	sdkUnknown       int32 = 0
	sdkCSS           int32 = 34
	sdkEpisode2Valve int32 = 35
	sdkLeft4Dead     int32 = 40
	sdkLeft4Dead2    int32 = 50
	sdkAlienSwarm    int32 = 60
	sdkPortal2       int32 = 70
	sdkCSGO          int32 = 80
)

// The game extensions SourceMod ships, each loaded only on its own games.
const (
	gameExtensionTF2     = "game.tf2.ext"
	gameExtensionCStrike = "game.cstrike.ext"
)

// Default tick intervals: the 66.67, 64, 60 and 30 tick rates the games ship with.
const (
	tick66 float32 = 0.015
	tick64 float32 = 0.015625
	tick60 float32 = 1.0 / 60
	tick30 float32 = 1.0 / 30
)

// games are the games the fake server can run, by game folder.
var games = map[string]*game{
	"tf":          newGame("tf", "Team Fortress", "tf2", engineTF2, sdkEpisode2Valve, tick66),
	"cstrike":     newGame("cstrike", "Counter-Strike: Source", "css", engineCSS, sdkCSS, tick66),
	"csgo":        newGame("csgo", "Counter-Strike: Global Offensive", "csgo", engineCSGO, sdkCSGO, tick64),
	"dod":         newGame("dod", "Day of Defeat: Source", "dods", engineDODS, sdkEpisode2Valve, tick66),
	"hl2mp":       newGame("hl2mp", "Half-Life 2 Deathmatch", "hl2dm", engineHL2DM, sdkEpisode2Valve, tick66),
	"left4dead":   newGame("left4dead", "Left 4 Dead", "left4dead", engineLeft4Dead, sdkLeft4Dead, tick30),
	"left4dead2":  newGame("left4dead2", "Left 4 Dead 2", "left4dead2", engineLeft4Dead2, sdkLeft4Dead2, tick30),
	"nucleardawn": newGame("nucleardawn", "Nuclear Dawn", "nucleardawn", engineNuclearDawn, sdkLeft4Dead2, tick30),
	"contagion":   newGame("contagion", "Contagion", "contagion", engineContagion, sdkLeft4Dead2, tick30),
	"swarm":       newGame("swarm", "Alien Swarm", "alienswarm", engineAlienSwarm, sdkAlienSwarm, tick30),
	"portal2":     newGame("portal2", "Portal 2", "portal2", enginePortal2, sdkPortal2, tick60),
	"insurgency":  newGame("insurgency", "Insurgency", "insurgency", engineInsurgency, sdkUnknown, tick64),
	"doi":         newGame("doi", "Day of Infamy", "doi", engineDOI, sdkUnknown, tick64),
	"bms":         newGame("bms", "Black Mesa", "bms", engineBlackMesa, sdkEpisode2Valve, tick66),
	"berimbau":    newGame("berimbau", "Blade Symphony", "blade", engineBlade, sdkUnknown, tick66),
	"pvkii":       newGame("pvkii", "Pirates, Vikings, and Knights II", "pvkii", enginePVKII, sdkEpisode2Valve, tick66),
	"vietnam":     newGame("vietnam", "Military Conflict: Vietnam", "mcv", engineMCV, sdkUnknown, tick64),
}

func newGame(folder, description, engineName string, engine, sdk int32, tickInterval float32) *game {
	return &game{folder: folder, description: description, engineName: engineName, engine: engine, sdk: sdk,
		tickInterval: tickInterval}
}

// game is a game the fake server runs: what the halflife.inc natives report,
// which gamedata blocks apply, which game extension is loaded and how long a
// frame lasts.
type game struct {
	folder       string  // game folder, which GetGameFolderName gives
	description  string  // GetGameDescription's value
	engineName   string  // the engine's name in gamedata #supported blocks
	engine       int32   // EngineVersion
	sdk          int32   // GuessSDKVersion's value
	tickInterval float32 // seconds per frame at the game's default tick rate
}

// baseEngineName returns the engine gamedata also matches the game's engine
// as, like SourceMod's CGameConfig: orangebox_valve for the Source 2009
// multiplayer games and left4dead2 for Nuclear Dawn, else "".
func (g *game) baseEngineName() string {
	switch g.engineName {
	case "css", "dods", "hl2dm", "tf2":
		return "orangebox_valve"
	case "nucleardawn":
		return "left4dead2"
	}
	return ""
}

// matchesGame reports whether a gamedata Games block or "game" key names
// this game, by folder (case-insensitively, as on Windows) or description.
func (g *game) matchesGame(name string) bool {
	return strings.EqualFold(name, g.folder) || name == g.description
}

// matchesEngine reports whether a gamedata "engine" key names this game's
// engine or base engine.
func (g *game) matchesEngine(name string) bool {
	return name == g.engineName || (name != "" && name == g.baseEngineName())
}

// extension returns the file of the game extension SourceMod ships for this
// game, or "" when there is none.
func (g *game) extension() string {
	switch g.engine {
	case engineTF2:
		return gameExtensionTF2
	case engineCSS, engineCSGO:
		return gameExtensionCStrike
	}
	return ""
}

// lacksExtension reports whether extension file (such as "game.tf2.ext" or
// "games/game.cstrike.ext") is the game extension of another game, which
// SourceMod does not load on this one.
func (g *game) lacksExtension(file string) bool {
	file = strings.TrimPrefix(file, "games/")
	return slices.Contains([]string{gameExtensionTF2, gameExtensionCStrike}, file) && file != g.extension()
}

// commandLine returns the command line a dedicated server of this game starts with.
func (g *game) commandLine() string {
	return "./srcds_linux -game " + g.folder + " -console +maxplayers 24 +map unknown"
}
