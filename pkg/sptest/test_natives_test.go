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
	int entity = SPTest_CreateEntity("func_smokevolume");
	SPTest_CreateEntity("prop_dynamic");
	SPTest_CreateEntity("prop_dynamic");
	SPTest_Assert(entity > MaxClients);
	SPTest_AssertEntityExists("func_smokevolume");
	SPTest_Wait();
	SPTest_AssertEntityDoesntExist("func_smokevolume");
	SPTest_AssertEntityCount("prop_dynamic", 2);

	Event event = CreateEvent("player_death");
	event.SetInt("userid", 4);
	event.Fire();
	SPTest_AssertOutputContains("death 4 player_death");

	SPTest_AssertEquals(0, g_Fired);
	SPTest_Advance(1.5);
	SPTest_AssertEquals(1, g_Fired);

	SPTest_SetConVar("sm_test", "2");
	SPTest_AssertOutputContains("changed 2");
	SPTest_AssertConVar("sm_test", "2");

	SPTest_StartMap("cp_dustbowl");
	SPTest_AssertOutputContains("map cp_dustbowl");

	SPTest_AssertFloatEquals(0.5, 0.50001);
	SPTest_AssertStrEquals("a", "a");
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
public void Test_Assert() { SPTest_Assert(false, "custom %d", 1); }
public void Test_FloatEquals() { SPTest_AssertFloatEquals(1.0, 1.5); }
public void Test_StrEquals() { SPTest_AssertStrEquals("a", "b"); }
public void Test_EntityExists() { SPTest_AssertEntityExists("prop_dynamic"); }
public void Test_EntityCount() { SPTest_AssertEntityCount("prop_dynamic", 1); }
public void Test_ConVar() { SPTest_AssertConVar("missing", "1"); }
public void Test_Output() { SPTest_AssertOutputContains("hello"); }
public void Test_FailState() { SPTest_AssertFailState(); }
public void Test_Fail() { SPTest_Fail("gave up on %s", "this"); }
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
public void Test_Warns() { SPTest_Warn("skipped %d checks", 2); SPTest_Assert(true); }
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
	int bot = SPTest_ConnectClient("bot", ClientKind_Bot);
	int human = SPTest_ConnectClient("Alice");
	char name[32];
	GetClientName(bot, name, sizeof(name));
	SPTest_AssertStrEquals("Engineer Bot", name);
	SPTest_AssertEquals(TFTeam_Red, TF2_GetClientTeam(bot));
	SPTest_AssertCalled("ChangeClientTeam(1, 2)");

	SPTest_RunCommand(human, "jointeam %s", "blue");
	SPTest_AssertOutputContains("[chat #2] Alice tried to switch teams");
	SPTest_RunCommand(0, "sm_reload");
	SPTest_AssertOutputContains("[EngiPVE] reloaded");

	SPTest_DisconnectClient(human);
	SPTest_Assert(!IsClientInGame(human));
}

public void Test_DamageInputsAndAttributes()
{
	int red = SPTest_ConnectClient("bot", ClientKind_Bot);
	int sapper = SPTest_CreateEntity("obj_attachment_sapper");
	SPTest_AssertFloatEquals(9999.0, SPTest_DamageEntity(sapper, red, 10.0));

	SPTest_AssertEntityInput(SPTest_CreateEntity("team_round_timer"), "SetTime", "42");

	SPTest_MockNative("TF2Attrib_SetByName", Fake_SetByName);
	SPTest_ForceRandomInt(1);
	int golden = SPTest_CreateEntity("tf_weapon_wrench");
	SPTest_ForceRandomInt(2);
	SPTest_CreateEntity("tf_weapon_wrench");
	SPTest_AssertEquals(golden, g_Golden);
	SPTest_AssertNativeCalled("TF2Attrib_SetByName", 1);
	SPTest_AssertNotCalled("TF2_RespawnPlayer");
}

