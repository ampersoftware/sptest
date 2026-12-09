package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestClientNatives_ReportNoClientsInGame(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	PrintToServer("%d %d %d", IsClientInGame(1), IsClientConnected(MaxClients), GetClientOfUserId(2));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"0 0 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestClientNatives_RejectClientsThatAreNotConnected(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { GetClientTeam(1); }
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "client 1 is not connected") {
		t.Errorf("Start() = %v, want a not connected error", err)
	}
}

func TestClientNatives_RejectInvalidClientIndexes(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { IsClientInGame(MaxClients + 1); }
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "is invalid") {
		t.Errorf("Start() = %v, want an invalid index error", err)
	}
}

func TestClientNatives_DescribeConnectedClients(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	for (int client = 1; client <= 3; client++)
	{
		char name[32], auth[32];
		GetClientName(client, name, sizeof(name));
		GetClientAuthId(client, AuthId_Steam3, auth, sizeof(auth));
		PrintToServer("%d %s %d %d %d %d %d %s %d %d", client, name, GetClientUserId(client), IsFakeClient(client),
			IsClientSourceTV(client), IsClientInGame(client), GetSteamAccountID(client), auth,
			GetClientOfUserId(GetClientUserId(client)), IsPlayerAlive(client));
	}
	PrintToServer("%d %d", GetClientCount(), GetClientOfUserId(99));
}
`)
	for _, connect := range []struct {
		name string
		kind ClientKind
		id   int
	}{{"Alice", ClientHuman, 42}, {"Bot", ClientBot, 0}, {"SourceTV", ClientSourceTV, 0}} {
		if _, err := s.ConnectClient(connect.name, connect.kind, connect.id); err != nil {
			t.Fatal(err)
		}
	}

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"1 Alice 2 0 0 1 42 [U:1:42] 1 0",
		"2 Bot 3 1 0 1 0  2 0",
		"3 SourceTV 4 1 1 1 0  3 0",
		"3 0",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestClientNatives_ChangeClientTeamAndSetClientNameUpdateTheClient(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnClientPutInServer(int client)
{
	ChangeClientTeam(client, 2);
	SetClientName(client, "Renamed");
	PrintToServer("%d %d %N", GetClientTeam(client), GetEntProp(client, Prop_Send, "m_iTeamNum"), client);
}
`)

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"2 2 Renamed"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got := s.ClientName(1); got != "Renamed" {
		t.Errorf("ClientName(1) = %q, want Renamed", got)
	}
	if got, want := s.Calls(), []string{"ChangeClientTeam(1, 2)"}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestClientNatives_KickClientDisconnectsAtTheEndOfTheFrame(t *testing.T) {
	s := loadServer(t, `
public void OnClientPutInServer(int client) { KickClient(client, "bye %d", client); }
public void OnClientDisconnect(int client) { PrintToServer("disconnect %d %d", client, IsClientInKickQueue(client)); }
`)
	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}
	if !s.IsClientInGame(1) {
		t.Fatal("client kicked before the frame ended")
	}

	if err := s.RunFrames(1); err != nil {
		t.Fatal(err)
	}

	if s.IsClientInGame(1) || s.IsValidEntity(1) {
		t.Error("client still in game after the frame")
	}
	if got, want := s.Output(), []string{"disconnect 1 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, want := s.Calls(), []string{`KickClient(1, "bye 1")`}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestClientNatives_PrintMessagesToClientsIntoTheOutput(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	PrintToChatAll("hello %s", "all");
	PrintHintText(1, "hint");
	PrintCenterText(2, "center");
	PrintToConsole(1, "console");
	PrintToConsole(0, "server");
}
`)
	for _, name := range []string{"Alice", "Bob"} {
		if _, err := s.ConnectClient(name, ClientHuman, 0); err != nil {
			t.Fatal(err)
		}
	}

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"[chat #1] hello all", "[chat #2] hello all", "[hint #1] hint", "[center #2] center", "[console #1] console", "server"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestClientNatives_EquipWeaponsIntoTheSlotOfTheirItem(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
#include <tf2_stocks>

public void OnClientPutInServer(int client)
{
	int weapon = CreateEntityByName("tf_weapon_wrench");
	SetEntProp(weapon, Prop_Send, "m_iItemDefinitionIndex", 7);
	PrintToServer("%d", GetPlayerWeaponSlot(client, 2));
	EquipPlayerWeapon(client, weapon);
	PrintToServer("%d %d", GetPlayerWeaponSlot(client, 2) == weapon, GetEntPropEnt(weapon, Prop_Send, "m_hOwnerEntity"));
	TF2_RemoveWeaponSlot(client, 2);
	PrintToServer("%d", GetPlayerWeaponSlot(client, 2));
}
`)
	s.DefineItem(7, 2)

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.RunFrames(1); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"-1", "1 1", "-1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got := s.Entities("tf_weapon_wrench"); len(got) != 0 {
		t.Errorf("wrench entities = %v after TF2_RemoveWeaponSlot, want none", got)
	}
}

func TestClientNatives_EquipPlayerWeaponNeedsTheItemDefined(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnClientPutInServer(int client) { EquipPlayerWeapon(client, CreateEntityByName("tf_weapon_wrench")); }
`)

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err == nil || !strings.Contains(err.Error(), "DefineItem") {
		t.Errorf("ConnectClient() = %v, want an error pointing at DefineItem", err)
	}
}
