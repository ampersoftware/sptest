package sourcemod

func newItemDefinition(slot int) *itemDefinition {
	return &itemDefinition{slot: slot}
}

// itemDefinition is an item of the game's item schema (items_game.txt on a
// real server), as far as the fake server needs it. Tests define items.
type itemDefinition struct {
	slot int // weapon slot, as GetPlayerWeaponSlot takes it
}