public void Test_Detour()
{
	int room = SPTest_CreateEntity("func_respawnroom");
	StoreToAddress(GetEntityAddress(room) + view_as<Address>(16), 2, NumberType_Int32);
	float point[3] = {1.0, 2.0, 3.0};
	any within;
	SPTest_AssertEquals(MRES_Supercede, SPTest_CallDetour("PointIsWithin", within, room, point));
	SPTest_Assert(within);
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
public void BeforePluginStart() { SPTest_SetGameRoot("missing"); }
public void OnPluginStart()
{
	char path[PLATFORM_MAX_PATH];
	BuildPath(Path_SM, path, sizeof(path), "configs/engipve.cfg");
	KeyValues kv = new KeyValues("EngiPVE");
	if (!kv.ImportFromFile(path)) SetFailState("could not read %s", "configs/engipve.cfg");
}
public void Test_FailsWithoutItsConfig() { SPTest_AssertFailState("could not read configs/engipve.cfg"); }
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
public void Test_EntityInput() { SPTest_AssertEntityInput(SPTest_CreateEntity("team_round_timer"), "SetTime", "42"); }
public void Test_Called() { SPTest_AssertCalled("SDKCall"); }
public void Test_Detour() { any value; SPTest_CallDetour("Missing", value); }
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
	SPTest_StubNative("SteamWorks_IsConnected", true);
	SPTest_MockNative("SteamWorks_GetPublicIP", Fake_GetPublicIP);
	SPTest_MockNative("SteamWorks_SetGameDescription", Fake_SetGameDescription);
	SPTest_SpyNative("strcopy");
}

public void Test_Doubles()
{
	SPTest_AssertEquals(127, g_Ip[0]);
	SPTest_AssertEquals(1, g_Ip[3]);
	SPTest_AssertStrEquals("Testing", g_Description);
	SPTest_AssertNativeCalled("SteamWorks_IsConnected", 1);
	SPTest_AssertNativeCalled("SteamWorks_SetGameDescription");
	SPTest_AssertNativeCalled("strcopy", 1);
	SPTest_AssertEquals(1, SPTest_NativeCalls("SteamWorks_GetPublicIP"));
}

public void Test_StubDefaultsToZero()
{
	SPTest_StubNative("SteamWorks_IsConnected");
	SPTest_Assert(!SteamWorks_IsConnected());
}

public void Test_NotCalledFails() { SPTest_AssertNativeNotCalled("SteamWorks_IsConnected"); }
public void Test_CalledTimesFails() { SPTest_AssertNativeCalled("SteamWorks_IsConnected", 3); }
public void Test_UnknownNative() { SPTest_StubNative("SteamWorks_Misspelt"); }
public void Test_UncountedNative() { SPTest_NativeCalls("SPTest_AssertEquals"); }
bool Fake_Fails(const char[] description) { SPTest_Fail("no description expected"); return false; }
public void Test_FakeFailureFailsTheTest()
{
	SPTest_MockNative("SteamWorks_SetGameDescription", Fake_Fails);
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
		"Test_UncountedNative":         "calls to SPTest_AssertEquals are not counted",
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
public void Test_Spy() { SPTest_SpyNative("Connect_Unbound"); Connect_Unbound(); }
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
	SPTest_Assert(SPTest_MockNativeIfUsed("Used", Fake));
	SPTest_Assert(!SPTest_MockNativeIfUsed("Unused", Fake));
	SPTest_AssertEquals(5, Used());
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
public void BeforePluginStart() { SPTest_AddLibrary("SteamWorks"); }
public void Test_Library() { SPTest_Assert(g_Loaded); }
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
	SPTest_DefineItem(9, 0);
	TF2AttribFake_DefineAttribute(2025, "killstreak tier");
}

