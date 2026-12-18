# sptest

Test SourceMod plugins without a game server.

sptest compiles your plugin with the real SourcePawn compiler, runs it in a SourcePawn VM written in pure Go on a
fake SourceMod server, and lets you write tests in SourcePawn, Pest style:

```sourcepawn
// scripting/myplugin_test.sp
#include "myplugin.sp"
#include <sptest>

public void Test_RemovesSmokeVolumes()
{
    SPTest_CreateEntity("func_smokevolume");
    SPTest_Wait();
    SPTest_AssertEntityDoesntExist("func_smokevolume");
}
```

```shell
$ sptest test scripting/myplugin_test.sp
  Compiling scripting/myplugin_test.sp ................................... DONE
  Test_RemovesSmokeVolumes ................................................. 1ms

   PASS  1 tests passed (790ms).
```

Like `go test`, `sptest test` only runs files whose names end in `_test.sp`. Its arguments can be files, directories,
glob patterns or `dir/...` for a directory and everything under it, and with none it runs the current directory:

```shell
$ sptest test                       # every *_test.sp in the current directory
$ sptest test scripting             # every *_test.sp in scripting/
$ sptest test "scripting/*_test.sp" # the files the glob matches
$ sptest test ./...                 # every *_test.sp here and below (hidden directories skipped)
```

## Installing

```shell
go install github.com/ampersoftware/sptest/cmd/sptest@latest
```

The SourcePawn compiler and SourceMod's includes are downloaded on first use and cached (`SPTEST_CACHE` overrides
where). Nothing from SourceMod is bundled.

## Writing tests

A test file includes the plugin's source and `<sptest>`, then declares a `public void Test_...()` per test. Because
the plugin is compiled into the test file, tests can call its functions and read its globals directly.

Every test runs on a fresh server: `BeforePluginStart()` (if you declare it), then `OnPluginStart`, `OnMapStart` and
`OnConfigsExecuted`, then the test. A failed assertion or a script error ends the test and reports the file and line.

A test can also pass with a warning, for something you should know about without failing the run. A test that makes
no assertions is reported as risky, since it would pass whatever the plugin did, and `SPTest_Warn(message, ...)` adds a
warning of your own. Warnings are listed after the run and do not change the exit code. When a test's only check is
that nothing goes wrong, say so with `SPTest_ExpectNoErrors()`: it counts as an assertion.

`SPTest_Skip(reason, ...)` ends a test as skipped, neither passed nor failed, and the output shows the reason under it.

```sourcepawn
public void BeforePluginStart()
{
    // Convars the game defines, which the plugin finds with FindConVar.
    SPTest_GameConVar("tf_bot_quota", "0");
}

public void Test_AppliesBotConfig()
{
    SPTest_AssertConVar("tf_bot_quota", "16");
    SPTest_Assert(g_hBotNames.Length > 0, "expected bot names from the config");
}
```

| Driving the server                                  | Assertions                                     |
|-----------------------------------------------------|------------------------------------------------|
| `SPTest_CreateEntity(classname)` spawns like the map would | `SPTest_Assert(condition, message, ...)`              |
| `SPTest_Wait(frames = 1)` runs frames (deferred removals)  | `SPTest_AssertEquals(expected, actual, message, ...)` |
| `SPTest_Advance(seconds)` runs frames, firing timers       | `SPTest_AssertFloatEquals` / `SPTest_AssertStrEquals`        |
| `SPTest_SetConVar(name, value)` runs change hooks          | `SPTest_AssertEntityExists` / `SPTest_AssertEntityDoesntExist` / `SPTest_AssertEntityCount` |
| `SPTest_StartMap(map)`                                     | `SPTest_AssertConVar(name, value)`                    |
| `SPTest_GameConVar(name, value)` registers a game convar   | `SPTest_AssertOutputContains(text)`                   |
|                                                     | `SPTest_AssertFailState(text)` / `SPTest_Fail(message, ...)` |
|                                                     | `SPTest_ExpectNoErrors()` / `SPTest_Warn(message, ...)`      |
|                                                     | `SPTest_Skip(reason, ...)`                            |

Game events are fired with SourceMod's own API, which runs the plugin's hooks straight away:

```sourcepawn
Event event = CreateEvent("player_death");
event.SetInt("userid", 2);
event.Fire();   // or FireEvent(event)
```

### Clients, commands and the game

