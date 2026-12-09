package sourcemod

import "strconv"

const (
	// steamID64Base is the SteamID64 of account 0 in the public universe.
	steamID64Base = 76561197960265728

	// AuthIdType values.
	authIDEngine    int32 = 0
	authIDSteam2    int32 = 1
	authIDSteam3    int32 = 2
	authIDSteamID64 int32 = 3
)

func newClient(index int, userID int32, name string, kind ClientKind, accountID int32) *client {
	return &client{index: index, userID: userID, name: name, kind: kind, accountID: accountID, weapons: map[int]int{}}
}

// client is a player slot holding a connected client. Its team, class and
// life state are properties of its player entity (m_iTeamNum, m_iClass,
// m_lifeState), so GetEntProp and the client natives agree.
type client struct {
	index     int
	userID    int32
	name      string
	kind      ClientKind
	accountID int32 // Steam account ID, 0 for fake clients
	inGame    bool
	kicking   bool        // KickClient was called; disconnects at the end of the frame
	weapons   map[int]int // weapon slot → weapon entity
}

// fake reports whether the client is a bot, SourceTV or Replay.
func (c *client) fake() bool {
	return c.kind != ClientHuman
}

// authID renders the client's auth string of AuthIdType authType, or false
// when the client has none of that type (fake clients only have "BOT").
func (c *client) authID(authType int32) (string, bool) {
	if c.fake() {
		return "BOT", authType == authIDEngine
	}
	switch authType {
	case authIDEngine, authIDSteam3:
		return "[U:1:" + strconv.Itoa(int(c.accountID)) + "]", true
	case authIDSteam2:
		return "STEAM_1:" + strconv.Itoa(int(c.accountID&1)) + ":" + strconv.Itoa(int(c.accountID>>1)), true
	case authIDSteamID64:
		return strconv.FormatUint(steamID64Base+uint64(uint32(c.accountID)), 10), true
	}
	return "", false
}

// slotOf returns the slot weapon is equipped in, or -1.
func (c *client) slotOf(weapon int) int {
	for slot, equipped := range c.weapons {
		if equipped == weapon {
			return slot
		}
	}
	return -1
}
