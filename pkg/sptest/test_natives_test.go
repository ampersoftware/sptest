package sptest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTestNatives_DriveTheServer(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
#include <sdktools>
int g_Fired;
public void OnPluginStart()
{
	HookEvent("player_death", OnDeath);
	CreateTimer(1.0, OnTimer);
	CreateConVar("sm_test", "1").AddChangeHook(OnChanged);
}
public void OnEntityCreated(int entity, const char[] classname)
{
	if (StrEqual(classname, "func_smokevolume")) RemoveEntity(entity);
}
void OnDeath(Event event, const char[] name, bool dontBroadcast) { PrintToServer("death %d %s", event.GetInt("userid"), name); }
Action OnTimer(Handle timer) { g_Fired++; return Plugin_Continue; }
void OnChanged(ConVar convar, const char[] oldValue, const char[] newValue) { PrintToServer("changed %s", newValue); }
public void OnMapStart() { char map[32]; GetCurrentMap(map, sizeof(map)); PrintToServer("map %s", map); }

public void Test_Natives()
{
	int entity = CreateEntity("func_smokevolume");
	CreateEntity("prop_dynamic");
	CreateEntity("prop_dynamic");
	Assert(entity > MaxClients);
	AssertEntityExists("func_smokevolume");
	Wait();
	AssertEntityDoesntExist("func_smokevolume");
	AssertEntityCount("prop_dynamic", 2);

	Event event = CreateEvent("player_death");
	event.SetInt("userid", 4);
	event.Fire();
	AssertOutputContains("death 4 player_death");

	AssertEquals(0, g_Fired);
	Advance(1.5);
	AssertEquals(1, g_Fired);

	SetConVar("sm_test", "2");
	AssertOutputContains("changed 2");
	AssertConVar("sm_test", "2");

	StartMap("cp_dustbowl");
	AssertOutputContains("map cp_dustbowl");

	AssertFloatEquals(0.5, 0.50001);
	AssertStrEquals("a", "a");
}
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Natives"); !result.Passed() {
		t.Errorf("Run() = %v, want a pass", result.Err)
	}
}

func TestTestNatives_AssertionsFailWithWhatTheyExpected(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_Assert() { Assert(false, "custom %d", 1); }
public void Test_FloatEquals() { AssertFloatEquals(1.0, 1.5); }
public void Test_StrEquals() { AssertStrEquals("a", "b"); }
public void Test_EntityExists() { AssertEntityExists("prop_dynamic"); }
public void Test_EntityCount() { AssertEntityCount("prop_dynamic", 1); }
public void Test_ConVar() { AssertConVar("missing", "1"); }
public void Test_Output() { AssertOutputContains("hello"); }
public void Test_FailState() { AssertFailState(); }
public void Test_Fail() { Fail("gave up on %s", "this"); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"Test_Assert":       "custom 1: expected the condition to be true",
		"Test_FloatEquals":  "expected 1, got 1.5",
		"Test_StrEquals":    `expected "a", got "b"`,
		"Test_EntityExists": `expected an entity "prop_dynamic" to exist, found none`,
		"Test_EntityCount":  `expected 1 entities "prop_dynamic", found 0`,
		"Test_ConVar":       `expected convar "missing" to be "1", but it does not exist`,
		"Test_Output":       `expected output containing "hello"`,
		"Test_FailState":    "expected the plugin to call SetFailState, but it did not",
		"Test_Fail":         "gave up on this",
	}

	for name, message := range want {
		result := suite.Run(name)
		if result.Passed() || !strings.Contains(result.Err.Error(), message) {
			t.Errorf("Run(%s) = %v, want %q", name, result.Err, message)
		}
	}
}