`SPTest_ConnectClient(name, kind = ClientKind_Human)` connects a player or a bot (`ClientKind_Bot`, `ClientKind_SourceTV`,
`ClientKind_Replay`) to the lowest free slot and runs the connection forwards, so `OnClientPutInServer` and friends
run. The client joins with no team, no class and dead; set it up with the plugin's own natives
(`TF2_ChangeClientTeam`, `TF2_SetPlayerClass`, `TF2_RespawnPlayer`). `SPTest_DisconnectClient(client)` takes it out again.

```sourcepawn
public void Test_MovesBotsToRed()
{
    int bot = SPTest_ConnectClient("bot", ClientKind_Bot);
    SPTest_AssertEquals(TFTeam_Red, TF2_GetClientTeam(bot));

    int player = SPTest_ConnectClient("Alice");
    SPTest_RunCommand(player, "jointeam blue");
    SPTest_AssertOutputContains("[chat #2] You can't join BLU");   // messages to clients land in the output
}
```

| The game                                                       | What the plugin did                                       |
|----------------------------------------------------------------|-----------------------------------------------------------|
| `SPTest_RunCommand(client, command, ...)` (0 is the server console)    | `SPTest_AssertEntityInput(entity, input, value = "")`            |
| `SPTest_DamageEntity(victim, attacker, damage)` runs `OnTakeDamage`    | `SPTest_AssertCalled(text)` / `SPTest_AssertNotCalled(text)` / `SPTest_CountCalls(text)` |
| `SPTest_CallDetour(name, returnValue, this, ...)` runs a DHooks detour | `SPTest_AssertNativeCalled(name, times)` (see below)              |
| `SPTest_DefineItem(itemdef, slot)` for `EquipPlayerWeapon`             |                                                           |
| `SPTest_ForceRandomInt(value)` / `SPTest_ForceRandomFloat(value)`             |                                                           |
| `SPTest_SetGameRoot(path)` in `BeforePluginStart`                      |                                                           |

Natives whose effect lives outside the fake server (`SDKCall`, `ClientCommand`, `ChangeClientTeam`, `KickClient`,
`EquipPlayerWeapon`, `TF2_RespawnPlayer`) are recorded as text such as
`TF2_RespawnPlayer(3)`, which `SPTest_AssertCalled` searches. Game memory is a block per entity (`GetEntityAddress`) that
reads zero until something stores to it: a test sets up what a detour reads with `StoreToAddress`.

### Extensions and other plugins

