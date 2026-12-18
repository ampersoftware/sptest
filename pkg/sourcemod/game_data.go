package sourcemod

import (
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/internal/keyvalues"
)

// gameDataSections are the sections of a gamedata file the fake reads.
var gameDataSections = []string{"Functions", "Signatures", "Offsets", "Addresses", "Keys"}

func newGameData(file string, root *keyvalues.Node, g *game) *gameData {
	data := &gameData{file: file, game: g, entries: map[string]map[string]*keyvalues.Node{}}
	for _, section := range gameDataSections {
		data.entries[strings.ToLower(section)] = map[string]*keyvalues.Node{}
	}
	if games := root.Child("Games"); games != nil {
		for _, block := range games.Children {
			data.read(block)
		}
	}
	return data
}

// gameData is a loaded gamedata file: the entries of the Games blocks that
// apply to the server's game ("*", "#default" and the block named after the
// game's folder or description), later blocks winning, as SourceMod reads them.
type gameData struct {
	file    string
	game    *game
	entries map[string]map[string]*keyvalues.Node // section (lower-cased) → entry name → entry
}

// read merges the entries of a Games block if it applies to the game. In
// "#default", a "#supported" section decides whether the sections after it
// are read.
func (g *gameData) read(block *keyvalues.Node) {
	if block.Key != "*" && block.Key != "#default" && !g.game.matchesGame(block.Key) {
		return
	}
	reading := true
	for _, section := range block.Children {
		if section.Key == "#supported" && block.Key == "#default" {
			reading = g.supported(section)
			continue
		}
		entries, ok := g.entries[strings.ToLower(section.Key)]
		if !reading || !ok {
			continue
		}
		for _, entry := range section.Children {
			entries[entry.Key] = entry
		}
	}
}

// supported reports whether a "#supported" section's "game" and "engine"
// keys name the game, the way SourceMod's CGameConfig decides it: a key can
// turn reading on but never off, and a section with neither key leaves it off.
func (g *gameData) supported(section *keyvalues.Node) bool {
	reading := false
	hadGame, matchedGame, hadEngine, matchedEngine := false, false, false, false
	for _, key := range section.Children {
		switch key.Key {
		case "game":
			hadGame = true
			matchedGame = matchedGame || g.game.matchesGame(key.Value)
			if matchedGame && (!hadEngine || matchedEngine) {
				reading = true
			}
		case "engine":
			hadEngine = true
			matchedEngine = matchedEngine || g.game.matchesEngine(key.Value)
			if matchedEngine && (!hadGame || matchedGame) {
				reading = true
			}
		}
	}
	return reading
}

// entry returns the entry called name in section, or nil.
func (g *gameData) entry(section, name string) *keyvalues.Node {
	return g.entries[strings.ToLower(section)][name]
}

// offset returns an offset entry's value for Linux, the platform game
// servers usually run on, or -1 when it is missing.
func (g *gameData) offset(name string) int32 {
	entry := g.entry("Offsets", name)
	if entry == nil {
		return -1
	}
	value := entry.Child("linux")
	if value == nil {
		value = entry.Child("windows")
	}
	if value == nil {
		return -1
	}
	number, err := strconv.Atoi(strings.TrimSpace(value.Value))
	if err != nil {
		return -1
	}
	return int32(number)
}

// keyValue returns a Keys entry's value, its Linux value when it has one
// per platform, and whether it is there.
func (g *gameData) keyValue(name string) (string, bool) {
	entry := g.entry("Keys", name)
	if entry == nil {
		return "", false
	}
	if len(entry.Children) == 0 {
		return entry.Value, true
	}
	for _, platform := range []string{"linux", "windows"} {
		if value := entry.Child(platform); value != nil {
			return value.Value, true
		}
	}
	return "", false
}

// resolvesAddress reports whether an Addresses entry exists and the
// signature it starts from, if any, is defined.
func (g *gameData) resolvesAddress(name string) bool {
	entry := g.entry("Addresses", name)
	if entry == nil {
		return false
	}
	if signature := entry.Child("signature"); signature != nil {
		return g.entry("Signatures", signature.Value) != nil
	}
	return true
}

// resolvesFunction reports whether a Functions entry exists and the signature
// or offset it names is defined, which is what DHooks needs to set it up.
func (g *gameData) resolvesFunction(name string, needSignature bool) bool {
	entry := g.entry("Functions", name)
	if entry == nil {
		return false
	}
	if signature := entry.Child("signature"); signature != nil {
		return g.entry("Signatures", signature.Value) != nil
	}
	if address := entry.Child("address"); address != nil {
		return g.entry("Addresses", address.Value) != nil
	}
	if offset := entry.Child("offset"); offset != nil && !needSignature {
		return g.entry("Offsets", offset.Value) != nil
	}
	return false
}

// signature returns what DHooks reads from a Functions entry: how the this
// pointer is passed ("ignore" when unset), the return type ("void" when
// unset) and the argument types in order.
func (g *gameData) signature(name string) (thisType, returnType string, argTypes []string) {
	thisType, returnType = "ignore", "void"
	entry := g.entry("Functions", name)
	if entry == nil {
		return thisType, returnType, nil
	}
	if this := entry.Child("this"); this != nil {
		thisType = strings.ToLower(this.Value)
	}
	if ret := entry.Child("return"); ret != nil {
		returnType = strings.ToLower(ret.Value)
	}
	if arguments := entry.Child("arguments"); arguments != nil {
		for _, argument := range arguments.Children {
			argType := "int"
			if typ := argument.Child("type"); typ != nil {
				argType = strings.ToLower(typ.Value)
			}
			argTypes = append(argTypes, argType)
		}
	}
	return thisType, returnType, argTypes
}