func TestTestNatives_WarnPassesTheTestWithTheMessage(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_Warns() { Warn("skipped %d checks", 2); Assert(true); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	result := suite.Run("Test_Warns")

	if !result.Warned() || len(result.Warnings) != 1 || result.Warnings[0] != "skipped 2 checks" {
		t.Errorf("Run() = %+v, want a pass warning %q", result, "skipped 2 checks")
	}
}

func TestTestNatives_DriveClientsCommandsDamageAndDetours(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
#include <sdktools>
#include <sdkhooks>
#include <tf2_stocks>
#include <dhooks>
native bool TF2Attrib_SetByName(int iEntity, const char[] strAttrib, float flValue);

int g_Golden = -1;
bool Fake_SetByName(int iEntity, const char[] strAttrib, float flValue)
{
	if (StrEqual(strAttrib, "golden") && flValue == 1.0) g_Golden = iEntity;
	return true;
}

public void OnPluginStart()
{
	AddCommandListener(OnJoinTeam, "jointeam");
	RegAdminCmd("sm_reload", OnReload, ADMFLAG_CONFIG);
	DynamicDetour.FromConf(new GameData("test"), "PointIsWithin").Enable(Hook_Pre, OnPointIsWithin);
}
public void OnClientPutInServer(int client)
{
	if (IsFakeClient(client))
	{
		SetClientName(client, "Engineer Bot");
		TF2_ChangeClientTeam(client, TFTeam_Red);
	}
}
public Action OnJoinTeam(int client, const char[] command, int argc)
{
	PrintToChatAll("%N tried to switch teams", client);
	return Plugin_Handled;
}
public Action OnReload(int client, int args) { ReplyToCommand(client, "[EngiPVE] reloaded"); return Plugin_Handled; }
public void OnEntityCreated(int entity, const char[] classname)
{
	if (StrEqual(classname, "obj_attachment_sapper")) SDKHook(entity, SDKHook_OnTakeDamage, OnSapperDamage);
	if (StrEqual(classname, "team_round_timer")) { SetVariantInt(42); AcceptEntityInput(entity, "SetTime"); }
	if (StrEqual(classname, "tf_weapon_wrench") && GetRandomInt(1, 100) == 1) TF2Attrib_SetByName(entity, "golden", 1.0);
}
public Action OnSapperDamage(int victim, int &attacker, int &inflictor, float &damage, int &damagetype)
{
	if (TF2_GetClientTeam(attacker) != TFTeam_Red) return Plugin_Continue;
	damage = 9999.0;
	return Plugin_Changed;
}
MRESReturn OnPointIsWithin(int entity, DHookReturn ret, DHookParam params)
{
	ret.Value = LoadFromAddress(GetEntityAddress(entity) + view_as<Address>(16), NumberType_Int32) == 2;
	return MRES_Supercede;
}

public void Test_ClientsAndCommands()
{
	int bot = ConnectClient("bot", ClientKind_Bot);
	int human = ConnectClient("Alice");
	char name[32];
	GetClientName(bot, name, sizeof(name));
	AssertStrEquals("Engineer Bot", name);
	AssertEquals(TFTeam_Red, TF2_GetClientTeam(bot));
	AssertCalled("ChangeClientTeam(1, 2)");

	RunCommand(human, "jointeam %s", "blue");
	AssertOutputContains("[chat #2] Alice tried to switch teams");
	RunCommand(0, "sm_reload");
	AssertOutputContains("[EngiPVE] reloaded");

	DisconnectClient(human);
	Assert(!IsClientInGame(human));
}

public void Test_DamageInputsAndAttributes()
{
	int red = ConnectClient("bot", ClientKind_Bot);
	int sapper = CreateEntity("obj_attachment_sapper");
	AssertFloatEquals(9999.0, DamageEntity(sapper, red, 10.0));

	AssertEntityInput(CreateEntity("team_round_timer"), "SetTime", "42");

	MockNative("TF2Attrib_SetByName", Fake_SetByName);
	ForceRandomInt(1);
	int golden = CreateEntity("tf_weapon_wrench");
	ForceRandomInt(2);
	CreateEntity("tf_weapon_wrench");
	AssertEquals(golden, g_Golden);
	AssertNativeCalled("TF2Attrib_SetByName", 1);
	AssertNotCalled("TF2_RespawnPlayer");
}

public void Test_Detour()
{
	int room = CreateEntity("func_respawnroom");
	StoreToAddress(GetEntityAddress(room) + view_as<Address>(16), 2, NumberType_Int32);
	float point[3] = {1.0, 2.0, 3.0};
	any within;
	AssertEquals(MRES_Supercede, CallDetour("PointIsWithin", within, room, point));
	Assert(within);
}
`, `{"gameRoot": "."}`)
	gamedata := `"Games" { "tf" {
		"Signatures" { "PointIsWithin" { "linux" "@sym" } }
		"Functions" { "PointIsWithin" {
			"signature" "PointIsWithin" "callconv" "thiscall" "return" "bool" "this" "entity"
			"arguments" { "point" { "type" "vectorptr" } }
		} }
	} }`
	if err := os.MkdirAll(filepath.Join(filepath.Dir(path), "gamedata"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "gamedata", "test.txt"), []byte(gamedata), 0o644); err != nil {
		t.Fatal(err)
	}
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range suite.Tests() {
		if result := suite.Run(name); !result.Passed() {
			t.Errorf("Run(%s) = %v, want a pass", name, result.Err)
		}
	}
}

func TestTestNatives_SetGameRootLetsATestRemoveTheConfig(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void BeforePluginStart() { SetGameRoot("missing"); }
public void OnPluginStart()
{
	char path[PLATFORM_MAX_PATH];
	BuildPath(Path_SM, path, sizeof(path), "configs/engipve.cfg");
	KeyValues kv = new KeyValues("EngiPVE");
	if (!kv.ImportFromFile(path)) SetFailState("could not read %s", "configs/engipve.cfg");
}
public void Test_FailsWithoutItsConfig() { AssertFailState("could not read configs/engipve.cfg"); }
`, `{"gameRoot": "."}`)
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_FailsWithoutItsConfig"); !result.Passed() {
		t.Errorf("Run() = %v, want a pass", result.Err)
	}
}

