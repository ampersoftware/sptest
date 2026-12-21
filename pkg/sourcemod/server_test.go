package sourcemod

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestServer_StartRunsThePluginStartForwardsInOrder(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { PrintToServer("start"); }
public void OnAllPluginsLoaded() { PrintToServer("all loaded"); }
`)

	if err := s.Start(); err != nil {
		t.Fatalf("Start() = %v", err)
	}

	if got, want := s.Output(), []string{"start", "all loaded"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestServer_StartMapRunsTheMapForwardsAndKillsMapTimers(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { CreateTimer(1.0, OnTimer, _, TIMER_FLAG_NO_MAPCHANGE); }
public void OnMapStart() { char map[64]; GetCurrentMap(map, sizeof(map)); PrintToServer("map %s", map); }
public void OnConfigsExecuted() { PrintToServer("configs"); }
public Action OnTimer(Handle timer) { PrintToServer("timer"); return Plugin_Stop; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.StartMap("ctf_2fort"); err != nil {
		t.Fatalf("StartMap() = %v", err)
	}
	if err := s.Advance(2); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"map ctf_2fort", "configs"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got := s.MapName(); got != "ctf_2fort" {
		t.Errorf("MapName() = %q, want ctf_2fort", got)
	}
}

func TestServer_RunFramesAdvancesGameTimeAndRunsOnGameFrame(t *testing.T) {
	s := loadServer(t, `
int g_Frames;
public void OnGameFrame() { g_Frames++; PrintToServer("%d", g_Frames); }
`)

	if err := s.RunFrames(3); err != nil {
		t.Fatalf("RunFrames() = %v", err)
	}

	if got := len(s.Output()); got != 3 {
		t.Errorf("OnGameFrame ran %d times, want 3", got)
	}
	if got, want := s.GameTime(), 3*s.TickInterval(); got != want {
		t.Errorf("GameTime() = %v, want %v", got, want)
	}
}

func TestServer_AdvanceRunsEnoughFramesForTheTimeToPass(t *testing.T) {
	s := loadServer(t, ``)

	if err := s.Advance(1); err != nil {
		t.Fatalf("Advance() = %v", err)
	}

	if got := s.GameTime(); got < 1 || got > 1+s.TickInterval() {
		t.Errorf("GameTime() = %v, want just over 1", got)
	}
}

func TestServer_CreateEntityFiresOnEntityCreatedAfterTheClientSlots(t *testing.T) {
	s := loadServer(t, `
public void OnEntityCreated(int entity, const char[] classname) { PrintToServer("%d %s", entity, classname); }
`, WithMaxClients(8))

	index, err := s.CreateEntity("prop_dynamic")

	if err != nil || index != 9 {
		t.Fatalf("CreateEntity() = %d, %v; want 9, nil", index, err)
	}
	if got, want := s.Output(), []string{"9 prop_dynamic"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if !s.IsValidEntity(index) || s.EntityClassname(index) != "prop_dynamic" {
		t.Errorf("entity %d = valid %t, %q", index, s.IsValidEntity(index), s.EntityClassname(index))
	}
}

func TestServer_RemovesEntitiesAtTheEndOfTheFrame(t *testing.T) {
	s := loadServer(t, `
public void OnEntityCreated(int entity, const char[] classname) { RemoveEntity(entity); }
public void OnEntityDestroyed(int entity) { PrintToServer("destroyed %d", entity); }
`)

	index, err := s.CreateEntity("func_smokevolume")
	if err != nil {
		t.Fatal(err)
	}

	if !s.IsValidEntity(index) {
		t.Fatal("entity removed before the frame ended")
	}
	if err = s.RunFrames(1); err != nil {
		t.Fatal(err)
	}
	if got := s.Entities("func_smokevolume"); len(got) != 0 {
		t.Errorf("Entities() = %v, want none", got)
	}
	if got := s.Output(); len(got) != 1 || !strings.HasPrefix(got[0], "destroyed") {
		t.Errorf("Output() = %q, want OnEntityDestroyed", got)
	}
}

func TestServer_ReturnsAndRecordsScriptErrorsWithoutStopping(t *testing.T) {
	s := loadServer(t, `
public void OnGameFrame() { int a[2]; int i = 5; a[i] = 1; }
`)

	err := s.RunFrames(2)

	if err == nil || !strings.Contains(err.Error(), "OnGameFrame") {
		t.Fatalf("RunFrames() = %v, want the error naming OnGameFrame", err)
	}
	if got := len(s.Errors()); got != 2 {
		t.Errorf("Errors() has %d errors, want one per frame", got)
	}
}

func TestServer_StopsRunningThePluginAfterSetFailState(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { SetFailState("missing %s", "config"); }
`)

	if err := s.Start(); err == nil {
		t.Fatal("Start() = nil, want the fail state error")
	}

	if message, failed := s.FailState(); !failed || message != "missing config" {
		t.Errorf("FailState() = %q, %t; want the message", message, failed)
	}
	if err := s.RunFrames(1); !errors.Is(err, ErrPluginFailed) {
		t.Errorf("RunFrames() = %v, want ErrPluginFailed", err)
	}
}

