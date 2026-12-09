package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newClientNatives(s *server) *clientNatives {
	return &clientNatives{s: s}
}

// clientNatives implements client queries and the natives that act on a
// client: names, teams, weapons, kicking and messages. A native that needs a
// connected or in-game client raises the error SourceMod raises otherwise.
type clientNatives struct {
	s *server
}

func (n *clientNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"IsClientConnected":   n.isClientConnected,
		"IsClientInGame":      n.isClientInGame,
		"IsFakeClient":        n.isFakeClient,
		"IsClientSourceTV":    n.isClientSourceTV,
		"IsClientReplay":      n.isClientReplay,
		"IsClientAuthorized":  n.isClientAuthorized,
		"IsPlayerAlive":       n.isPlayerAlive,
		"GetClientCount":      n.getClientCount,
		"GetClientUserId":     n.getClientUserID,
		"GetClientOfUserId":   n.getClientOfUserID,
		"GetClientName":       n.getClientName,
		"SetClientName":       n.setClientName,
		"GetClientAuthId":     n.getClientAuthID,
		"GetSteamAccountID":   n.getSteamAccountID,
		"GetClientTeam":       n.getClientTeam,
		"ChangeClientTeam":    n.changeClientTeam,
		"KickClient":          n.kickClient,
		"KickClientEx":        n.kickClientEx,
		"GetPlayerWeaponSlot": n.getPlayerWeaponSlot,
		"EquipPlayerWeapon":   n.equipPlayerWeapon,
		"RemovePlayerItem":    n.removePlayerItem,
		"PrintToChat":         n.printToChat,
		"PrintCenterText":     n.printCenterText,
		"PrintHintText":       n.printHintText,
		"PrintToConsole":      n.printToConsole,
		"GetUserFlagBits":     n.getUserFlagBits,
		"GetUserAdmin":        n.getUserAdmin,
		"CheckCommandAccess":  n.checkCommandAccess,
		"FakeClientCommand":   n.fakeClientCommand,
		"FakeClientCommandEx": n.fakeClientCommand,
		"ClientCommand":       n.clientCommand,
		"IsClientInKickQueue": n.isClientInKickQueue,
	}
}

// checkIndex raises SourceMod's error for an index outside 1..MaxClients.
func (n *clientNatives) checkIndex(c vm.Call, arg int) int {
	index := c.Int(arg)
	if index < 1 || index > n.s.maxClients {
		c.Throw("client index %d is invalid", index)
	}
	return index
}

// connected returns the client argument arg names, raising an error unless it is connected.
func (n *clientNatives) connected(c vm.Call, arg int) *client {
	cl := n.s.clients[n.checkIndex(c, arg)]
	if cl == nil {
		c.Throw("client %d is not connected", c.Int(arg))
	}
	return cl
}

// inGame returns the client argument arg names, raising an error unless it is in game.
func (n *clientNatives) inGame(c vm.Call, arg int) *client {
	cl := n.connected(c, arg)
	if !cl.inGame {
		c.Throw("client %d is not in game", cl.index)
	}
	return cl
}

// IsClientConnected(int client)
func (n *clientNatives) isClientConnected(c vm.Call) int32 {
	return vm.Bool(n.s.clients[n.checkIndex(c, 1)] != nil)
}

// IsClientInGame(int client)
func (n *clientNatives) isClientInGame(c vm.Call) int32 {
	cl := n.s.clients[n.checkIndex(c, 1)]
	return vm.Bool(cl != nil && cl.inGame)
}

// IsFakeClient(int client)
func (n *clientNatives) isFakeClient(c vm.Call) int32 {
	return vm.Bool(n.connected(c, 1).fake())
}

// IsClientSourceTV(int client)
func (n *clientNatives) isClientSourceTV(c vm.Call) int32 {
	return vm.Bool(n.connected(c, 1).kind == ClientSourceTV)
}

// IsClientReplay(int client)
func (n *clientNatives) isClientReplay(c vm.Call) int32 {
	return vm.Bool(n.connected(c, 1).kind == ClientReplay)
}