public void Test_Fakes()
{
	int client = SPTest_ConnectClient("Engie");
	int weapon = GetPlayerWeaponSlot(client, 0);

	char classname[64];
	GetEntityClassname(weapon, classname, sizeof(classname));
	SPTest_AssertStrEquals("tf_weapon_shotgun_primary", classname);
	SPTest_AssertEquals(6, GetEntProp(weapon, Prop_Send, "m_iEntityQuality"));
	SPTest_AssertEquals(client, GetEntPropEnt(weapon, Prop_Send, "m_hOwnerEntity"));

	float value;
	SPTest_Assert(TF2ItemsFake_GetAttribute(weapon, 2025, value));
	SPTest_AssertFloatEquals(3.0, value);

	SPTest_AssertFloatEquals(3.0, TF2AttribFake_Get(weapon, "damage bonus"));
	SPTest_AssertFloatEquals(3.0, TF2AttribFake_Get(weapon, "Killstreak Tier"));
	SPTest_Assert(!TF2AttribFake_Has(weapon, "missing"));
	SPTest_AssertNativeCalled("TF2Items_GiveNamedItem", 1);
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

func TestTestNatives_TF2AttributesFakeStoresAttributesPerEntity(t *testing.T) {
	path := writeSource(t, `
#include <sdktools>
#include <tf2attributes>
#include <sptest>
#include <sptest/tf2attributes>

public void Test_AnAttributeSetByNameIsFoundByItsDefIndex()
{
	TF2AttribFake_DefineAttribute(2, "damage bonus");
	int weapon = SPTest_CreateEntity("tf_weapon_shotgun");
	SPTest_Assert(TF2Attrib_SetFromStringValue(weapon, "damage bonus", "1.25"));

	Address attribute = TF2Attrib_GetByDefIndex(weapon, 2);
	SPTest_Assert(attribute != Address_Null);
	SPTest_AssertEquals(2, TF2Attrib_GetDefIndex(attribute));
	SPTest_AssertFloatEquals(1.25, TF2Attrib_GetValue(attribute));
	SPTest_Assert(TF2Attrib_GetByDefIndex(weapon, 3) == Address_Null);
	SPTest_Assert(TF2Attrib_GetByName(weapon, "missing") == Address_Null);

	TF2Attrib_SetDefIndex(attribute, 6);
	SPTest_AssertEquals(6, TF2Attrib_GetDefIndex(TF2Attrib_GetByName(weapon, "damage bonus")));
}

public void Test_RemoveByDefIndexAndRemoveAllLeaveOtherEntitiesAlone()
{
	int weapon = SPTest_CreateEntity("tf_weapon_shotgun");
	int other = SPTest_CreateEntity("tf_weapon_pistol");
	TF2Attrib_SetByDefIndex(weapon, 1, 0.5);
	TF2Attrib_SetByDefIndex(weapon, 2, 1.5);
	TF2Attrib_SetByDefIndex(other, 1, 0.75);

	SPTest_Assert(TF2Attrib_RemoveByDefIndex(weapon, 1));
	SPTest_Assert(!TF2Attrib_RemoveByDefIndex(weapon, 1));
	SPTest_Assert(TF2Attrib_GetByDefIndex(weapon, 1) == Address_Null);
	SPTest_Assert(TF2Attrib_RemoveAll(weapon));
	SPTest_Assert(TF2Attrib_GetByDefIndex(weapon, 2) == Address_Null);
	SPTest_AssertFloatEquals(0.75, TF2Attrib_GetValue(TF2Attrib_GetByDefIndex(other, 1)));
}

public void Test_ListDefIndicesSkipsAttributesSetByAnUndefinedName()
{
	int weapon = SPTest_CreateEntity("tf_weapon_shotgun");
	TF2Attrib_SetByDefIndex(weapon, 4, 1.0);
	TF2Attrib_SetByName(weapon, "undefined", 1.0);
	TF2Attrib_SetByDefIndex(weapon, 7, 1.0);

	int indices[4];
	SPTest_AssertEquals(2, TF2Attrib_ListDefIndices(weapon, indices, sizeof(indices)));
	SPTest_AssertEquals(4, indices[0]);
	SPTest_AssertEquals(7, indices[1]);
	SPTest_AssertEquals(1, TF2Attrib_ListDefIndices(weapon, indices, 1));
}

public void Test_EveryNameIsValidUntilOneIsDefined()
{
	SPTest_Assert(TF2Attrib_IsValidAttributeName("anything"));
	TF2AttribFake_DefineAttribute(2, "damage bonus");
	SPTest_Assert(TF2Attrib_IsValidAttributeName("Damage Bonus"));
	SPTest_Assert(!TF2Attrib_IsValidAttributeName("anything"));
}

public void Test_CustomPlayerAttributesAreSetOnTheClient()
{
	int client = SPTest_ConnectClient("Soldier");
	TF2Attrib_AddCustomPlayerAttribute(client, "move speed bonus", 1.2, 5.0);
	SPTest_AssertFloatEquals(1.2, TF2AttribFake_Get(client, "move speed bonus"));

	TF2Attrib_RemoveCustomPlayerAttribute(client, "move speed bonus");
	SPTest_Assert(!TF2AttribFake_Has(client, "move speed bonus"));
	SPTest_AssertFloatEquals(-1.0, TF2AttribFake_Get(client, "move speed bonus", -1.0));
}

public void Test_TheLibraryIsReady()
{
	SPTest_Assert(LibraryExists("tf2attributes"));
	SPTest_Assert(TF2Attrib_IsReady());
	SPTest_Assert(TF2Attrib_ClearCache(SPTest_CreateEntity("tf_weapon_shotgun")));
}

public void Test_Error_InvalidEntity()
{
	TF2Attrib_SetByName(4000, "damage bonus", 1.0);
}

public void Test_Error_RemovedAttributeAddress()
{
	int weapon = SPTest_CreateEntity("tf_weapon_shotgun");
	TF2Attrib_SetByDefIndex(weapon, 1, 1.0);
	Address attribute = TF2Attrib_GetByDefIndex(weapon, 1);
	TF2Attrib_RemoveAll(weapon);
	TF2Attrib_GetValue(attribute);
}
`, `{"includes": ["https://raw.githubusercontent.com/FlaminSarge/tf2attributes/master/scripting/include/tf2attributes.inc"]}`)
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	errs := map[string]string{
		"Test_Error_InvalidEntity":           "invalid entity 4000",
		"Test_Error_RemovedAttributeAddress": "invalid attribute address",
	}
	for _, name := range suite.Tests() {
		result := suite.Run(name)
		if want, ok := errs[name]; ok {
			if result.Passed() || !strings.Contains(result.Err.Error(), want) {
				t.Errorf("Run(%s) = %v, want the error %q", name, result.Err, want)
			}
		} else if !result.Passed() {
			t.Errorf("Run(%s) = %v, want a pass", name, result.Err)
		}
	}
}

func TestTestNatives_TF2ItemsFakeKeepsItemsAndGivesThemAsEntities(t *testing.T) {
	path := writeSource(t, `
#include <sdktools>
#include <tf2items>
#include <sptest>
#include <sptest/tf2items>

public void Test_AnItemKeepsWhatIsSetOnIt()
{
	Handle item = TF2Items_CreateItem(OVERRIDE_CLASSNAME);
	TF2Items_SetFlags(item, OVERRIDE_ALL | PRESERVE_ATTRIBUTES);
	TF2Items_SetClassname(item, "tf_weapon_rocketlauncher");
	TF2Items_SetItemIndex(item, 18);
	TF2Items_SetQuality(item, 11);
	TF2Items_SetLevel(item, 42);
	TF2Items_SetNumAttributes(item, 2);
	TF2Items_SetAttribute(item, 1, 6, 0.5);

	SPTest_AssertEquals(OVERRIDE_ALL | PRESERVE_ATTRIBUTES, TF2Items_GetFlags(item));
	char classname[64];
	SPTest_AssertEquals(24, TF2Items_GetClassname(item, classname, sizeof(classname)));
	SPTest_AssertStrEquals("tf_weapon_rocketlauncher", classname);
	SPTest_AssertEquals(18, TF2Items_GetItemIndex(item));
	SPTest_AssertEquals(11, TF2Items_GetQuality(item));
	SPTest_AssertEquals(42, TF2Items_GetLevel(item));
	SPTest_AssertEquals(2, TF2Items_GetNumAttributes(item));
	SPTest_AssertEquals(0, TF2Items_GetAttributeId(item, 0));
	SPTest_AssertEquals(6, TF2Items_GetAttributeId(item, 1));
	SPTest_AssertFloatEquals(0.5, TF2Items_GetAttributeValue(item, 1));
	delete item;
}

public void Test_AGivenItemTakesItsLevelAndOnlyItsCountedAttributes()
{
	int client = SPTest_ConnectClient("Soldier");
	Handle item = TF2Items_CreateItem(OVERRIDE_ALL);
	TF2Items_SetClassname(item, "tf_weapon_rocketlauncher");
	TF2Items_SetItemIndex(item, 18);
	TF2Items_SetLevel(item, 42);
	TF2Items_SetNumAttributes(item, 1);
	TF2Items_SetAttribute(item, 0, 6, 0.5);
	TF2Items_SetAttribute(item, 1, 2, 9.0);
	int weapon = TF2Items_GiveNamedItem(client, item);
	delete item;

	SPTest_AssertEquals(18, GetEntProp(weapon, Prop_Send, "m_iItemDefinitionIndex"));
	SPTest_AssertEquals(42, GetEntProp(weapon, Prop_Send, "m_iEntityLevel"));
	float value;
	SPTest_Assert(TF2ItemsFake_GetAttribute(weapon, 6, value));
	SPTest_AssertFloatEquals(0.5, value);
	SPTest_Assert(!TF2ItemsFake_GetAttribute(weapon, 2, value));
	SPTest_AssertEquals(-1, GetPlayerWeaponSlot(client, 0));
	SPTest_Assert(LibraryExists("TF2Items"));
}

public void Test_Error_NullHandle()
{
	TF2Items_GetFlags(null);
}

public void Test_Error_AttributeSlotOutOfRange()
{
	Handle item = TF2Items_CreateItem(OVERRIDE_ALL);
	TF2Items_SetAttribute(item, 16, 6, 0.5);
}

public void Test_Error_TooManyAttributes()
{
	Handle item = TF2Items_CreateItem(OVERRIDE_ALL);
	TF2Items_SetNumAttributes(item, 17);
}

public void Test_Error_ClientNotInGame()
{
	Handle item = TF2Items_CreateItem(OVERRIDE_ALL);
	TF2Items_SetClassname(item, "tf_weapon_rocketlauncher");
	TF2Items_GiveNamedItem(5, item);
}

public void Test_Error_NoClassname()
{
	Handle item = TF2Items_CreateItem(OVERRIDE_ALL);
	TF2Items_GiveNamedItem(SPTest_ConnectClient("Soldier"), item);
}
`, `{"includes": ["https://raw.githubusercontent.com/asherkin/TF2Items/master/pawn/tf2items.inc"]}`)
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	errs := map[string]string{
		"Test_Error_NullHandle":              "invalid item handle",
		"Test_Error_AttributeSlotOutOfRange": "attribute slot 16 is out of range",
		"Test_Error_TooManyAttributes":       "17 attributes is out of range",
		"Test_Error_ClientNotInGame":         "client 5 is not in game",
		"Test_Error_NoClassname":             "the item has no classname",
	}
	for _, name := range suite.Tests() {
		result := suite.Run(name)
		if want, ok := errs[name]; ok {
			if result.Passed() || !strings.Contains(result.Err.Error(), want) {
				t.Errorf("Run(%s) = %v, want the error %q", name, result.Err, want)
			}
		} else if !result.Passed() {
			t.Errorf("Run(%s) = %v, want a pass", name, result.Err)
		}
	}
}

func TestTestNatives_TFEconDataFakeAnswersFromTheItemsTheTestDefines(t *testing.T) {
	path := writeSource(t, `
#include <tf_econ_data>
#include <sptest>
#include <sptest/tf_econ_data>

public void Test_ADefinedItemIsInTheSchema()
{
	TF2EconFake_DefineItem(10, "tf_weapon_shotgun_soldier", 1, "TF_WEAPON_SHOTGUN_SOLDIER", 6, 1, 100);

	SPTest_Assert(LibraryExists("tf_econ_data"));
	SPTest_Assert(TF2Econ_IsValidItemDefinition(10));
	SPTest_Assert(TF2Econ_IsValidDefinitionIndex(10));
	char name[128];
	SPTest_Assert(TF2Econ_GetItemName(10, name, sizeof(name)));
	SPTest_AssertStrEquals("TF_WEAPON_SHOTGUN_SOLDIER", name);
	SPTest_AssertEquals(6, TF2Econ_GetItemQuality(10));
	int minLevel, maxLevel;
	SPTest_Assert(TF2Econ_GetItemLevelRange(10, minLevel, maxLevel));
	SPTest_AssertEquals(1, minLevel);
	SPTest_AssertEquals(100, maxLevel);
	SPTest_AssertEquals(1, TF2Econ_GetItemLoadoutSlot(10, TFClass_Soldier));
	SPTest_AssertEquals(1, TF2Econ_GetItemSlot(10, TFClass_Soldier));
	SPTest_AssertEquals(1, TF2Econ_GetItemDefaultLoadoutSlot(10));
}

public void Test_AnUndefinedItemIsNotInTheSchema()
{
	SPTest_Assert(!TF2Econ_IsValidItemDefinition(10));
	SPTest_Assert(!TF2Econ_IsValidDefinitionIndex(10));
	char name[16] = "unchanged";
	SPTest_Assert(!TF2Econ_GetItemName(10, name, sizeof(name)));
	SPTest_Assert(!TF2Econ_GetItemClassName(10, name, sizeof(name)));
	SPTest_AssertStrEquals("unchanged", name);
	SPTest_AssertEquals(0, TF2Econ_GetItemQuality(10));
	int minLevel = -5, maxLevel = -5;
	SPTest_Assert(!TF2Econ_GetItemLevelRange(10, minLevel, maxLevel));
	SPTest_AssertEquals(-5, minLevel);
	SPTest_AssertEquals(-1, TF2Econ_GetItemLoadoutSlot(10, TFClass_Soldier));
	SPTest_AssertEquals(-1, TF2Econ_GetItemDefaultLoadoutSlot(10));
}

public void Test_TranslateWeaponEntForClassKnowsMultiClassWeapons()
{
	char classname[64] = "tf_weapon_shotgun";
	SPTest_Assert(TF2Econ_TranslateWeaponEntForClass(classname, sizeof(classname), TFClass_Pyro));
	SPTest_AssertStrEquals("tf_weapon_shotgun_pyro", classname);

	strcopy(classname, sizeof(classname), "saxxy");
	SPTest_Assert(TF2Econ_TranslateWeaponEntForClass(classname, sizeof(classname), TFClass_Spy));
	SPTest_AssertStrEquals("tf_weapon_knife", classname);

	strcopy(classname, sizeof(classname), "tf_weapon_shotgun");
	SPTest_Assert(!TF2Econ_TranslateWeaponEntForClass(classname, sizeof(classname), TFClass_Scout));
	SPTest_AssertStrEquals("tf_weapon_shotgun", classname);

	strcopy(classname, sizeof(classname), "tf_weapon_rocketlauncher");
	SPTest_Assert(!TF2Econ_TranslateWeaponEntForClass(classname, sizeof(classname), TFClass_Soldier));
	SPTest_AssertStrEquals("tf_weapon_rocketlauncher", classname);
}
`, `{"includes": ["https://raw.githubusercontent.com/nosoop/SM-TFEconData/master/scripting/include/tf_econ_data.inc"]}`)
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

func TestTestNatives_SetClientStateAndEntityNetClasses(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
#include <sdktools>
char g_Language[16];
public void OnLanguage(QueryCookie cookie, int client, ConVarQueryResult result, const char[] name, const char[] value)
{
	strcopy(g_Language, sizeof(g_Language), value);
}
public void Test_ClientsAndEntities()
{
	int client = SPTest_ConnectClient("Alice");
	SPTest_SetClientConVar(client, "cl_language", "german");
	SPTest_SetClientIP(client, "10.0.0.1:1234");
	QueryClientConVar(client, "cl_language", OnLanguage);
	SPTest_Wait();
	SPTest_AssertStrEquals("german", g_Language);
	char ip[32], netClass[32];
	GetClientIP(client, ip, sizeof(ip));
	SPTest_AssertStrEquals("10.0.0.1", ip);

	int sentry = SPTest_CreateEntity("obj_sentrygun");
	SPTest_SetEntityNetClass(sentry, "CObjectSentrygun");
	SPTest_Assert(GetEntityNetClass(sentry, netClass, sizeof(netClass)));
	SPTest_AssertStrEquals("CObjectSentrygun", netClass);
}
public void Test_MissingClient() { SPTest_SetClientIP(5, "10.0.0.1"); }
`, "")
	suite, err := Compile(path)
	if err != nil {
		t.Fatal(err)
	}

	if result := suite.Run("Test_ClientsAndEntities"); !result.Passed() {
		t.Errorf("Run(Test_ClientsAndEntities) = %v, want a pass", result.Err)
	}
	if result := suite.Run("Test_MissingClient"); result.Passed() || !strings.Contains(result.Err.Error(), "5") {
		t.Errorf("Run(Test_MissingClient) = %v, want a failure naming the client", result.Err)
	}
}
