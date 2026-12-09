# Recipes

Patterns for testing common kinds of plugin behaviour. Each assumes a test file starting with
`#include "myplugin.sp"` and `#include <sptest>`.

## Commands

```sourcepawn
public void Test_HelloGreetsTheCaller()
{
    int client = ConnectClient("Alice");
    RunCommand(client, "sm_hello %s", "world");          // formatted like Format
    AssertOutputContains("[console #1] Hello Alice");    // ReplyToCommand from console → [console #N]
}

public void Test_ServerConsoleCanReload()
{
    RunCommand(0, "sm_myplugin_reload");                  // 0 = server console
    AssertOutputContains("reloaded");
}
```

`RunCommand` runs `OnClientCommand`, then the command's listeners (`AddCommandListener`), then the registered
command; `Plugin_Handled` from any of them stops the rest. Chat is the `say` command: `RunCommand(client, "say hi")`
reaches `say` listeners, but SourceMod's chat-trigger translation (`!hello` to `sm_hello`) is not modelled, so run
`sm_hello` directly. Clients have no admin flags, so admin commands reply `[SM] You do not have access to this
command.`; run them as the console (client 0) to test the command itself.

## Events

```sourcepawn
public void Test_CountsKills()
{
    int killer = ConnectClient("Killer");
    int victim = ConnectClient("Victim");

    Event event = CreateEvent("player_death");
    event.SetInt("userid", GetClientUserId(victim));
    event.SetInt("attacker", GetClientUserId(killer));
    event.Fire();

    AssertEquals(1, g_Kills[killer]);
}
```

Event hooks run straight away; `EventHookMode_Pre` hooks can block or change the event. The game fires nothing on its
own — fire every event the code under test waits for, in the game's order (e.g. `teamplay_round_start` then
`player_spawn`).

## Timers and frames

```sourcepawn
public void Test_AnnouncesEveryMinute()
{
    Advance(60.0);
    AssertOutputContains("Next announcement");
    Advance(60.0);
    AssertEquals(2, g_Announcements);
}

public void Test_RemovedOnTheNextFrame()
{
    int e = CreateEntity("tf_ammo_pack");
    Wait();                                    // RemoveEntity is deferred to frame end
    Assert(!IsValidEntity(e));
}
```

`Wait(n)` runs `n` frames (timers due by then fire, `OnGameFrame` runs). `Advance(seconds)` runs as many frames as it
takes. `RequestFrame` is not modelled; mock it if the plugin uses it.

## Convars

```sourcepawn
public void BeforePluginStart()
{
    GameConVar("mp_timelimit", "30");         // game convars must be registered to exist
}

public void Test_ReactsToItsConVar()
{
    SetConVar("sm_myplugin_enabled", "0");    // runs change hooks
    CreateEntity("func_smokevolume");
    Wait();
    AssertEntityExists("func_smokevolume");
}

public void Test_ConfigSetsQuota()
{
    AssertConVar("tf_bot_quota", "16");
}
```

Plugin convars created by `CreateConVar` exist after `OnPluginStart`. `AutoExecConfig` is a no-op (no cfg file is
executed): set the values the config would have set with `SetConVar` or `"convars"` in `sptest.json`.

## Configs and gamedata

`gameRoot` in `sptest.json` (or `--game-root`) is the stand-in for `addons/sourcemod`: point it at the directory holding
the plugin's `configs/` and `gamedata/`. `BuildPath(Path_SM, ...)` resolves against it; `LoadGameConfigFile("x")` reads
`gamedata/x.txt`, and SDK call setup and DHooks are checked against that real file.

```sourcepawn
public void BeforePluginStart()
{
    SetGameRoot("tests/fixtures/broken-config");   // relative to the configured game root
}

public void Test_FailsOnABrokenConfig()
{
    AssertFailState("could not read");
}
```

Keep per-test fixture roots under a test fixtures directory rather than editing the real config.

## Clients and teams (TF2)

```sourcepawn
public void Test_MovesBotsToRed()
{
    int bot = ConnectClient("bot", ClientKind_Bot);       // OnClientPutInServer etc. run
    AssertEquals(TFTeam_Red, TF2_GetClientTeam(bot));
}

public void Test_RespawnsEngineersOnBlue()
{
    int client = ConnectClient("Alice");
    ChangeClientTeam(client, view_as<int>(TFTeam_Blue));                          // sets the team (and is recorded)
    SetEntProp(client, Prop_Send, "m_iClass", view_as<int>(TFClass_Engineer));    // what TF2_GetPlayerClass reads
    RunCommand(client, "sm_respawn");
    AssertCalled("TF2_RespawnPlayer(1)");
}
```