func TestServer_SetConVarRunsChangeHooks(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { FindConVar("tf_bot_quota").AddChangeHook(OnChanged); }
void OnChanged(ConVar convar, const char[] oldValue, const char[] newValue) { PrintToServer("%s -> %s", oldValue, newValue); }
`)
	s.AddConVar("tf_bot_quota", "0")
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.SetConVar("TF_BOT_QUOTA", "16"); err != nil {
		t.Fatalf("SetConVar() = %v", err)
	}

	if got, want := s.Output(), []string{"0 -> 16"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if conVar, ok := s.ConVar("tf_bot_quota"); !ok || conVar.Int() != 16 {
		t.Errorf("ConVar() = %v, %t; want 16", conVar, ok)
	}
}

func TestServer_SetConVarFailsForAMissingConVar(t *testing.T) {
	s := loadServer(t, ``)

	if err := s.SetConVar("missing", "1"); !errors.Is(err, ErrNoConVar) {
		t.Errorf("SetConVar() = %v, want ErrNoConVar", err)
	}
}

func TestServer_FireEventLetsPreHooksBlockPostHooks(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	HookEvent("player_death", OnPre, EventHookMode_Pre);
	HookEvent("player_death", OnPost);
	HookEvent("player_death", OnNoCopy, EventHookMode_PostNoCopy);
}
Action OnPre(Event event, const char[] name, bool dontBroadcast)
{
	PrintToServer("pre %d", event.GetInt("userid"));
	return event.GetInt("userid") == 1 ? Plugin_Handled : Plugin_Continue;
}
void OnPost(Event event, const char[] name, bool dontBroadcast) { PrintToServer("post %d", event.GetInt("userid")); }
void OnNoCopy(Event event, const char[] name, bool dontBroadcast) { PrintToServer("nocopy %s %d", name, event == null); }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.FireEvent("player_death", map[string]any{"userid": 1}); err != nil {
		t.Fatal(err)
	}
	if err := s.FireEvent("player_death", map[string]any{"userid": 2}); err != nil {
		t.Fatal(err)
	}

	want := []string{"pre 1", "pre 2", "post 2", "nocopy player_death 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestServer_WritesMaxClientsForThePlugin(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { PrintToServer("%d", MaxClients); }
`, WithMaxClients(24))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"24"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestServer_CloseHandleKillsTimersAndKeepsConVars(t *testing.T) {
	s := loadServer(t, ``)
	cv := s.registerConVar("sv_test", "1", "", 0)
	tm := newTimer(1, 0, 0, 0, 1)
	tm.handle = s.handles.alloc(tm)
	s.timers = append(s.timers, tm)

	s.closeHandle(tm.handle)
	s.closeHandle(cv.handle)
	s.closeHandle(0)

	if !tm.killed || len(s.timers) != 0 {
		t.Errorf("timer killed = %t, timers = %d; want killed and removed", tm.killed, len(s.timers))
	}
	if _, ok := s.handles.lookup(cv.handle); !ok {
		t.Error("convar handle closed, want it kept")
	}
}

