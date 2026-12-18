package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

const (
	// CS_TEAM_T and CS_TEAM_CT, the teams that keep a score.
	csTeamT  int32 = 2
	csTeamCT int32 = 3
)

func newCStrikeNatives(s *server) *cstrikeNatives {
	return &cstrikeNatives{s: s}
}

// cstrikeNatives implements the natives of the CS Tools extension that ships
// with SourceMod (cstrike.inc), bound on Counter-Strike: Source and CS:GO.
// Calls that change the game are recorded; clan tags, team scores, MVPs,
// contribution scores and assists are kept so the getters read them back.
// The weapon ID and price natives need the game's weapon data, so they stay
// unbound: tests stand in for them with MockNative and StubNative.
type cstrikeNatives struct {
	s *server
}

func (n *cstrikeNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"CS_RespawnPlayer":              n.respawnPlayer,
		"CS_SwitchTeam":                 n.switchTeam,
		"CS_DropWeapon":                 n.dropWeapon,
		"CS_TerminateRound":             n.terminateRound,
		"CS_UpdateClientModel":          n.updateClientModel,
		"CS_GetClientClanTag":           n.getClientClanTag,
		"CS_SetClientClanTag":           n.setClientClanTag,
		"CS_GetTeamScore":               n.getTeamScore,
		"CS_SetTeamScore":               n.setTeamScore,
		"CS_GetMVPCount":                n.getMVPCount,
		"CS_SetMVPCount":                n.setMVPCount,
		"CS_GetClientContributionScore": n.csgoOnly("GetClientContributionScore", n.getContributionScore),
		"CS_SetClientContributionScore": n.csgoOnly("SetClientContributionScore", n.setContributionScore),
		"CS_GetClientAssists":           n.csgoOnly("GetClientAssists", n.getAssists),
		"CS_SetClientAssists":           n.csgoOnly("SetClientAssists", n.setAssists),
	}
}

// csgoOnly wraps a native that only CS:GO has, raising the extension's error
// on Counter-Strike: Source.
func (n *cstrikeNatives) csgoOnly(name string, fn vm.NativeFunc) vm.NativeFunc {
	return func(c vm.Call) int32 {
		if n.s.game.engine != engineCSGO {
			c.Throw("%s is not supported on this game", name)
		}
		return fn(c)
	}
}

// player returns the in-game client argument arg names, raising the
// extension's error otherwise.
func (n *cstrikeNatives) player(c vm.Call, arg int) *client {
	index := c.Int(arg)
	cl := n.s.clients[index]
	if index < 1 || index > n.s.maxClients || cl == nil || !cl.inGame {
		c.Throw("Client index %d is not valid", index)
	}
	return cl
}

// team checks argument arg is CS_TEAM_T or CS_TEAM_CT.
func (n *cstrikeNatives) team(c vm.Call, arg int) int32 {
	team := c.Arg(arg)
	if team != csTeamT && team != csTeamCT {
		c.Throw("Invalid team index passed (%d).", team)
	}
	return team
}

// CS_RespawnPlayer(int client) brings the player back alive.
func (n *cstrikeNatives) respawnPlayer(c vm.Call) int32 {
	cl := n.player(c, 1)
	n.s.entities.get(cl.index).props[lifeStateProp] = lifeAlive
	n.s.record("CS_RespawnPlayer", cl.index)
	return 0
}

// CS_SwitchTeam(int client, int team) moves the player to team without killing them.
func (n *cstrikeNatives) switchTeam(c vm.Call) int32 {
	cl := n.player(c, 1)
	n.s.entities.get(cl.index).props[teamProp] = c.Arg(2)
	n.s.record("CS_SwitchTeam", cl.index, c.Arg(2))
	return 0
}