Clients join on no team, no class, dead, with no admin flags. The game doesn't react to changes (no death on team
change, no `player_team` event), so set the state the code reads and fire the events yourself. `TF2_SetPlayerClass` is
not modelled: set `m_iClass`, or mock it when the plugin calls it. `ConnectClient` fails the test if `OnClientConnect`
rejects the client; to test a rejection, call the plugin's `OnClientConnect` directly with a buffer and check its
return value and reason. `DisconnectClient(client)` frees the slot and runs the disconnect forwards.

## Entities and inputs

```sourcepawn
public void Test_SetsTheRoundTimer()
{
    int timer = CreateEntity("team_round_timer");
    AssertEntityInput(timer, "SetTime", "42");    // SetVariantInt(42) + AcceptEntityInput(timer, "SetTime")
}

public void Test_SpawnsOneSentry()
{
    RunCommand(ConnectClient("Engie"), "sm_sentry");
    AssertEntityCount("obj_sentrygun", 1);
    AssertEquals(3, GetEntProp(FindEntityByClassname(-1, "obj_sentrygun"), Prop_Send, "m_iUpgradeLevel"));
}
```

## Damage (SDKHooks)

```sourcepawn
public void Test_BuildingsTakeNoDamageFromBots()
{
    int bot = ConnectClient("bot", ClientKind_Bot);
    int sentry = CreateEntity("obj_sentrygun");        // OnEntityCreated → plugin hooks OnTakeDamage
    AssertFloatEquals(0.0, DamageEntity(sentry, bot, 50.0));
}
```

## Detours (DHooks) and game memory

```sourcepawn
public void Test_RespawnRoomBlocksRed()
{
    int room = CreateEntity("func_respawnroom");
    StoreToAddress(GetEntityAddress(room) + view_as<Address>(16), 2, NumberType_Int32); // what the detour reads
    float point[3] = {1.0, 2.0, 3.0};
    any within;
    AssertEquals(MRES_Supercede, CallDetour("PointIsWithin", within, room, point));
    AssertEquals(false, within);
}
```

The detour name is the gamedata function name. The plugin must have created and enabled the detour (usually in
`OnPluginStart`), and gamedata must be under the game root.

## SDK calls

`SDKCall` is recorded with its rendered arguments; assert on the text:

```sourcepawn
AssertCalled("SDKCall(");
AssertEquals(1, CountCalls("ForceRespawn"));
```

## Randomness

```sourcepawn
public void Test_GoldenWrenchOnRoll1()
{
    ForceRandomInt(1);                        // next GetRandomInt returns 1 (must be within its bounds)
    int wrench = CreateEntity("tf_weapon_wrench");
    AssertEquals(wrench, g_Golden);
}
```

`ForceRandomInt`/`ForceRandomFloat` values queue in call order. `SetRandomSeed` (SourceMod's) gives repeatable sequences.

## Map changes

```sourcepawn
public void Test_ResetsOnMapChange()
{
    g_Score = 10;
    StartMap("ctf_2fort");                    // OnMapStart, OnAutoConfigsBuffered, OnConfigsExecuted
    AssertEquals(0, g_Score);
}
```

The starting map is `itemtest` unless `"map"` in `sptest.json` sets another. `OnMapEnd` is not run; timers created
with `TIMER_FLAG_NO_MAPCHANGE` are killed.

## Libraries and optional dependencies

```sourcepawn
public void BeforePluginStart() { AddLibrary("updater"); StubNative("Updater_AddPlugin"); }
public void Test_RegistersWithUpdater() { AssertNativeCalled("Updater_AddPlugin", 1); }
```

Leave the library out in another test to cover the path where it's missing.

## Testing helper functions directly

Since the plugin is compiled into the test file, a pure helper can be called directly:

```sourcepawn
public void Test_ParsesDurations()
{
    AssertEquals(90, ParseDuration("1m30s"));
    AssertEquals(-1, ParseDuration("garbage"));
}
```

Prefer driving the plugin through its entry points for behaviour; use direct calls for parsing/maths helpers.

## Skipping and warning

```sourcepawn
public void Test_UpgradesStationInMvM()
{
    Skip("needs the MvM upgrade schema, which the fake server does not model");
}
```

`Warn("...")` passes with a note; use it for checks the test cannot make, not to silence failures.
