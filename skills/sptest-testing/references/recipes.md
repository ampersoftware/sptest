# Recipes

Patterns for testing common kinds of plugin behaviour. Each assumes a test file starting with
`#include "myplugin.sp"` and `#include <sptest>`.

## Commands

```sourcepawn
public void Test_HelloGreetsTheCaller()
{
    int client = SPTest_ConnectClient("Alice");
    SPTest_RunCommand(client, "sm_hello %s", "world");          // formatted like Format
    SPTest_AssertMessage(client, MessageDest_Console, "Hello Alice");    // ReplyToCommand from the console
}

public void Test_ServerConsoleCanReload()
{
    SPTest_RunCommand(0, "sm_myplugin_reload");                  // 0 = server console
    SPTest_AssertOutputContains("reloaded");
}
```

`SPTest_RunCommand` runs `OnClientCommand`, then the command's listeners (`AddCommandListener`), then the registered
command; `Plugin_Handled` from any of them stops the rest. Clients connect with no admin flags, so admin commands
reply `[SM] You do not have access to this command.`; give a client flags with `SPTest_SetClientFlags(client,
ADMFLAG_CONFIG)` (or `ADMFLAG_ROOT`) to run them as an admin, or run them as the console (client 0). A command needs
all of its flags unless the client has root, as in SourceMod; assert what a plugin grants with `GetUserFlagBits`.

### Chat

Chat is the `say` (or `say_team`) command, handled the way SourceMod does:

```sourcepawn
public void Test_BangCommandRepliesInChat()
{
    int client = SPTest_ConnectClient("Alice");
    SPTest_RunCommand(client, "say !hello");                    // OnClientSayCommand, then sm_hello
    SPTest_AssertMessage(client, MessageDest_Chat, "Hello Alice");      // replies to a chat trigger go to chat
}

public void Test_FiltersSwearing()
{
    int client = SPTest_ConnectClient("Alice");
    SPTest_RunCommand(client, "say darn");
    SPTest_AssertEquals(1, g_Filtered);                         // the plugin's OnClientSayCommand counted it
}
```

`OnClientSayCommand` runs first and can block the message with `Plugin_Handled`. A message starting with `!` or `/`
and naming a registered command (`hello` or `sm_hello`) runs it; `/` is silent, so `OnClientSayCommand_Post` doesn't run
for it. `IsChatTrigger()` is true while the trigger's command runs. `say` listeners (`AddCommandListener`) run too.

## Events

```sourcepawn
public void Test_CountsKills()
{
    int killer = SPTest_ConnectClient("Killer");
    int victim = SPTest_ConnectClient("Victim");

    Event event = CreateEvent("player_death");
    event.SetInt("userid", GetClientUserId(victim));
    event.SetInt("attacker", GetClientUserId(killer));
    event.Fire();

    SPTest_AssertEquals(1, g_Kills[killer]);
}
```

Event hooks run straight away; `EventHookMode_Pre` hooks can block or change the event. The game fires nothing on its
own — fire every event the code under test waits for, in the game's order (e.g. `teamplay_round_start` then
`player_spawn`).

## Timers and frames

```sourcepawn
public void Test_AnnouncesEveryMinute()
{
    SPTest_Advance(60.0);
    SPTest_AssertOutputContains("Next announcement");
    SPTest_Advance(60.0);
    SPTest_AssertEquals(2, g_Announcements);
}

public void Test_RemovedOnTheNextFrame()
{
    int e = SPTest_CreateEntity("tf_ammo_pack");
    SPTest_Wait();                                    // RemoveEntity is deferred to frame end
    SPTest_Assert(!IsValidEntity(e));
}
```

`SPTest_Wait(n)` runs `n` frames (timers due by then fire, `OnGameFrame` runs). `SPTest_Advance(seconds)` runs as many
frames as it takes (a frame is 1/66.67 s). `RequestFrame(callback, data)` runs on the next frame, and so do lines the
plugin sent with `ServerCommand`: one `SPTest_Wait()` covers both.

```sourcepawn
public void Test_ExecutesTheConfigNextFrame()
{
    SPTest_RunCommand(0, "sm_myplugin_apply");               // the plugin ServerCommand("mp_timelimit 10")
    SPTest_Wait();
    SPTest_AssertConVar("mp_timelimit", "10");
}
```

The wall clock (`GetTime`, `FormatTime`) starts at 2025-01-01 00:00:00 UTC and moves on with game time, so
`SPTest_Advance(3600.0)` is an hour later. `GetMapTimeLeft` reads `mp_timelimit` (register it with `SPTest_GameConVar`).

