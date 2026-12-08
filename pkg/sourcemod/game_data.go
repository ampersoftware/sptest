package sourcemod

import (
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/pkg/keyvalues"
)

// gameDataSections are the sections of a gamedata file the fake reads.
var gameDataSections = []string{"Functions", "Signatures", "Offsets", "Addresses", "Keys"}

func newGameData(file string, root *keyvalues.Node) *gameData {
	g := &gameData{file: file, entries: map[string]map[string]*keyvalues.Node{}}
	for _, section := range gameDataSections {
		g.entries[strings.ToLower(section)] = map[string]*keyvalues.Node{}
	}
	if games := root.Child("Games"); games != nil {
		for _, game := range games.Children {
			for _, section := range game.Children {
				entries, ok := g.entries[strings.ToLower(section.Key)]
				if !ok {
					continue
				}
				for _, entry := range section.Children {
					entries[entry.Key] = entry
				}
			}
		}
	}
	return g
}

// gameData is a loaded gamedata file. Entries from every game block
// ("#default", "tf", ...) are merged, later blocks winning.
type gameData struct {
	file    string
	entries map[string]map[string]*keyvalues.Node // section (lower-cased) → entry name → entry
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
