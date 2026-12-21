package sourcemod

import "strconv"

const (
	// clientPort is the port a human client connects from.
	clientPort = 27005
	// hudChannels is the number of HUD text channels a client has (MAX_HUD_CHANNELS).
	hudChannels = 6
	// adminRoot is ADMFLAG_ROOT, which gives access to everything.
	adminRoot int32 = 1 << 14
)

const (
	// steamID64Base is the SteamID64 of account 0 in the public universe.
	steamID64Base = 76561197960265728

	// AuthIdType values.
	authIDEngine    int32 = 0
	authIDSteam2    int32 = 1
	authIDSteam3    int32 = 2
	authIDSteamID64 int32 = 3
)

func newClient(index int, userID int32, name string, kind ClientKind, accountID int32, serial int32, connectedAt float32) *client {
	ip := "127.0.0.1"
	if kind == ClientHuman {
		ip = "192.0.2." + strconv.Itoa(index) + ":" + strconv.Itoa(clientPort)
	}
	return &client{index: index, userID: userID, name: name, kind: kind, accountID: accountID, weapons: map[int]int{},
		conVars: map[string]string{}, ip: ip, serial: serial, connectedAt: connectedAt}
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
	flags     int32 // admin flags, ADMFLAG_* bits; a client with any is an admin
	inGame    bool
	kicking   bool              // KickClient was called; disconnects at the end of the frame
	weapons   map[int]int       // weapon slot → weapon entity
	conVars   map[string]string // the client's own convars, which QueryClientConVar and GetClientInfo read
	// ip is the address the client connects from: "192.0.2.<index>:27005"
	// (a documentation range) for a human unless SetClientIP changes it,
	// "127.0.0.1" for a fake client, as SourceMod gives bots.
	ip          string
	serial      int32   // GetClientSerial's value: the index in the low 8 bits, a connection count above
	connectedAt float32 // game time the client connected at
	// hudUsed is when each HUD channel last drew text, counted in HUD
	// messages, and hudOwner the synchronizer that drew it, nil for
	// ShowHudText.
	hudUsed  [hudChannels]int64
	hudOwner [hudChannels]*hudSynchronizer
	// clanTag, mvps, contribution and assists are the Counter-Strike
	// scoreboard values the CS_ natives set and read.
	clanTag      string
	mvps         int32
	contribution int32
	assists      int32
}

// hasAccess reports whether the client's admin flags give access to what
// needs flags: it needs all of them unless it has root, as SourceMod checks.
func (c *client) hasAccess(flags int32) bool {
	return flags == 0 || c.flags&adminRoot != 0 || c.flags&flags == flags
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