func TestTestNatives_NewAssertionsFailWithWhatTheyExpected(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_EntityInput() { AssertEntityInput(CreateEntity("team_round_timer"), "SetTime", "42"); }
public void Test_Called() { AssertCalled("SDKCall"); }
public void Test_Detour() { any value; CallDetour("Missing", value); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"Test_EntityInput": "to receive input SetTime(42)",
		"Test_Called":      `expected a call containing "SDKCall"`,
		"Test_Detour":      `the plugin has not created a detour of "Missing"`,
	}

	for name, message := range want {
		result := suite.Run(name)
		if result.Passed() || !strings.Contains(result.Err.Error(), message) {
			t.Errorf("Run(%s) = %v, want %q", name, result.Err, message)
		}
	}
}

func TestTestNatives_MockStubAndSpyStandInForNatives(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
native bool SteamWorks_GetPublicIP(int ipaddr[4]);
native bool SteamWorks_SetGameDescription(const char[] description);
native bool SteamWorks_IsConnected();

int g_Ip[4];
char g_Description[64];

public void OnPluginStart()
{
	if (SteamWorks_IsConnected() && SteamWorks_GetPublicIP(g_Ip))
	{
		SteamWorks_SetGameDescription("Testing");
	}
}

bool Fake_GetPublicIP(int ipaddr[4])
{
	ipaddr = {127, 0, 0, 1};
	return true;
}

bool Fake_SetGameDescription(const char[] description)
{
	strcopy(g_Description, sizeof(g_Description), description);
	return true;
}

public void BeforePluginStart()
{
	StubNative("SteamWorks_IsConnected", true);
	MockNative("SteamWorks_GetPublicIP", Fake_GetPublicIP);
	MockNative("SteamWorks_SetGameDescription", Fake_SetGameDescription);
	SpyNative("strcopy");
}

public void Test_Doubles()
{
	AssertEquals(127, g_Ip[0]);
	AssertEquals(1, g_Ip[3]);
	AssertStrEquals("Testing", g_Description);
	AssertNativeCalled("SteamWorks_IsConnected", 1);
	AssertNativeCalled("SteamWorks_SetGameDescription");
	AssertNativeCalled("strcopy", 1);
	AssertEquals(1, NativeCalls("SteamWorks_GetPublicIP"));
}

public void Test_StubDefaultsToZero()
{
	StubNative("SteamWorks_IsConnected");
	Assert(!SteamWorks_IsConnected());
}

public void Test_NotCalledFails() { AssertNativeNotCalled("SteamWorks_IsConnected"); }
public void Test_CalledTimesFails() { AssertNativeCalled("SteamWorks_IsConnected", 3); }
public void Test_UnknownNative() { StubNative("SteamWorks_Misspelt"); }
public void Test_UncountedNative() { NativeCalls("AssertEquals"); }
bool Fake_Fails(const char[] description) { Fail("no description expected"); return false; }
public void Test_FakeFailureFailsTheTest()
{
	MockNative("SteamWorks_SetGameDescription", Fake_Fails);
	SteamWorks_SetGameDescription("x");
}
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"Test_Doubles", "Test_StubDefaultsToZero"} {
		if result := suite.Run(name); !result.Passed() {
			t.Errorf("Run(%s) = %v, want a pass", name, result.Err)
		}
	}
	want := map[string]string{
		"Test_NotCalledFails":          "expected SteamWorks_IsConnected not to be called, got 1 calls",
		"Test_CalledTimesFails":        "expected SteamWorks_IsConnected to be called 3 times, got 1",
		"Test_UnknownNative":           `the plugin does not use a native called "SteamWorks_Misspelt"`,
		"Test_UncountedNative":         "calls to AssertEquals are not counted",
		"Test_FakeFailureFailsTheTest": "no description expected",
	}
	for name, message := range want {
		result := suite.Run(name)
		if result.Passed() || !strings.Contains(result.Err.Error(), message) {
			t.Errorf("Run(%s) = %v, want %q", name, result.Err, message)
		}
	}
}