func TestServer_ConnectClientRunsTheConnectionForwardsInOrder(t *testing.T) {
	s := loadServer(t, `
public bool OnClientConnect(int client, char[] rejectmsg, int maxlen) { PrintToServer("connect %d", client); return true; }
public void OnClientConnected(int client) { PrintToServer("connected %d", client); }
public void OnClientAuthorized(int client, const char[] auth) { PrintToServer("authorized %s", auth); }
public void OnClientPutInServer(int client) { PrintToServer("put in server %d", IsClientInGame(client)); }
public void OnClientPostAdminCheck(int client) { PrintToServer("post admin check"); }
`)

	human, err := s.ConnectClient("Alice", ClientHuman, 42)
	if err != nil {
		t.Fatal(err)
	}
	bot, err := s.ConnectClient("Bot", ClientBot, 0)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"connect 1", "connected 1", "authorized [U:1:42]", "put in server 1", "post admin check",
		"connect 2", "connected 2", "put in server 1", "authorized BOT", "post admin check",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if human != 1 || bot != 2 || s.ClientUserID(1) != 2 || s.ClientUserID(2) != 3 || s.EntityClassname(1) != "player" {
		t.Errorf("clients %d, %d with userids %d, %d", human, bot, s.ClientUserID(1), s.ClientUserID(2))
	}
}

func TestServer_ConnectClientReturnsTheRejectionOfOnClientConnect(t *testing.T) {
	s := loadServer(t, `
public bool OnClientConnect(int client, char[] rejectmsg, int maxlen)
{
	strcopy(rejectmsg, maxlen, "server is full");
	return false;
}
`)

	_, err := s.ConnectClient("Alice", ClientHuman, 0)

	if !errors.Is(err, ErrClientRejected) || !strings.Contains(err.Error(), "server is full") {
		t.Errorf("ConnectClient() = %v, want ErrClientRejected with the message", err)
	}
	if s.IsClientInGame(1) {
		t.Error("rejected client is in game")
	}
}

func TestServer_DisconnectClientFreesTheSlot(t *testing.T) {
	s := loadServer(t, `
public void OnClientDisconnect(int client) { PrintToServer("disconnect %d", IsClientInGame(client)); }
public void OnClientDisconnect_Post(int client) { PrintToServer("post %d", IsClientConnected(client)); }
`)
	if _, err := s.ConnectClient("Alice", ClientHuman, 0); err != nil {
		t.Fatal(err)
	}

	if err := s.DisconnectClient(1); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"disconnect 1", "post 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if s.IsValidEntity(1) || s.ClientName(1) != "" {
		t.Error("the player entity or the client outlived the disconnect")
	}
	if err := s.DisconnectClient(1); !errors.Is(err, ErrNoClient) {
		t.Errorf("DisconnectClient() again = %v, want ErrNoClient", err)
	}
}

func TestServer_DamageEntityRunsTheDamageHooks(t *testing.T) {
	s := loadServer(t, `
#include <sdkhooks>
public void OnEntityCreated(int entity, const char[] classname)
{
	if (StrEqual(classname, "obj_attachment_sapper"))
	{
		SDKHook(entity, SDKHook_OnTakeDamage, OnTakeDamage);
		SDKHook(entity, SDKHook_OnTakeDamagePost, OnTakeDamagePost);
	}
	else if (StrEqual(classname, "obj_sentrygun"))
	{
		SDKHook(entity, SDKHook_OnTakeDamage, OnBlock);
	}
}
public Action OnTakeDamage(int victim, int &attacker, int &inflictor, float &damage, int &damagetype)
{
	damage = 9999.0;
	return Plugin_Changed;
}
public void OnTakeDamagePost(int victim, int attacker, int inflictor, float damage, int damagetype)
{
	PrintToServer("post %d %.0f", attacker, damage);
}
public Action OnBlock(int victim, int &attacker, int &inflictor, float &damage, int &damagetype) { return Plugin_Handled; }
`)
	sapper, err := s.CreateEntity("obj_attachment_sapper")
	if err != nil {
		t.Fatal(err)
	}
	sentry, err := s.CreateEntity("obj_sentrygun")
	if err != nil {
		t.Fatal(err)
	}
	prop, err := s.CreateEntity("prop_physics")
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		victim int
		want   float32
	}{{sapper, 9999}, {sentry, 0}, {prop, 10}} {
		if got, damageErr := s.DamageEntity(tc.victim, 0, 10, 0); damageErr != nil || got != tc.want {
			t.Errorf("DamageEntity(%s) = %v, %v, want %v", s.EntityClassname(tc.victim), got, damageErr, tc.want)
		}
	}
	if got, want := s.Output(), []string{"post 0 9999"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if _, err = s.DamageEntity(2000, 0, 1, 0); !errors.Is(err, ErrNoEntity) {
		t.Errorf("DamageEntity(invalid) = %v, want ErrNoEntity", err)
	}
}