// IsClientAuthorized(int client): every connected client is authorized.
func (n *clientNatives) isClientAuthorized(c vm.Call) int32 {
	return vm.Bool(n.s.clients[n.checkIndex(c, 1)] != nil)
}

// IsClientInKickQueue(int client)
func (n *clientNatives) isClientInKickQueue(c vm.Call) int32 {
	return vm.Bool(n.connected(c, 1).kicking)
}

// IsPlayerAlive(int client)
func (n *clientNatives) isPlayerAlive(c vm.Call) int32 {
	return vm.Bool(n.s.alive(n.inGame(c, 1).index))
}

// GetClientCount(bool inGameOnly=true)
func (n *clientNatives) getClientCount(c vm.Call) int32 {
	inGameOnly := c.Count() < 1 || c.Bool(1)
	count := int32(0)
	for _, cl := range n.s.clients {
		if cl.inGame || !inGameOnly {
			count++
		}
	}
	return count
}

// GetClientUserId(int client)
func (n *clientNatives) getClientUserID(c vm.Call) int32 {
	return n.connected(c, 1).userID
}

// GetClientOfUserId(int userid)
func (n *clientNatives) getClientOfUserID(c vm.Call) int32 {
	return int32(n.s.clientByUserID(c.Arg(1)))
}

// GetClientName(int client, char[] name, int maxlen): client 0 is "Console".
func (n *clientNatives) getClientName(c vm.Call) int32 {
	if c.Int(1) == 0 {
		c.SetString(2, c.Arg(3), "Console")
		return 1
	}
	c.SetString(2, c.Arg(3), n.connected(c, 1).name)
	return 1
}

// SetClientName(int client, const char[] name)
func (n *clientNatives) setClientName(c vm.Call) int32 {
	n.inGame(c, 1).name = c.String(2)
	return 0
}

// GetClientAuthId(int client, AuthIdType authType, char[] auth, int maxlen, bool validate=true)
func (n *clientNatives) getClientAuthID(c vm.Call) int32 {
	auth, ok := n.connected(c, 1).authID(c.Arg(2))
	if !ok {
		return 0
	}
	c.SetString(3, c.Arg(4), auth)
	return 1
}

// GetSteamAccountID(int client, bool validate=true): 0 for fake clients.
func (n *clientNatives) getSteamAccountID(c vm.Call) int32 {
	return n.connected(c, 1).accountID
}

// GetClientTeam(int client)
func (n *clientNatives) getClientTeam(c vm.Call) int32 {
	team, _ := n.s.entities.get(n.inGame(c, 1).index).props[teamProp].(int32)
	return team
}

// ChangeClientTeam(int client, int team) moves the client; the game's own
// reaction (killing a living player, the player_team event) is not modelled.
func (n *clientNatives) changeClientTeam(c vm.Call) int32 {
	cl := n.inGame(c, 1)
	n.s.entities.get(cl.index).props[teamProp] = c.Arg(2)
	n.s.record("ChangeClientTeam", cl.index, c.Arg(2))
	return 0
}

// KickClient(int client, const char[] format="", any ...) disconnects the
// client at the end of the frame.
func (n *clientNatives) kickClient(c vm.Call) int32 {
	cl := n.connected(c, 1)
	reason := ""
	if c.Count() >= 2 {
		reason = n.s.formatter.format(c, 2)
	}
	cl.kicking = true
	n.s.record("KickClient", cl.index, reason)
	return 0
}

// KickClientEx(int client, const char[] format="", any ...) disconnects the client straight away.
func (n *clientNatives) kickClientEx(c vm.Call) int32 {
	cl := n.connected(c, 1)
	reason := ""
	if c.Count() >= 2 {
		reason = n.s.formatter.format(c, 2)
	}
	n.s.record("KickClient", cl.index, reason)
	n.s.disconnectClient(cl.index)
	return 0
}