func TestTestNatives_SpyNativeFailsForAnUnimplementedNative(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
native void Connect_Unbound();
public void Test_Spy() { SpyNative("Connect_Unbound"); Connect_Unbound(); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	result := suite.Run("Test_Spy")

	if result.Passed() || !strings.Contains(result.Err.Error(), "Connect_Unbound is not implemented") {
		t.Errorf("Run() = %v, want SpyNative to fail for an unbound native", result.Err)
	}
}

func TestTestNatives_MockNativeIfUsedSkipsNativesThePluginDoesNotUse(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
native int Used();
int Fake() { return 5; }
public void Test_IfUsed()
{
	Assert(MockNativeIfUsed("Used", Fake));
	Assert(!MockNativeIfUsed("Unused", Fake));
	AssertEquals(5, Used());
}
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_IfUsed"); !result.Passed() {
		t.Errorf("Run() = %v, want a pass", result.Err)
	}
}

func TestTestNatives_AddLibraryMakesLibraryExistTrue(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
bool g_Loaded;
public void OnPluginStart() { g_Loaded = LibraryExists("SteamWorks"); }
public void BeforePluginStart() { AddLibrary("SteamWorks"); }
public void Test_Library() { Assert(g_Loaded); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Library"); !result.Passed() {
		t.Errorf("Run() = %v, want a pass", result.Err)
	}
}

func TestTestNatives_ShippedFakesStandInForTheirExtensions(t *testing.T) {
	path := writeSource(t, `
#include <sdktools>
#include <tf2attributes>
#include <tf_econ_data>
#include <tf2items>

// the plugin: compiled against the real includes only
public void OnClientPutInServer(int client)
{
	if (!LibraryExists("tf2attributes") || !LibraryExists("tf_econ_data") || !LibraryExists("TF2Items")) return;

	char classname[64];
	TF2Econ_GetItemClassName(9, classname, sizeof(classname));
	TF2Econ_TranslateWeaponEntForClass(classname, sizeof(classname), TFClass_Engineer);

	Handle item = TF2Items_CreateItem(OVERRIDE_ALL);
	TF2Items_SetClassname(item, classname);
	TF2Items_SetItemIndex(item, 9);
	TF2Items_SetQuality(item, 6);
	TF2Items_SetNumAttributes(item, 1);
	TF2Items_SetAttribute(item, 0, 2025, 3.0);
	int weapon = TF2Items_GiveNamedItem(client, item);
	delete item;
	EquipPlayerWeapon(client, weapon);

	TF2Attrib_SetByName(weapon, "damage bonus", 1.5);
	TF2Attrib_SetByDefIndex(weapon, 2025, 3.0);
	Address attribute = TF2Attrib_GetByName(weapon, "damage bonus");
	TF2Attrib_SetValue(attribute, TF2Attrib_GetValue(attribute) * 2.0);
	TF2Attrib_RemoveByName(weapon, "missing");
}

#include <sptest>
#include <sptest/tf2attributes>
#include <sptest/tf_econ_data>
#include <sptest/tf2items>

public void BeforePluginStart()
{
	TF2EconFake_DefineItem(9, "tf_weapon_shotgun", 1, "Engineer's Shotgun");
	DefineItem(9, 0);
	TF2AttribFake_DefineAttribute(2025, "killstreak tier");
}

public void Test_Fakes()
{
	int client = ConnectClient("Engie");
	int weapon = GetPlayerWeaponSlot(client, 0);

	char classname[64];
	GetEntityClassname(weapon, classname, sizeof(classname));
	AssertStrEquals("tf_weapon_shotgun_primary", classname);
	AssertEquals(6, GetEntProp(weapon, Prop_Send, "m_iEntityQuality"));
	AssertEquals(client, GetEntPropEnt(weapon, Prop_Send, "m_hOwnerEntity"));

	float value;
	Assert(TF2ItemsFake_GetAttribute(weapon, 2025, value));
	AssertFloatEquals(3.0, value);

	AssertFloatEquals(3.0, TF2AttribFake_Get(weapon, "damage bonus"));
	AssertFloatEquals(3.0, TF2AttribFake_Get(weapon, "Killstreak Tier"));
	Assert(!TF2AttribFake_Has(weapon, "missing"));
	AssertNativeCalled("TF2Items_GiveNamedItem", 1);
}

public void Test_BadAddressRaisesAnError()
{
	TF2Attrib_GetValue(Address_Null);
}
`, `{"includes": [
	"https://raw.githubusercontent.com/FlaminSarge/tf2attributes/master/scripting/include/tf2attributes.inc",
	"https://raw.githubusercontent.com/nosoop/SM-TFEconData/master/scripting/include/tf_econ_data.inc",
	"https://raw.githubusercontent.com/asherkin/TF2Items/master/pawn/tf2items.inc"
]}`)
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_Fakes"); !result.Passed() {
		t.Errorf("Run(Test_Fakes) = %v, want a pass", result.Err)
	}
	if result := suite.Run("Test_BadAddressRaisesAnError"); result.Passed() || !strings.Contains(result.Err.Error(), "invalid attribute address") {
		t.Errorf("Run(Test_BadAddressRaisesAnError) = %v, want the fake's error", result.Err)
	}
}