// CS_DropWeapon(int client, int weaponIndex, bool toss, bool blockhook=false)
// takes the weapon off the client. Unless blockhook is set,
// CS_OnCSWeaponDrop runs first and can stop it.
func (n *cstrikeNatives) dropWeapon(c vm.Call) int32 {
	cl := n.player(c, 1)
	weapon := n.s.entities.resolve(c.Arg(2))
	if weapon == nil {
		c.Throw("Weapon index %d is not valid", c.Int(2))
	}
	if owner, _ := weapon.props["m_hOwnerEntity"].(int32); owner != int32(cl.index) {
		c.Throw("Weapon %d is not owned by client %d", weapon.index, cl.index)
	}
	if !c.Bool(4) && n.s.forward("CS_OnCSWeaponDrop", int32(cl.index), int32(weapon.index), false) >= pluginHandled {
		return 0
	}
	if slot := cl.slotOf(weapon.index); slot >= 0 {
		delete(cl.weapons, slot)
	}
	weapon.props["m_hOwnerEntity"] = int32(-1)
	n.s.record("CS_DropWeapon", cl.index, weapon.index, c.Bool(3))
	return 0
}

// CS_TerminateRound(float delay, CSRoundEndReason reason, bool blockhook=false)
// ends the round. Unless blockhook is set, CS_OnTerminateRound runs first:
// Plugin_Changed takes the delay and reason it set, Plugin_Handled stops it.
func (n *cstrikeNatives) terminateRound(c vm.Call) int32 {
	delay, reason := c.Float(1), c.Arg(2)
	if !c.Bool(3) {
		newDelay, newReason := delay, reason
		switch result := n.s.forward("CS_OnTerminateRound", &newDelay, &newReason); {
		case result >= pluginHandled:
			return 0
		case result == pluginChanged:
			delay, reason = newDelay, newReason
		}
	}
	n.s.record("CS_TerminateRound", delay, reason)
	return 0
}

// CS_UpdateClientModel(int client) gives the player their team's model again.
func (n *cstrikeNatives) updateClientModel(c vm.Call) int32 {
	n.s.record("CS_UpdateClientModel", n.player(c, 1).index)
	return 0
}

// CS_GetClientClanTag(int client, char[] buffer, int size)
func (n *cstrikeNatives) getClientClanTag(c vm.Call) int32 {
	return c.SetString(2, c.Arg(3), n.player(c, 1).clanTag)
}

// CS_SetClientClanTag(int client, const char[] tag)
func (n *cstrikeNatives) setClientClanTag(c vm.Call) int32 {
	n.player(c, 1).clanTag = c.String(2)
	return 0
}

// CS_GetTeamScore(int team)
func (n *cstrikeNatives) getTeamScore(c vm.Call) int32 {
	return n.s.teamScores[n.team(c, 1)]
}

// CS_SetTeamScore(int team, int value)
func (n *cstrikeNatives) setTeamScore(c vm.Call) int32 {
	n.s.teamScores[n.team(c, 1)] = c.Arg(2)
	return 0
}

// CS_GetMVPCount(int client)
func (n *cstrikeNatives) getMVPCount(c vm.Call) int32 { return n.player(c, 1).mvps }

// CS_SetMVPCount(int client, int value)
func (n *cstrikeNatives) setMVPCount(c vm.Call) int32 {
	n.player(c, 1).mvps = c.Arg(2)
	return 0
}

// CS_GetClientContributionScore(int client)
func (n *cstrikeNatives) getContributionScore(c vm.Call) int32 { return n.player(c, 1).contribution }

// CS_SetClientContributionScore(int client, int value)
func (n *cstrikeNatives) setContributionScore(c vm.Call) int32 {
	n.player(c, 1).contribution = c.Arg(2)
	return 0
}

// CS_GetClientAssists(int client)
func (n *cstrikeNatives) getAssists(c vm.Call) int32 { return n.player(c, 1).assists }

// CS_SetClientAssists(int client, int value)
func (n *cstrikeNatives) setAssists(c vm.Call) int32 {
	n.player(c, 1).assists = c.Arg(2)
	return 0
}