func TestServer_EntityInputsReturnsTheInputsInOrder(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnEntityCreated(int entity, const char[] classname)
{
	SetVariantInt(42);
	AcceptEntityInput(entity, "SetTime");
	AcceptEntityInput(entity, "Pause");
}
`)
	index, err := s.CreateEntity("team_round_timer")
	if err != nil {
		t.Fatal(err)
	}

	want := []EntityInput{{Name: "SetTime", Value: "42"}, {Name: "Pause"}}
	if got := s.EntityInputs(index); !slices.Equal(got, want) {
		t.Errorf("EntityInputs() = %+v, want %+v", got, want)
	}
}

func TestServer_SetGameRootChangesWhereFilesAreRead(t *testing.T) {
	s := loadServer(t, ``)
	root := t.TempDir()

	s.SetGameRoot(root)

	if got := s.GameRoot(); got != root {
		t.Errorf("GameRoot() = %q, want %q", got, root)
	}
}

func TestServer_SetSeedMakesRandomNumbersRepeatable(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { PrintToServer("%d", GetRandomInt(0, 1000000)); }
public void OnMapStart() { PrintToServer("%d", GetRandomInt(0, 1000000)); }
`)

	s.SetSeed(9)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	s.SetSeed(9)
	if err := s.StartMap("ctf_2fort"); err != nil {
		t.Fatal(err)
	}

	if got := s.Output(); len(got) != 2 || got[0] != got[1] {
		t.Errorf("Output() = %q, want the same number twice", got)
	}
	if got := s.Seed(); got != 9 {
		t.Errorf("Seed() = %d, want 9", got)
	}
}

func TestServer_ForcedRandomValuesComeOutOfTheNextCalls(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	int first = GetRandomInt(1, 10);
	float second = GetRandomFloat(0.0, 1.0);
	PrintToServer("%d %.2f %d", first, second, GetRandomInt(5, 5));
}
public void OnMapStart() { GetRandomInt(1, 10); }
`)

	s.ForceRandomInt(7)
	s.ForceRandomFloat(0.25)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	s.ForceRandomInt(11)

	if got, want := s.Output(), []string{"7 0.25 5"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if err := s.StartMap("ctf_2fort"); err == nil || !strings.Contains(err.Error(), "outside the bounds") {
		t.Errorf("StartMap() = %v, want an out-of-bounds forced value error", err)
	}
}

func TestServer_StoreMemoryIsWhatLoadMemoryReads(t *testing.T) {
	s := loadServer(t, ``)

	s.StoreMemory(0x5000, -2, 2)

	if got := s.LoadMemory(0x5000, 2); got != 0xfffe {
		t.Errorf("LoadMemory() = %#x, want 0xfffe", got)
	}
	if got := s.EntityAddress(1) - s.EntityAddress(0); got != int32(entityAddressStride) {
		t.Errorf("entity addresses %#x apart, want %#x", got, entityAddressStride)
	}
}

func TestServer_LibraryExistsReportsWhatAddLibraryAdded(t *testing.T) {
	s := loadServer(t, ``)

	s.AddLibrary("tf_econ_data")

	if !s.LibraryExists("tf_econ_data") || s.LibraryExists("tf2attributes") {
		t.Errorf("LibraryExists() = %v, %v, want true for the added library only",
			s.LibraryExists("tf_econ_data"), s.LibraryExists("tf2attributes"))
	}
}

func TestServer_StartFailsThePluginWhenAskPluginLoad2RefusesToLoad(t *testing.T) {
	s := loadServer(t, `