## Convars

```sourcepawn
public void BeforePluginStart()
{
    SPTest_GameConVar("mp_timelimit", "30");         // game convars must be registered to exist
}

public void Test_ReactsToItsConVar()
{
    SPTest_SetConVar("sm_myplugin_enabled", "0");    // runs change hooks
    SPTest_CreateEntity("func_smokevolume");
    SPTest_Wait();
    SPTest_AssertEntityExists("func_smokevolume");
}

public void Test_ConfigSetsQuota()
{
    SPTest_AssertConVar("tf_bot_quota", "16");
}
```

Plugin convars created by `CreateConVar` exist after `OnPluginStart`, with their bounds and flags. `AutoExecConfig` is
a no-op (no cfg file is executed): set the values the config would have set with `SPTest_SetConVar` or `"convars"` in
`sptest.json`.

### Client convars

```sourcepawn
public void Test_GreetsInTheClientsLanguage()
{
    int client = SPTest_ConnectClient("Alice");
    SPTest_SetClientConVar(client, "cl_language", "german");
    SPTest_RunCommand(client, "sm_lang");                    // the plugin QueryClientConVar(client, "cl_language", ...)
    SPTest_Wait();                                           // the answer arrives on the next frame
    SPTest_AssertMessage(client, MessageDest_Chat, "Hallo");
}
```

A convar never set answers `ConVarQuery_NotFound`. `GetClientInfo` reads the same values immediately;
`SetFakeClientConVar` sets them for bots. `SPTest_SetClientIP(client, "203.0.113.5:27005")` sets what `GetClientIP` reads.

## Configs and gamedata

`gameRoot` in `sptest.json` (or `--game-root`) is the stand-in for `addons/sourcemod`: point it at the directory holding
the plugin's `configs/` and `gamedata/`. `BuildPath(Path_SM, ...)` resolves against it; `LoadGameConfigFile("x")` reads
`gamedata/x.txt`, and SDK call setup and DHooks are checked against that real file.

```sourcepawn
public void BeforePluginStart()
{
    SPTest_SetGameRoot("tests/fixtures/broken-config");   // relative to the configured game root
}

public void Test_FailsOnABrokenConfig()
{
    SPTest_AssertFailState("could not read");
}
```

Keep per-test fixture roots under a test fixtures directory rather than editing the real config.

## Games

The server runs as TF2 unless `"game"` in `sptest.json`, the `SPTEST_GAME` environment variable or `--game` (in that
order, the last winning; `sptest.WithGame` in Go) names another game folder: `cstrike`, `csgo`, `dod`, `hl2mp`,
`left4dead`, `left4dead2`, `nucleardawn`, `contagion`, `swarm`, `portal2`, `insurgency`, `doi`, `bms`, `berimbau`,
`pvkii` or `vietnam`. The game decides:

- what `GetEngineVersion`, `GuessSDKVersion`, `GetGameFolderName` and `GetGameDescription` report;
- which gamedata `Games` blocks apply: `#default`, the block named after the folder or description, and `#default`
  sections after a `#supported` block that names the game or its engine;
- the tick rate (`GetTickInterval`, timers, `Advance`): 66.67 on Source 2009 games, 64 on CS:GO, Insurgency and Day of
  Infamy, 30 on the Left 4 Dead branch;
- which game extension runs: TF2 Tools (`tf2.inc`) only on `tf`, CS Tools (`cstrike.inc`) on `cstrike` and `csgo`. A
  plugin that requires the other game's extension fails to load, as on a real server; with it optional, its natives
  are unbound and `GetFeatureStatus` reports them unavailable.

To check a plugin works on every game it supports, run the same tests once per game in CI:

```yaml
strategy:
  matrix:
    game: [tf, cstrike, csgo]
steps:
  - run: sptest test scripting --game ${{ matrix.game }}
```

or, with sptest's reusable workflow, which names each game's coverage artifact `sptest-coverage-<game>`:

```yaml
jobs:
  tests:
    strategy:
      matrix:
        game: [tf, cstrike, csgo]
    uses: ampersoftware/sptest/.github/workflows/sptest.yml@main
    with:
      paths: scripting/...
      game: ${{ matrix.game }}
```

A test that only makes sense on some games checks `GetEngineVersion()` and calls `SPTest_Skip`.

