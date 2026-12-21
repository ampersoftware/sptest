package sourcemod

import (
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

// Player properties the IPlayerInfo natives read, so GetEntProp agrees with them.
const (
	healthProp       = "m_iHealth"
	armorProp        = "m_ArmorValue"
	fragsProp        = "m_iFrags"
	deathsProp       = "m_iDeaths"
	modelProp        = "m_ModelName"
	activeWeaponProp = "m_hActiveWeapon"
	originProp       = "m_vecOrigin"
	anglesProp       = "m_angRotation"
	minsProp         = "m_vecMins"
	maxsProp         = "m_vecMaxs"
	observerModeProp = "m_iObserverMode"
)

// rateConVar is the client convar GetClientDataRate reads.
const rateConVar = "rate"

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
		"SetUserFlagBits":     n.setUserFlagBits,
		"AddUserFlags":        n.addUserFlags,
		"RemoveUserFlags":     n.removeUserFlags,
		"GetUserAdmin":        n.getUserAdmin,
		"GetAdminFlags":       n.getAdminFlags,
		"GetAdminFlag":        n.getAdminFlag,
		"CheckCommandAccess":  n.checkCommandAccess,
		"FakeClientCommand":   n.fakeClientCommand,
		"FakeClientCommandEx": n.fakeClientCommand,
		"ClientCommand":       n.clientCommand,
		"IsClientInKickQueue": n.isClientInKickQueue,
		"GetMaxClients":       n.getMaxClients,
		"GetMaxHumanPlayers":  n.getMaxClients,
		"GetClientSerial":     n.getClientSerial,
		"GetClientFromSerial": n.getClientFromSerial,
		"GetClientIP":         n.getClientIP,
		"GetClientInfo":       n.getClientInfo,
		"SetFakeClientConVar": n.setFakeClientConVar,
		"CreateFakeClient":    n.createFakeClient,
		"GetClientAuthString": n.getClientAuthString,
		"GetClientHealth":     n.getClientHealth,
		"GetClientArmor":      n.getClientArmor,
		"GetClientFrags":      n.getClientFrags,
		"GetClientDeaths":     n.getClientDeaths,
		"GetClientModel":      n.getClientModel,
		"GetClientWeapon":     n.getClientWeapon,
		"GetClientAbsOrigin":  n.getClientAbsOrigin,
		"GetClientAbsAngles":  n.getClientAbsAngles,
		"GetClientMins":       n.getClientMins,
		"GetClientMaxs":       n.getClientMaxs,
		"IsClientObserver":    n.isClientObserver,
		"GetClientTime":       n.getClientTime,
		"GetClientDataRate":   n.getClientDataRate,
		"IsClientTimingOut":   n.isClientTimingOut,
		"GetClientLatency":    n.getClientNetStat,
		"GetClientAvgLatency": n.getClientNetStat,
		"GetClientAvgLoss":    n.getClientNetStat,
		"GetClientAvgChoke":   n.getClientNetStat,
		"GetClientAvgData":    n.getClientNetStat,
		"GetClientAvgPackets": n.getClientNetStat,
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
	weapon := n.s.entities.resolve(c.Arg(2))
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

// GetUserFlagBits(int client): the flags SetClientFlags or SetUserFlagBits
// gave the client; the console has them all.
func (n *clientNatives) getUserFlagBits(c vm.Call) int32 {
	if c.Int(1) == 0 {
		return -1
	}
	return n.connected(c, 1).flags
}

// SetUserFlagBits(int client, int flags)
func (n *clientNatives) setUserFlagBits(c vm.Call) int32 {
	n.connected(c, 1).flags = c.Arg(2)
	return 0
}

// AddUserFlags(int client, AdminFlag ...)
func (n *clientNatives) addUserFlags(c vm.Call) int32 {
	cl := n.connected(c, 1)
	cl.flags |= n.flagBits(c)
	return 0
}

// RemoveUserFlags(int client, AdminFlag ...)
func (n *clientNatives) removeUserFlags(c vm.Call) int32 {
	cl := n.connected(c, 1)
	cl.flags &^= n.flagBits(c)
	return 0
}

// flagBits turns the AdminFlag variadic arguments from 2 on into ADMFLAG_* bits.
func (n *clientNatives) flagBits(c vm.Call) int32 {
	var bits int32
	for i := 2; i <= c.Count(); i++ {
		bits |= 1 << c.Ref(i)
	}
	return bits
}

// GetUserAdmin(int client): a client with admin flags is an admin whose
// AdminId is its index; any other is INVALID_ADMIN_ID.
func (n *clientNatives) getUserAdmin(c vm.Call) int32 {
	cl := n.connected(c, 1)
	if cl.flags == 0 {
		return -1
	}
	return int32(cl.index)
}

// admin returns the client the AdminId argument arg names, raising an error
// unless it is an admin.
func (n *clientNatives) admin(c vm.Call, arg int) *client {
	cl := n.s.clients[c.Int(arg)]
	if cl == nil || cl.flags == 0 {
		c.Throw("Invalid AdminId %d", c.Int(arg))
	}
	return cl
}

// GetAdminFlags(AdminId id, AdmAccessMode mode)
func (n *clientNatives) getAdminFlags(c vm.Call) int32 {
	return n.admin(c, 1).flags
}

// GetAdminFlag(AdminId id, AdminFlag flag, AdmAccessMode mode=Access_Effective)
func (n *clientNatives) getAdminFlag(c vm.Call) int32 {
	return vm.Bool(n.admin(c, 1).flags&(1<<c.Arg(2)) != 0)
}

// CheckCommandAccess(int client, const char[] command, int flags, bool override_only=false):
// whether the client has all of flags, or root; the console always has
// access and a slot with no client never does.
func (n *clientNatives) checkCommandAccess(c vm.Call) int32 {
	return vm.Bool(n.s.hasAccess(c.Int(1), c.Arg(3)))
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
	n.s.message(n.inGame(c, 1).index, MessageChat, n.s.formatter.format(c, 2))
	return 0
}

// PrintCenterText(int client, const char[] format, any ...)
func (n *clientNatives) printCenterText(c vm.Call) int32 {
	n.s.message(n.inGame(c, 1).index, MessageCenter, n.s.formatter.format(c, 2))
	return 0
}

// PrintHintText(int client, const char[] format, any ...)
func (n *clientNatives) printHintText(c vm.Call) int32 {
	n.s.message(n.inGame(c, 1).index, MessageHint, n.s.formatter.format(c, 2))
	return 0
}

// PrintToConsole(int client, const char[] format, any ...): client 0 is the server console.
func (n *clientNatives) printToConsole(c vm.Call) int32 {
	if c.Int(1) == 0 {
		n.s.print(n.s.formatter.format(c, 2))
		return 0
	}
	n.s.message(n.connected(c, 1).index, MessageConsole, n.s.formatter.format(c, 2))
	return 0
}

// GetMaxClients() and GetMaxHumanPlayers(), which on TF2 is MaxClients too.
func (n *clientNatives) getMaxClients(c vm.Call) int32 {
	return int32(n.s.maxClients)
}

// GetClientSerial(int client) returns -1 for an empty slot.
func (n *clientNatives) getClientSerial(c vm.Call) int32 {
	if cl := n.s.clients[n.checkIndex(c, 1)]; cl != nil {
		return cl.serial
	}
	return -1
}

// GetClientFromSerial(int serial) returns 0 once the client it named has left.
func (n *clientNatives) getClientFromSerial(c vm.Call) int32 {
	serial := c.Arg(1)
	if cl := n.s.clients[int(serial&0xff)]; cl != nil && cl.serial == serial {
		return int32(cl.index)
	}
	return 0
}

// GetClientIP(int client, char[] ip, int maxlen, bool remport=true)
func (n *clientNatives) getClientIP(c vm.Call) int32 {
	ip := n.connected(c, 1).ip
	if c.Count() < 4 || c.Bool(4) {
		ip, _, _ = strings.Cut(ip, ":")
	}
	c.SetString(2, c.Arg(3), ip)
	return 1
}

// GetClientInfo(int client, const char[] key, char[] value, int maxlen) reads
// the client's convars, and its name for "name".
func (n *clientNatives) getClientInfo(c vm.Call) int32 {
	cl := n.connected(c, 1)
	key := c.String(2)
	value, ok := cl.conVars[key]
	if key == "name" {
		value, ok = cl.name, true
	}
	if !ok {
		return 0
	}
	c.SetString(3, c.Arg(4), value)
	return 1
}

// SetFakeClientConVar(int client, const char[] cvar, const char[] value)
func (n *clientNatives) setFakeClientConVar(c vm.Call) int32 {
	cl := n.connected(c, 1)
	if !cl.fake() {
		c.Throw("Client %d is not a fake client", cl.index)
	}
	cl.conVars[c.String(2)] = c.String(3)
	return 1
}

// CreateFakeClient(const char[] name) connects a bot, which needs a map
// running, and returns 0 when the server is full.
func (n *clientNatives) createFakeClient(c vm.Call) int32 {
	if !n.s.mapRunning {
		c.Throw("Cannot create fakeclient when no map is active")
	}
	index, err := n.s.connectClient(c.String(1), ClientBot, 0)
	if err != nil {
		return 0
	}
	return int32(index)
}

// GetClientAuthString(int client, char[] auth, int maxlen, bool validate=true)
// gives the Steam2 ID, "BOT" for a fake client.
func (n *clientNatives) getClientAuthString(c vm.Call) int32 {
	cl := n.connected(c, 1)
	auth, _ := cl.authID(authIDSteam2)
	c.SetString(2, c.Arg(3), auth)
	return 1
}

// prop returns property name of the player entity of the in-game client argument 1.
func (n *clientNatives) prop(c vm.Call, name string) any {
	return n.s.entities.get(n.inGame(c, 1).index).props[name]
}

// intProp returns integer property name of the client's player entity.
func (n *clientNatives) intProp(c vm.Call, name string) int32 {
	value, _ := n.prop(c, name).(int32)
	return value
}

// vectorProp writes vector property name of the client's player entity to argument 2.
func (n *clientNatives) vectorProp(c vm.Call, name string) int32 {
	value, _ := n.prop(c, name).([3]float32)
	c.SetArray(2, []int32{vm.Float(value[0]), vm.Float(value[1]), vm.Float(value[2])})
	return 1
}

// GetClientHealth(int client) reads m_iHealth.
func (n *clientNatives) getClientHealth(c vm.Call) int32 { return n.intProp(c, healthProp) }

// GetClientArmor(int client) reads m_ArmorValue.
func (n *clientNatives) getClientArmor(c vm.Call) int32 { return n.intProp(c, armorProp) }

// GetClientFrags(int client) reads m_iFrags.
func (n *clientNatives) getClientFrags(c vm.Call) int32 { return n.intProp(c, fragsProp) }

// GetClientDeaths(int client) reads m_iDeaths.
func (n *clientNatives) getClientDeaths(c vm.Call) int32 { return n.intProp(c, deathsProp) }

// GetClientModel(int client, char[] model, int maxlen) reads m_ModelName.
func (n *clientNatives) getClientModel(c vm.Call) int32 {
	value, _ := n.prop(c, modelProp).(string)
	c.SetString(2, c.Arg(3), value)
	return 1
}

// GetClientWeapon(int client, char[] weapon, int maxlen) gives the classname
// of the entity m_hActiveWeapon holds, "" for none.
func (n *clientNatives) getClientWeapon(c vm.Call) int32 {
	classname := ""
	if index, ok := n.prop(c, activeWeaponProp).(int32); ok {
		if weapon := n.s.entities.get(int(index)); weapon != nil {
			classname = weapon.classname
		}
	}
	c.SetString(2, c.Arg(3), classname)
	return 1
}

// GetClientAbsOrigin(int client, float vec[3]) reads m_vecOrigin.
func (n *clientNatives) getClientAbsOrigin(c vm.Call) int32 { return n.vectorProp(c, originProp) }

// GetClientAbsAngles(int client, float ang[3]) reads m_angRotation.
func (n *clientNatives) getClientAbsAngles(c vm.Call) int32 { return n.vectorProp(c, anglesProp) }

// GetClientMins(int client, float vec[3]) reads m_vecMins.
func (n *clientNatives) getClientMins(c vm.Call) int32 { return n.vectorProp(c, minsProp) }

// GetClientMaxs(int client, float vec[3]) reads m_vecMaxs.
func (n *clientNatives) getClientMaxs(c vm.Call) int32 { return n.vectorProp(c, maxsProp) }

// IsClientObserver(int client): m_iObserverMode is not OBS_MODE_NONE.
func (n *clientNatives) isClientObserver(c vm.Call) int32 {
	return vm.Bool(n.intProp(c, observerModeProp) != 0)
}

// human returns the connected human client argument 1 names, raising
// SourceMod's error for a bot, which has no network channel.
func (n *clientNatives) human(c vm.Call) *client {
	cl := n.connected(c, 1)
	if cl.fake() {
		c.Throw("Client %d is a bot", cl.index)
	}
	return cl
}

// GetClientTime(int client) returns the seconds since the client connected.
func (n *clientNatives) getClientTime(c vm.Call) int32 {
	return vm.Float(n.s.gameTime - n.human(c).connectedAt)
}

// GetClientDataRate(int client) reads the client's rate convar.
func (n *clientNatives) getClientDataRate(c vm.Call) int32 {
	return n.s.formatter.atoi(n.human(c).conVars[rateConVar])
}

// IsClientTimingOut(int client): the fake network never times out.
func (n *clientNatives) isClientTimingOut(c vm.Call) int32 {
	n.human(c)
	return 0
}

// GetClientLatency, GetClientAvgLatency, GetClientAvgLoss, GetClientAvgChoke,
// GetClientAvgData and GetClientAvgPackets(int client, NetFlow flow): the
// fake network is perfect, so every statistic is 0.
func (n *clientNatives) getClientNetStat(c vm.Call) int32 {
	n.human(c)
	return vm.Float(0)
}