// GetPlayerWeaponSlot(int client, int slot) returns -1 for an empty slot.
func (n *clientNatives) getPlayerWeaponSlot(c vm.Call) int32 {
	if weapon, ok := n.inGame(c, 1).weapons[c.Int(2)]; ok {
		return int32(weapon)
	}
	return -1
}

// EquipPlayerWeapon(int client, int weapon) puts the weapon in the slot of
// its item, which the test defines with DefineItem.
func (n *clientNatives) equipPlayerWeapon(c vm.Call) int32 {
	cl := n.inGame(c, 1)
	weapon := n.s.entities.get(c.Int(2))
	if weapon == nil {
		c.Throw("entity %d is invalid", c.Int(2))
	}
	itemDef, _ := weapon.props[itemDefinitionProp].(int32)
	item, ok := n.s.items[itemDef]
	if !ok {
		c.Throw("weapon %d (%s) has item definition %d, which the test has not defined with DefineItem, so its slot is unknown",
			weapon.index, weapon.classname, itemDef)
	}
	cl.weapons[item.slot] = weapon.index
	weapon.props["m_hOwnerEntity"] = int32(cl.index)
	n.s.record("EquipPlayerWeapon", cl.index, weapon.index)
	return 0
}

// RemovePlayerItem(int client, int item)
func (n *clientNatives) removePlayerItem(c vm.Call) int32 {
	cl := n.inGame(c, 1)
	slot := cl.slotOf(c.Int(2))
	if slot < 0 {
		return 0
	}
	delete(cl.weapons, slot)
	return 1
}

// GetUserFlagBits(int client): clients have no admin flags; the console has them all.
func (n *clientNatives) getUserFlagBits(c vm.Call) int32 {
	if c.Int(1) == 0 {
		return -1
	}
	n.connected(c, 1)
	return 0
}

// GetUserAdmin(int client): no client is an admin.
func (n *clientNatives) getUserAdmin(c vm.Call) int32 {
	n.connected(c, 1)
	return -1
}

// CheckCommandAccess(int client, const char[] command, int flags, bool override_only=false):
// only the console has admin access.
func (n *clientNatives) checkCommandAccess(c vm.Call) int32 {
	return vm.Bool(c.Int(1) == 0 || c.Arg(3) == 0)
}

// FakeClientCommand(int client, const char[] fmt, any ...) runs a command as
// if the client sent it.
func (n *clientNatives) fakeClientCommand(c vm.Call) int32 {
	cl := n.inGame(c, 1)
	n.s.runCommand(cl.index, n.s.formatter.format(c, 2))
	return 0
}

// ClientCommand(int client, const char[] fmt, any ...) sends a command for
// the client's game to run; it is recorded, since the client is not real.
func (n *clientNatives) clientCommand(c vm.Call) int32 {
	if c.Int(1) == 0 {
		n.s.runCommand(0, n.s.formatter.format(c, 2))
		return 0
	}
	cl := n.inGame(c, 1)
	n.s.record("ClientCommand", cl.index, n.s.formatter.format(c, 2))
	return 0
}

// PrintToChat(int client, const char[] format, any ...)
func (n *clientNatives) printToChat(c vm.Call) int32 {
	n.s.message(n.inGame(c, 1).index, "chat", n.s.formatter.format(c, 2))
	return 0
}

// PrintCenterText(int client, const char[] format, any ...)
func (n *clientNatives) printCenterText(c vm.Call) int32 {
	n.s.message(n.inGame(c, 1).index, "center", n.s.formatter.format(c, 2))
	return 0
}

// PrintHintText(int client, const char[] format, any ...)
func (n *clientNatives) printHintText(c vm.Call) int32 {
	n.s.message(n.inGame(c, 1).index, "hint", n.s.formatter.format(c, 2))
	return 0
}

// PrintToConsole(int client, const char[] format, any ...): client 0 is the server console.
func (n *clientNatives) printToConsole(c vm.Call) int32 {
	if c.Int(1) == 0 {
		n.s.print(n.s.formatter.format(c, 2))
		return 0
	}
	n.s.message(n.connected(c, 1).index, "console", n.s.formatter.format(c, 2))
	return 0
}