public APLRes AskPluginLoad2(Handle myself, bool late, char[] error, int err_max)
{
	strcopy(error, err_max, "needs the TF2 extension");
	return APLRes_Failure;
}
public void OnPluginStart() { PrintToServer("started"); }
`)

	err := s.Start()

	if !errors.Is(err, ErrPluginFailed) || !strings.Contains(err.Error(), "needs the TF2 extension") {
		t.Errorf("Start() = %v, want ErrPluginFailed with the plugin's error", err)
	}
	if message, failed := s.FailState(); !failed || message != "needs the TF2 extension" {
		t.Errorf("FailState() = %q, %v; want the plugin's error", message, failed)
	}
	if len(s.Output()) != 0 {
		t.Errorf("Output() = %q, want OnPluginStart not to run", s.Output())
	}
}

func TestServer_StartRunsAskPluginLoad2ThenAnnouncesEveryLibrary(t *testing.T) {
	s := loadServer(t, `
public APLRes AskPluginLoad2(Handle myself, bool late, char[] error, int err_max)
{
	RegPluginLibrary("mine");
	PrintToServer("ask %d %d", myself == GetMyHandle(), late);
	return APLRes_Success;
}
public void OnPluginStart() { PrintToServer("start"); }
public void OnLibraryAdded(const char[] name) { PrintToServer("added %s", name); }
public void OnAllPluginsLoaded() { PrintToServer("all loaded"); }
`)
	s.AddLibrary("SteamWorks")

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"ask 1 0", "start", "added SteamWorks", "added __CanTestFeatures__", "added mine", "all loaded"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestServer_AddAndRemoveLibraryRunTheLibraryForwardsOnceStarted(t *testing.T) {
	s := loadServer(t, `
public void OnLibraryAdded(const char[] name) { PrintToServer("added %s", name); }
public void OnLibraryRemoved(const char[] name) { PrintToServer("removed %s %d", name, LibraryExists(name)); }
`)
	s.RemoveLibrary(canTestFeatures)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	s.AddLibrary("updater")
	s.AddLibrary("updater")
	s.RemoveLibrary("updater")
	s.RemoveLibrary("updater")

	if got, want := s.Output(), []string{"added updater", "removed updater 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if s.LibraryExists("updater") {
		t.Error("LibraryExists(updater) = true after RemoveLibrary")
	}
}

func TestServer_StartMapEndsTheRunningMapFirst(t *testing.T) {
	s := loadServer(t, `
public void OnMapInit(const char[] mapName) { PrintToServer("init %s", mapName); }
public void OnMapStart() { PrintToServer("start"); }
public void OnMapEnd() { char map[64]; GetCurrentMap(map, sizeof(map)); PrintToServer("end %s", map); }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.StartMap("cp_dustbowl"); err != nil {
		t.Fatal(err)
	}
	if err := s.StartMap("cp_gravelpit"); err != nil {
		t.Fatal(err)
	}

	want := []string{"init cp_dustbowl", "start", "end cp_dustbowl", "init cp_gravelpit", "start"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestServer_TimeMovesWithGameTimeFromTheTimeSet(t *testing.T) {
	s := loadServer(t, ``)
	if !s.Time().Equal(defaultClock) {
		t.Errorf("Time() = %v at start, want %v", s.Time(), defaultClock)
	}
	if err := s.Advance(10); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2031, time.March, 4, 5, 6, 7, 0, time.UTC)

	s.SetTime(at)
	if err := s.Advance(60); err != nil {
		t.Fatal(err)
	}

	if want := at.Add(time.Minute); !s.Time().Equal(want) {
		t.Errorf("Time() = %v, want %v", s.Time(), want)
	}
}

func TestServer_SetCommandLineIsWhatCommandLineReturns(t *testing.T) {
	s := loadServer(t, ``)
	if s.CommandLine() != s.game.commandLine() {
		t.Errorf("CommandLine() = %q, want the default", s.CommandLine())
	}

	s.SetCommandLine("srcds -insecure")

	if s.CommandLine() != "srcds -insecure" {
		t.Errorf("CommandLine() = %q, want srcds -insecure", s.CommandLine())
	}
}