The CS Tools natives record what they do (`CS_RespawnPlayer(1)`, `CS_SwitchTeam(1, 3)`, `CS_TerminateRound(5, 7)`,
`CS_DropWeapon(1, 34, false)`, `CS_UpdateClientModel(1)`). `CS_TerminateRound` and `CS_DropWeapon` run
`CS_OnTerminateRound` / `CS_OnCSWeaponDrop` first unless `blockhook` is set. Clan tags, team scores, MVPs and (CS:GO
only, as in SourceMod) contribution scores and assists are kept for the getters. The weapon ID and price natives
need the game's weapon data and stay unbound: stub them.

## Clients and teams (TF2)

```sourcepawn
public void Test_MovesBotsToRed()
{
    int bot = SPTest_ConnectClient("bot", ClientKind_Bot);       // OnClientPutInServer etc. run
    SPTest_AssertEquals(TFTeam_Red, TF2_GetClientTeam(bot));
}

public void Test_RespawnsEngineersOnBlue()
{
    int client = SPTest_ConnectClient("Alice");
    ChangeClientTeam(client, view_as<int>(TFTeam_Blue));                          // sets the team (and is recorded)
    SetEntProp(client, Prop_Send, "m_iClass", view_as<int>(TFClass_Engineer));    // what TF2_GetPlayerClass reads
    SPTest_RunCommand(client, "sm_respawn");
    SPTest_AssertCalled("TF2_RespawnPlayer(1)");
}
```

Clients join on no team, no class, dead, with no admin flags (`SPTest_SetClientFlags` gives them some). The game doesn't react to changes (no death on team
change, no `player_team` event), so set the state the code reads and fire the events yourself. `TF2_SetPlayerClass` is
not modelled: set `m_iClass`, or mock it when the plugin calls it. `SPTest_ConnectClient` fails the test if `OnClientConnect`
rejects the client; to test a rejection, call the plugin's `OnClientConnect` directly with a buffer and check its
return value and reason. `SPTest_DisconnectClient(client)` frees the slot and runs the disconnect forwards.

## Entities and inputs

Entities created by the test or the plugin fire `OnEntityCreated`; removed ones fire `OnEntityDestroyed` when the frame
ends. Entity references (`EntIndexToEntRef`) carry a serial, so a reference kept to a removed entity resolves to -1
even after its index is reused — test that stale-reference path by removing, `SPTest_Wait()`ing and creating another.
Set what `GetEntityNetClass` gives with `SPTest_SetEntityNetClass(entity, "CObjectSentrygun")`; `FindSendPropInfo`
and `GetEntData`/`SetEntData` work on the same props as `GetEntProp`.

```sourcepawn
public void Test_SetsTheRoundTimer()
{
    int timer = SPTest_CreateEntity("team_round_timer");
    SPTest_AssertEntityInput(timer, "SetTime", "42");    // SetVariantInt(42) + AcceptEntityInput(timer, "SetTime")
}

public void Test_SpawnsOneSentry()
{
    SPTest_RunCommand(SPTest_ConnectClient("Engie"), "sm_sentry");
    SPTest_AssertEntityCount("obj_sentrygun", 1);
    SPTest_AssertEquals(3, GetEntProp(FindEntityByClassname(-1, "obj_sentrygun"), Prop_Send, "m_iUpgradeLevel"));
}
```

## Damage (SDKHooks)

```sourcepawn
public void Test_BuildingsTakeNoDamageFromBots()
{
    int bot = SPTest_ConnectClient("bot", ClientKind_Bot);
    int sentry = SPTest_CreateEntity("obj_sentrygun");        // OnEntityCreated → plugin hooks OnTakeDamage
    SPTest_AssertFloatEquals(0.0, SPTest_DamageEntity(sentry, bot, 50.0));
}
```

## Detours (DHooks) and game memory

```sourcepawn
public void Test_RespawnRoomBlocksRed()
{
    int room = SPTest_CreateEntity("func_respawnroom");
    StoreToAddress(GetEntityAddress(room) + view_as<Address>(16), 2, NumberType_Int32); // what the detour reads
    float point[3] = {1.0, 2.0, 3.0};
    any within;
    SPTest_AssertEquals(MRES_Supercede, SPTest_CallDetour("PointIsWithin", within, room, point));
    SPTest_AssertEquals(false, within);
}
```

The detour name is the gamedata function name. The plugin must have created and enabled the detour (usually in
`OnPluginStart`), and gamedata must be under the game root.

Gamedata `Addresses` and `Signatures` also resolve to zeroed fake blocks: lay out what the plugin reads from
`GameData.GetAddress("x")` by getting the same address in the test and storing to it:

```sourcepawn
GameData gd = new GameData("myplugin.games");
StoreToAddress(gd.GetAddress("g_pGameRules") + view_as<Address>(8), 1, NumberType_Int32);
delete gd;
```

