package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestCStrikeNatives_AreOnlyBoundOnCounterStrike(t *testing.T) {
	for _, folder := range []string{"tf", "cstrike", "csgo", "left4dead2"} {
		s := loadServer(t, ``, WithGame(folder))
		natives := s.natives()

		_, cs := natives["CS_RespawnPlayer"]
		_, tf2 := natives["TF2_RespawnPlayer"]
		if want := folder == "cstrike" || folder == "csgo"; cs != want {
			t.Errorf("%s: CS_RespawnPlayer bound = %t, want %t", folder, cs, want)
		}
		if want := folder == "tf"; tf2 != want {
			t.Errorf("%s: TF2_RespawnPlayer bound = %t, want %t", folder, tf2, want)
		}
	}
}

func TestCStrikeNatives_RespawnSwitchTeamAndUpdateModelAreRecorded(t *testing.T) {
	s := loadServer(t, `
#include <cstrike>
public void OnClientPutInServer(int client)
{
	CS_RespawnPlayer(client);
	CS_SwitchTeam(client, CS_TEAM_CT);
	CS_UpdateClientModel(client);
	PrintToServer("%d %d", IsPlayerAlive(client), GetClientTeam(client));
}
`, WithGame("cstrike"))

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 3"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	want := []string{"CS_RespawnPlayer(1)", "CS_SwitchTeam(1, 3)", "CS_UpdateClientModel(1)"}
	if got := s.Calls(); !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestCStrikeNatives_TerminateRoundRunsTheForwardUnlessBlocked(t *testing.T) {
	s := loadServer(t, `
#include <cstrike>
int g_Calls;
public Action CS_OnTerminateRound(float &delay, CSRoundEndReason &reason)
{
	g_Calls++;
	if (g_Calls == 2)
	{
		delay = 3.0;
		reason = CSRoundEnd_Draw;
		return Plugin_Changed;
	}
	return g_Calls == 3 ? Plugin_Handled : Plugin_Continue;
}
public void OnPluginStart()
{
	CS_TerminateRound(5.0, CSRoundEnd_CTWin);
	CS_TerminateRound(5.0, CSRoundEnd_CTWin);
	CS_TerminateRound(5.0, CSRoundEnd_CTWin);
	CS_TerminateRound(1.5, CSRoundEnd_TerroristWin, true);
	PrintToServer("%d", g_Calls);
}
`, WithGame("csgo"))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"3"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want the forward run 3 times", got)
	}
	want := []string{"CS_TerminateRound(5, 7)", "CS_TerminateRound(3, 9)", "CS_TerminateRound(1.5, 8)"}
	if got := s.Calls(); !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestCStrikeNatives_DropWeaponRunsTheForwardAndTakesTheWeapon(t *testing.T) {
	s := loadServer(t, `
#include <cstrike>
#include <sdktools>
bool g_Block = true;
public Action CS_OnCSWeaponDrop(int client, int weapon, bool donated)
{
	PrintToServer("drop %d %d %d", client, weapon == GetPlayerWeaponSlot(client, 0), donated);
	return g_Block ? Plugin_Handled : Plugin_Continue;
}
public void OnClientPutInServer(int client)
{
	int weapon = CreateEntityByName("weapon_ak47");
	SetEntProp(weapon, Prop_Send, "m_iItemDefinitionIndex", 7);
	EquipPlayerWeapon(client, weapon);
	CS_DropWeapon(client, weapon, true);
	g_Block = false;
	CS_DropWeapon(client, weapon, false);
	PrintToServer("%d", GetPlayerWeaponSlot(client, 0));
}
`, WithGame("cstrike"))
	s.DefineItem(7, 0)

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"drop 1 1 0", "drop 1 1 0", "-1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got := s.Calls(); len(got) != 2 || got[1] != "CS_DropWeapon(1, 34, false)" {
		t.Errorf("Calls() = %q, want the equip, then the one drop that went through", got)
	}
}

func TestCStrikeNatives_ScoreboardValuesAreKept(t *testing.T) {
	s := loadServer(t, `
#include <cstrike>
public void OnClientPutInServer(int client)
{
	char tag[16];
	CS_SetClientClanTag(client, "[sp]");
	CS_GetClientClanTag(client, tag, sizeof(tag));
	CS_SetTeamScore(CS_TEAM_T, 4);
	CS_SetMVPCount(client, 2);
	CS_SetClientContributionScore(client, 30);
	CS_SetClientAssists(client, 5);
	PrintToServer("%s %d %d %d %d %d", tag, CS_GetTeamScore(CS_TEAM_T), CS_GetTeamScore(CS_TEAM_CT),
		CS_GetMVPCount(client), CS_GetClientContributionScore(client), CS_GetClientAssists(client));
}
`, WithGame("csgo"))

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"[sp] 4 0 2 30 5"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCStrikeNatives_RaiseTheExtensionsErrors(t *testing.T) {
	cases := []struct{ game, call, want string }{
		{"cstrike", "CS_GetClientAssists(1)", "GetClientAssists is not supported on this game"},
		{"cstrike", "CS_SetClientContributionScore(1, 2)", "SetClientContributionScore is not supported on this game"},
		{"csgo", "CS_RespawnPlayer(5)", "Client index 5 is not valid"},
		{"csgo", "CS_GetTeamScore(CS_TEAM_SPECTATOR)", "Invalid team index passed (1)."},
		{"csgo", "CS_DropWeapon(1, 500, false)", "Weapon index 500 is not valid"},
	}
	for _, c := range cases {
		s := loadServer(t, `
#include <cstrike>
public void OnClientPutInServer(int client) { `+c.call+`; }
`, WithGame(c.game))

		if _, err := s.ConnectClient("Bot", ClientBot, 0); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s on %s: ConnectClient() = %v, want an error containing %q", c.call, c.game, err, c.want)
		}
	}
}
