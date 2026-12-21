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

func TestClientNatives_PrintMessagesToClientsAsMessages(t *testing.T) {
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

	want := []string{"chat #1: hello all", "chat #2: hello all", "hint #1: hint", "center #2: center", "console #1: console"}
	if got := messages(s); !slices.Equal(got, want) {
		t.Errorf("Messages() = %q, want %q", got, want)
	}
	if got, wantOutput := s.Output(), []string{"server"}; !slices.Equal(got, wantOutput) {
		t.Errorf("Output() = %q, want %q", got, wantOutput)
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

func TestClientNatives_SerialsStopNamingAClientThatLeft(t *testing.T) {
	s := loadServer(t, `
int g_Serial;
public void Remember(int client) { g_Serial = GetClientSerial(client); }
public void Recall() { PrintToServer("%d serial %d", GetClientFromSerial(g_Serial), GetClientSerial(1)); }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, _ := s.ConnectClient("Alice", ClientHuman, 0)
	if _, err := s.plugin.InvokeName("Remember", int32(client)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Recall"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisconnectClient(client); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Recall"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConnectClient("Bob", ClientHuman, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Recall"); err != nil {
		t.Fatal(err)
	}

	want := []string{"1 serial 1", "0 serial -1", "0 serial 257"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestClientNatives_AddressesInfoAndAuthStrings(t *testing.T) {
	s := loadServer(t, `
public void Describe(int client)
{
	char ip[32], port[32], info[32], auth[32];
	GetClientIP(client, ip, sizeof(ip));
	GetClientIP(client, port, sizeof(port), false);
	GetClientAuthString(client, auth, sizeof(auth));
	bool found = GetClientInfo(client, "cl_language", info, sizeof(info));
	PrintToServer("%s %s %s %d %s", ip, port, auth, found, info);
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	human, _ := s.ConnectClient("Alice", ClientHuman, 42)
	bot, _ := s.ConnectClient("Bot", ClientBot, 0)
	if err := s.SetClientConVar(human, "cl_language", "german"); err != nil {
		t.Fatal(err)
	}

	for _, client := range []int{human, bot} {
		if _, err := s.plugin.InvokeName("Describe", int32(client)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetClientIP(human, "10.0.0.1:1234"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Describe", int32(human)); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"192.0.2.1 192.0.2.1:27005 STEAM_1:0:21 1 german",
		"127.0.0.1 127.0.0.1 BOT 0 ",
		"10.0.0.1 10.0.0.1:1234 STEAM_1:0:21 1 german",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got := s.ClientIP(human); got != "10.0.0.1:1234" {
		t.Errorf("ClientIP() = %q, want 10.0.0.1:1234", got)
	}
}

func TestClientNatives_FakeClientsAreCreatedOnAMapAndTakeConVars(t *testing.T) {
	s := loadServer(t, `
public void Create()
{
	int bot = CreateFakeClient("Robot");
	SetFakeClientConVar(bot, "name", "Robot");
	char name[32], value[8];
	GetClientName(bot, name, sizeof(name));
	GetClientInfo(bot, "name", value, sizeof(value));
	PrintToServer("%d %s %d %s", bot, name, IsFakeClient(bot), value);
}
public void SetHuman(int client) { SetFakeClientConVar(client, "name", "x"); }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if _, err := s.plugin.InvokeName("Create"); err == nil || !strings.Contains(err.Error(), "no map is active") {
		t.Errorf("Create() without a map = %v, want the no map error", err)
	}
	if err := s.StartMap("ctf_2fort"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Create"); err != nil {
		t.Fatal(err)
	}
	human, _ := s.ConnectClient("Alice", ClientHuman, 0)
	if _, err := s.plugin.InvokeName("SetHuman", int32(human)); err == nil || !strings.Contains(err.Error(), "is not a fake client") {
		t.Errorf("SetFakeClientConVar(human) = %v, want the not a fake client error", err)
	}

	if got, want := s.Output(), []string{"1 Robot 1 Robot"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestClientNatives_PlayerInfoReadsThePlayerEntitysProperties(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void Describe(int client)
{
	int weapon = CreateEntityByName("tf_weapon_shotgun");
	SetEntProp(client, Prop_Send, "m_iHealth", 125);
	SetEntProp(client, Prop_Send, "m_ArmorValue", 5);
	SetEntProp(client, Prop_Data, "m_iFrags", 3);
	SetEntProp(client, Prop_Data, "m_iDeaths", 2);
	SetEntPropString(client, Prop_Data, "m_ModelName", "models/player/heavy.mdl");
	SetEntPropEnt(client, Prop_Send, "m_hActiveWeapon", weapon);
	SetEntPropVector(client, Prop_Send, "m_vecOrigin", view_as<float>({1.0, 2.0, 3.0}));
	SetEntPropVector(client, Prop_Send, "m_vecMaxs", view_as<float>({24.0, 24.0, 82.0}));
	SetEntProp(client, Prop_Send, "m_iObserverMode", 4);
	char model[64], classname[32];
	float origin[3], maxs[3];
	GetClientModel(client, model, sizeof(model));
	GetClientWeapon(client, classname, sizeof(classname));
	GetClientAbsOrigin(client, origin);
	GetClientMaxs(client, maxs);
	PrintToServer("%d %d %d %d %s %s", GetClientHealth(client), GetClientArmor(client), GetClientFrags(client),
		GetClientDeaths(client), model, classname);
	PrintToServer("%.0f %.0f %.0f %.0f %d", origin[0], origin[1], origin[2], maxs[2], IsClientObserver(client));
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, _ := s.ConnectClient("Alice", ClientHuman, 0)

	if _, err := s.plugin.InvokeName("Describe", int32(client)); err != nil {
		t.Fatal(err)
	}

	want := []string{"125 5 3 2 models/player/heavy.mdl tf_weapon_shotgun", "1 2 3 82 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestClientNatives_NetworkStatisticsAreForHumansOnly(t *testing.T) {
	s := loadServer(t, `
public void Describe(int client)
{
	PrintToServer("%.2f %d %d %.1f %.1f", GetClientTime(client), GetClientDataRate(client), IsClientTimingOut(client),
		GetClientLatency(client, NetFlow_Both), GetClientAvgLoss(client, NetFlow_Outgoing));
	PrintToServer("%d %d", GetMaxClients(), GetMaxHumanPlayers());
}
`, WithMaxClients(24))
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	human, _ := s.ConnectClient("Alice", ClientHuman, 0)
	bot, _ := s.ConnectClient("Bot", ClientBot, 0)
	if err := s.SetClientConVar(human, "rate", "80000"); err != nil {
		t.Fatal(err)
	}
	if err := s.Advance(1.5); err != nil {
		t.Fatal(err)
	}

	if _, err := s.plugin.InvokeName("Describe", int32(human)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Describe", int32(bot)); err == nil || !strings.Contains(err.Error(), "is a bot") {
		t.Errorf("Describe(bot) = %v, want the bot error", err)
	}

	if got, want := s.Output(), []string{"1.50 80000 0 0.0 0.0", "24 24"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestClientNatives_ReadAndChangeAdminFlags(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { RegConsoleCmd("sm_flags", OnFlags); }
public Action OnFlags(int client, int args)
{
	PrintToServer("%d %d", GetUserFlagBits(client), GetUserAdmin(client) == INVALID_ADMIN_ID);
	SetUserFlagBits(client, ADMFLAG_KICK);
	AddUserFlags(client, Admin_Ban, Admin_Slay);
	RemoveUserFlags(client, Admin_Kick);
	AdminId admin = GetUserAdmin(client);
	PrintToServer("%d %d %d %d", GetUserFlagBits(client) == (ADMFLAG_BAN | ADMFLAG_SLAY), admin == view_as<AdminId>(client),
		GetAdminFlags(admin, Access_Effective) == GetUserFlagBits(client), GetAdminFlag(admin, Admin_Kick));
	return Plugin_Handled;
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, err := s.ConnectClient("Alice", ClientHuman, 0)
	if err != nil {
		t.Fatal(err)
	}

	if err = s.RunCommand(client, "sm_flags"); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"0 1", "1 1 1 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, want := s.ClientFlags(client), 1<<3|1<<5; got != want {
		t.Errorf("ClientFlags() = %b, want %b", got, want)
	}
}

func TestClientNatives_RejectAdminIdsOfClientsWithoutFlags(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { GetAdminFlags(view_as<AdminId>(1), Access_Effective); }
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "Invalid AdminId 1") {
		t.Errorf("Start() = %v, want an invalid AdminId error", err)
	}
}

func TestClientNatives_CheckCommandAccessAgainstTheClientsFlags(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { RegConsoleCmd("sm_access", OnAccess); }
public Action OnAccess(int client, int args)
{
	PrintToServer("%d %d %d", CheckCommandAccess(client, "", 0), CheckCommandAccess(client, "", ADMFLAG_BAN),
		CheckCommandAccess(client, "", ADMFLAG_BAN | ADMFLAG_KICK));
	return Plugin_Handled;
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, err := s.ConnectClient("Alice", ClientHuman, 0)
	if err != nil {
		t.Fatal(err)
	}

	for _, flags := range []int{0, 1 << 3, 1 << 14} {
		if err = s.SetClientFlags(client, flags); err != nil {
			t.Fatal(err)
		}
		if err = s.RunCommand(client, "sm_access"); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.RunCommand(0, "sm_access"); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 0 0", "1 1 0", "1 1 1", "1 1 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