## SDK calls

`SDKCall` is recorded with its rendered arguments; assert on the text:

```sourcepawn
SPTest_AssertCalled("SDKCall(");
SPTest_AssertEquals(1, SPTest_CountCalls("ForceRespawn"));
```

## Randomness

```sourcepawn
public void Test_GoldenWrenchOnRoll1()
{
    SPTest_ForceRandomInt(1);                        // next GetRandomInt returns 1 (must be within its bounds)
    int wrench = SPTest_CreateEntity("tf_weapon_wrench");
    SPTest_AssertEquals(wrench, g_Golden);
}
```

`SPTest_ForceRandomInt`/`SPTest_ForceRandomFloat` values queue in call order. `SetRandomSeed` (SourceMod's) gives repeatable sequences.

## Map changes

```sourcepawn
public void Test_ResetsOnMapChange()
{
    g_Score = 10;
    SPTest_StartMap("ctf_2fort");                    // OnMapStart, OnAutoConfigsBuffered, OnConfigsExecuted
    SPTest_AssertEquals(0, g_Score);
}
```

The starting map is `itemtest` unless `"map"` in `sptest.json` sets another. A map change runs `OnMapEnd` for the
running map, kills timers created with `TIMER_FLAG_NO_MAPCHANGE`, clears precached models/sounds, then runs
`OnMapInit` and the start forwards. `IsMapValid`/`FindMap` know the current map (and, from Go, the map cycle set with
`sourcemod.WithMapCycle`, which `ReadMapList` returns).

## Libraries and optional dependencies

```sourcepawn
public void BeforePluginStart() { SPTest_AddLibrary("updater"); SPTest_StubNative("Updater_AddPlugin"); }
public void Test_RegistersWithUpdater() { SPTest_AssertNativeCalled("Updater_AddPlugin", 1); }
```

Leave the library out in another test to cover the path where it's missing. Added in `BeforePluginStart`, a library
reaches the plugin's `OnLibraryAdded` after `OnPluginStart`; added during a test, straight away. A plugin's own
`RegPluginLibrary` makes `LibraryExists` true for its name.

## A library plugin's own API (natives and forwards)

`AskPluginLoad2` runs, so `CreateNative` and `RegPluginLibrary` work and the test file can call the plugin's natives as
another plugin would. `CreateGlobalForward` calls the public with the forward's name, so the test can declare it to
receive the forward:

```sourcepawn
#include "myapi.sp"          // AskPluginLoad2: CreateNative("MyApi_GetPoints", ...), g_OnPoints = new GlobalForward("MyApi_OnPoints", ...)
#include <sptest>

int g_Received = -1;

public void MyApi_OnPoints(int client, int points) { g_Received = points; }

public void Test_NativeReturnsPoints()
{
    int client = SPTest_ConnectClient("Alice");
    SPTest_RunCommand(client, "sm_addpoints 5");
    SPTest_AssertEquals(5, MyApi_GetPoints(client));
    SPTest_AssertEquals(5, g_Received);
}
```

`ThrowNativeError` raises a script error in the caller, which fails the test, so keep native tests to valid calls (or
call the native's implementing function directly to check what it does with bad input). Natives of *other* plugins the
plugin calls are still unbound: mock them (see test-doubles.md). If `AskPluginLoad2` returns `APLRes_Failure`, the plugin
fails to load with its error, which `SPTest_AssertFailState("...")` checks.

## HUD text and other messages

`ShowHudText`/`ShowSyncHudText` are messages on `MessageDest_Hud`, checked with `SPTest_AssertMessage(client,
MessageDest_Hud, "text")` (`ClearSyncHud` draws an empty one); `LogToGame` is output, as `L text`. Panels and dialogs are recorded: `SPTest_AssertCalled("ShowVGUIPanel(1, ")`.

## Testing helper functions directly

Since the plugin is compiled into the test file, a pure helper can be called directly:

```sourcepawn
public void Test_ParsesDurations()
{
    SPTest_AssertEquals(90, ParseDuration("1m30s"));
    SPTest_AssertEquals(-1, ParseDuration("garbage"));
}
```

Prefer driving the plugin through its entry points for behaviour; use direct calls for parsing/maths helpers.

## Skipping and warning

```sourcepawn
public void Test_UpgradesStationInMvM()
{
    SPTest_Skip("needs the MvM upgrade schema, which the fake server does not model");
}
```

`SPTest_Warn("...")` passes with a note; use it for checks the test cannot make, not to silence failures.
