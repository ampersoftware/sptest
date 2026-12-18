package sourcemod

func newHudSynchronizer(id int) *hudSynchronizer {
	return &hudSynchronizer{id: id}
}

// hudSynchronizer is a CreateHudSynchronizer handle: it keeps the HUD channel
// it last drew on for each client, so its next text replaces the last.
type hudSynchronizer struct {
	id int // tells synchronizers apart
}