The fake server implements what ships with SourceMod, not third-party extensions or library plugins (TF2 Attributes,
TF Econ Data, TF2Items, SteamWorks, Connect, your own plugin's API). If the plugin calls one, the test fails and names it. You stand in for these yourself, usually in
`BeforePluginStart` so they're in place before `OnPluginStart` runs:

```sourcepawn
bool Fake_GetPublicIP(int ipaddr[4])
{
    ipaddr = {127, 0, 0, 1};
    return true;
}

public void BeforePluginStart()
{
    SPTest_MockNative("SteamWorks_GetPublicIP", Fake_GetPublicIP);  // runs your function with the native's arguments
    SPTest_StubNative("SteamWorks_IsConnected", true);               // just returns a value
}

public void Test_AnnouncesTheAddress()
{
    SPTest_AssertNativeCalled("SteamWorks_GetPublicIP", 1);
}
```

A fake declared with the native's parameters reads strings and arrays and writes by-reference arguments, because the
plugin and the test share their memory. `SPTest_SpyNative(name)` counts the calls to a native the server already implements
and keeps its behavior. `SPTest_NativeCalls`, `SPTest_AssertNativeCalled(name, times = -1)` and `SPTest_AssertNativeNotCalled` work on any
native you have mocked, stubbed or spied on. If you misspell a native name, the test fails instead of silently doing
nothing.

#### Fakes that ship with sptest

For the most common TF2 extensions, you don't have to write the fakes yourself. Include them in the test file. Your
plugin still compiles against the real include, so keep that on the include path through `includes` in `sptest.json`:

```sourcepawn
#include "myplugin.sp"
#include <sptest>
#include <sptest/tf2attributes>   // attributes stored per entity
#include <sptest/tf_econ_data>    // an item schema the test defines
#include <sptest/tf2items>        // items as real handles; GiveNamedItem creates the entity

public void BeforePluginStart()
{
    TF2EconFake_DefineItem(9, "tf_weapon_shotgun", 1, "Engineer's Shotgun");
    SPTest_DefineItem(9, 0);   // its weapon slot, for EquipPlayerWeapon
}

public void Test_GivesAGoldenWrench()
{
    int engie = SPTest_ConnectClient("Engie");
    SPTest_AssertFloatEquals(1.0, TF2AttribFake_Get(GetPlayerWeaponSlot(engie, 2), "golden"));
}
```

Each fake registers its library, so `LibraryExists("tf2attributes")` is true. It also adds helpers for assertions, such
as `TF2AttribFake_Get` and `TF2ItemsFake_GetAttribute`. Some natives depend on game data a test can't supply, such as
attribute classes or rarities. Those aren't faked, so the test fails and names the native, and you can `SPTest_MockNative` it.

You can write fakes of your own the same way. Declare a public named `__sptest_setup_<name>`, which the runner calls
before `BeforePluginStart`. In it, call `SPTest_MockNativeIfUsed` for each native and `SPTest_AddLibrary` for the library.

`sptest include scripting/include` writes `sptest.inc` and the fakes where your editor can find them.

## Coverage

`--coverage` shows how much of the plugin the tests ran, file by file, with the lines no test reached:

```shell
$ sptest test scripting/myplugin_test.sp --coverage
  Test_Small ............................................................... 1ms

   INFO  Coverage

  scripting/myplugin.sp .................................................. 81.8%
    missed lines 13-14
  Total .................................................. 81.8% (9 of 11 lines)
```

A line counts when it has code, according to the compiler's debug info, so blank lines, comments and declarations
without an initialiser are left out. A range of missed lines runs on across lines without code. The test file and
files found on the include path (SourceMod's includes, `sptest.inc`, `include/` directories and downloaded includes)
are not measured. When several test files include the same plugin, their coverage adds up.

`--coverage-profile lcov.info` also writes an LCOV tracefile with how many times each line ran, for editor gutters
(such as VS Code's Coverage Gutters) and CI coverage services.


`sptest.json`, the nearest one at or above the test file, sets what the plugin needs to compile and run:

```json
{
  "version": "1.12",
  "gameRoot": ".",
  "includes": ["https://raw.githubusercontent.com/asherkin/TF2Items/master/pawn/tf2items.inc"],
  "convars": {"tf_bot_quota": "0"}
}
```

`gameRoot` stands in for `addons/sourcemod`: the plugin's `gamedata/` and `configs/` are read from it and
`BuildPath(Path_SM, ...)` resolves against it. `includes` are third-party `.inc` files downloaded onto the include path.
Flags on `sptest test` (`--sm`, `--include`, `--game-root`, `--filter`) add to it; `--coverage` and
`--coverage-profile` are described above.

## What the fake server does

The server models entities and their properties, convars, timers, game events, console commands, KeyValues,
ArrayLists, gamedata (SDK call setup and DHooks are checked against the plugin's real gamedata files) and the core
string and formatting natives. It also models clients (slots, userids, names, teams, life state, weapon slots, Steam
IDs), running console commands and listeners, messages to clients, SDKHooks damage, DHooks detour callbacks, entity
memory and the TF2 extension's natives (the item schema is what tests define). It covers what ships with SourceMod:
third-party extensions and plugins (TF2 Attributes, TF Econ Data, TF2Items, SteamWorks) are for tests to fake. What
the game itself would do in reaction (a team change killing the player, the events it fires) is not modelled. A
native it does not model is left unbound, so a plugin that calls one fails naming it instead of getting a made-up
answer.

## From Go

The same runner is a Go package, for running SourcePawn test files under `go test` or writing tests in Go:

```go
func TestPlugin(t *testing.T) {
	sptest.RunFile(t, "../scripting/myplugin_test.sp") // each Test_ becomes a subtest

	sptest.Load(t, "../scripting/myplugin.sp").
		SPTest_CreateEntity("func_smokevolume")
}
```

To stand in for an extension native from Go, use `sptest.WithNative(name, fn)`. It works with both `Load` and
`RunFile`, and the native is bound before the plugin starts:

```go
sptest.Load(t, "../scripting/myplugin.sp", sptest.WithNative("SteamWorks_IsConnected", func(c vm.Call) int32 {
	return 1
}))
```

## Packages

- `pkg/sptest` — the test runner, `sptest.inc` and the Go test API.
- `pkg/sourcemod` — the fake SourceMod server.
- `pkg/vm` — the SourcePawn interpreter; `pkg/smx` parses `.smx` files; `pkg/keyvalues` parses Valve KeyValues.
- `pkg/toolchain` — fetches and runs the compiler.
- `pkg/console`, `internal/cli` — the command line.