func TestServer_SetMapCycleIsWhatMapCycleReturns(t *testing.T) {
	s := loadServer(t, ``)
	maps := []string{"koth_harvest_final"}

	s.SetMapCycle(maps)
	maps[0] = "changed"

	if got := s.MapCycle(); !slices.Equal(got, []string{"koth_harvest_final"}) {
		t.Errorf("MapCycle() = %q, want a copy of the maps set", got)
	}
}

func TestServer_GameDataAddressesAreDistinctPerEntryKind(t *testing.T) {
	s := loadServer(t, ``)

	address, signature := s.GameDataAddress("Rules"), s.GameDataSignature("Rules")

	if address == signature || address != s.GameDataAddress("Rules") || signature != s.GameDataSignature("Rules") {
		t.Errorf("GameDataAddress() = %#x and GameDataSignature() = %#x, want two stable, distinct addresses", address, signature)
	}
}

func TestServer_ClientConVarReadsBackWhatSetClientConVarSet(t *testing.T) {
	s := loadServer(t, ``)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, err := s.ConnectClient("Alice", ClientHuman, 0)
	if err != nil {
		t.Fatal(err)
	}

	if err = s.SetClientConVar(client, "cl_language", "german"); err != nil {
		t.Fatal(err)
	}

	if value, ok := s.ClientConVar(client, "cl_language"); !ok || value != "german" {
		t.Errorf("ClientConVar() = %q, %t; want german", value, ok)
	}
	if _, ok := s.ClientConVar(client, "missing"); ok {
		t.Error("ClientConVar(missing) = ok, want not found")
	}
	if err = s.SetClientConVar(5, "cl_language", "german"); !errors.Is(err, ErrNoClient) {
		t.Errorf("SetClientConVar(empty slot) = %v, want ErrNoClient", err)
	}
}

func TestServer_ClientFlagsReadsBackWhatSetClientFlagsSet(t *testing.T) {
	s := loadServer(t, ``)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, err := s.ConnectClient("Alice", ClientHuman, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.ClientFlags(client); got != 0 {
		t.Errorf("ClientFlags() = %b before SetClientFlags, want 0", got)
	}

	if err = s.SetClientFlags(client, 1<<14); err != nil {
		t.Fatal(err)
	}

	if got := s.ClientFlags(client); got != 1<<14 {
		t.Errorf("ClientFlags() = %b, want %b", got, 1<<14)
	}
	if err = s.SetClientFlags(5, 1); !errors.Is(err, ErrNoClient) {
		t.Errorf("SetClientFlags(empty slot) = %v, want ErrNoClient", err)
	}
}

func TestServer_StartFailsAPluginThatRequiresAnotherGamesExtension(t *testing.T) {
	s := loadServer(t, `
#define REQUIRE_EXTENSIONS
#include <tf2>
public void OnPluginStart() { PrintToServer("started"); }
`, WithGame("cstrike"))

	err := s.Start()

	if !errors.Is(err, ErrPluginFailed) || len(s.Output()) != 0 {
		t.Errorf("Start() = %v with output %q, want ErrPluginFailed before OnPluginStart", err, s.Output())
	}
	if state, _ := s.FailState(); state != `Required extension "TF2 Tools" file("game.tf2.ext") not running` {
		t.Errorf("FailState() = %q, want the missing extension", state)
	}
}

func TestServer_StartLoadsAPluginWhereItsGameExtensionIsOptionalOrRunning(t *testing.T) {
	for _, c := range []struct{ game, source string }{
		{"tf", "#define REQUIRE_EXTENSIONS\n#include <tf2>"},
		{"csgo", "#define REQUIRE_EXTENSIONS\n#include <cstrike>"},
		{"cstrike", "#undef REQUIRE_EXTENSIONS\n#include <tf2>"},
	} {
		s := loadServer(t, c.source+"\npublic void OnPluginStart() { PrintToServer(\"started\"); }\n", WithGame(c.game))

		if err := s.Start(); err != nil || len(s.Output()) != 1 {
			t.Errorf("%s: Start() = %v with output %q, want the plugin started", c.game, err, s.Output())
		}
	}
}
