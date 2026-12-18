<p align="center">
  <img src="art/sptest_logo.png" alt="sptest" width="500">
</p>

<p align="center">
  <strong>Test SourceMod plugins without a game server.</strong>
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/ampersoftware/sptest"><img src="https://pkg.go.dev/badge/github.com/ampersoftware/sptest.svg" alt="Go Reference"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ampersoftware/sptest" alt="Go version">
  <img src="https://img.shields.io/badge/SourceMod-1.12-orange" alt="SourceMod 1.12">
</p>

<p align="center">
  <a href="#installing">Installing</a> ·
  <a href="#writing-tests">Writing tests</a> ·
  <a href="#coverage">Coverage</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#from-go">From Go</a> ·
  <a href="#contributing">Contributing</a>
</p>

---

sptest compiles your plugin with the real SourcePawn compiler, runs the bytecode in a SourcePawn VM written in pure Go
on a fake SourceMod server, and lets you write tests in SourcePawn, Pest style. No game server, no Docker, no cgo.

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

## Features

- **The real compiler.** Plugins are built with SourceMod's own `spcomp`, fetched on first use. Nothing is bundled.
- **A faithful VM.** The interpreter follows SourcePawn 1.12's reference implementation: frame layout, heap scopes and
  the native calling convention all match.
- **A fake server.** Entities, clients, convars, timers, events, commands, KeyValues, gamedata, SDKHooks, DHooks and
  the TF2 extension are modelled, so `OnPluginStart` and everything after it runs as it would in game.
- **Honest failures.** A native the server doesn't model stays unbound, so a plugin that calls one fails naming it
  instead of getting a made-up answer.
- **Mocks, stubs and spies** for natives from third-party extensions, with ready-made fakes for TF2 Attributes,
  TF Econ Data and TF2Items.
- **Coverage** per file, with missed lines and LCOV output for editors and CI.
- **Tests in SourcePawn or Go**, from the CLI or under `go test`.

## Installing

```shell
go install github.com/ampersoftware/sptest/cmd/sptest@latest
```

The SourcePawn compiler and SourceMod's includes are downloaded on first use and cached under your user cache
directory (`SPTEST_CACHE` overrides where). Fetch them ahead of time, for example in CI, with:

```shell
sptest fetch 1.12
```

## Running tests

Like `go test`, `sptest test` only runs files whose names end in `_test.sp`. Its arguments can be files, directories,
glob patterns or `dir/...` for a directory and everything under it, and with none it runs the current directory:

```shell
$ sptest test                       # every *_test.sp in the current directory
$ sptest test scripting             # every *_test.sp in scripting/
$ sptest test "scripting/*_test.sp" # the files the glob matches
$ sptest test ./...                 # every *_test.sp here and below (hidden directories skipped)
```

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

| Driving the server                                         | Assertions                                                                                  |
|------------------------------------------------------------|---------------------------------------------------------------------------------------------|
| `SPTest_CreateEntity(classname)` spawns like the map would | `SPTest_Assert(condition, message, ...)`                                                    |
| `SPTest_Wait(frames = 1)` runs frames (deferred removals)  | `SPTest_AssertEquals(expected, actual, message, ...)`                                       |
| `SPTest_Advance(seconds)` runs frames, firing timers       | `SPTest_AssertFloatEquals` / `SPTest_AssertStrEquals`                                       |
| `SPTest_SetConVar(name, value)` runs change hooks          | `SPTest_AssertEntityExists` / `SPTest_AssertEntityDoesntExist` / `SPTest_AssertEntityCount` |
| `SPTest_StartMap(map)`                                     | `SPTest_AssertConVar(name, value)`                                                          |
| `SPTest_GameConVar(name, value)` registers a game convar   | `SPTest_AssertOutputContains(text)`                                                         |
|                                                            | `SPTest_AssertFailState(text)` / `SPTest_Fail(message, ...)`                                |
|                                                            | `SPTest_ExpectNoErrors()` / `SPTest_Warn(message, ...)`                                     |
|                                                            | `SPTest_Skip(reason, ...)`                                                                  |

Game events are fired with SourceMod's own API, which runs the plugin's hooks straight away:

```sourcepawn
Event event = CreateEvent("player_death");
event.SetInt("userid", 2);
event.Fire();   // or FireEvent(event)
```

### Clients, commands and the game

`SPTest_ConnectClient(name, kind = ClientKind_Human)` connects a player or a bot (`ClientKind_Bot`,
`ClientKind_SourceTV`,
`ClientKind_Replay`) to the lowest free slot and runs the connection forwards, so `OnClientPutInServer` and friends
run. The client joins with no team, no class and dead; set it up with the plugin's own natives (`TF2_ChangeClientTeam`,
`TF2_SetPlayerClass`, `TF2_RespawnPlayer`). `SPTest_DisconnectClient(client)` takes it out again.
`SPTest_SetClientConVar(client, name, value)` sets a convar on the client's own game (what `QueryClientConVar` and
`GetClientInfo` read), and `SPTest_SetClientIP(client, ip)` the address `GetClientIP` gives.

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

These make the game do something to the plugin:

| Function                                                          | What it does                                                                                           |
|-------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------|
| `SPTest_RunCommand(client, command, ...)`                         | Runs a console command as the client (0 is the server console)                                         |
| `SPTest_DamageEntity(victim, attacker, damage)`                   | Deals damage through the plugin's `OnTakeDamage` hooks and returns what was dealt                      |
| `SPTest_CallDetour(name, returnValue, this, ...)`                 | Runs the plugin's DHooks detour callbacks as if the game called the function                           |
| `SPTest_DefineItem(itemdef, slot)`                                | Adds an item to the schema, so `EquipPlayerWeapon` knows which slot it goes in                         |
| `SPTest_ForceRandomInt(value)` / `SPTest_ForceRandomFloat(value)` | Makes the next `GetRandomInt` / `GetRandomFloat` call return `value`                                   |
| `SPTest_SetGameRoot(path)`                                        | Points the server at another directory for `gamedata/` and `configs/` (call it in `BeforePluginStart`) |
| `SPTest_SetEntityNetClass(entity, netClass)`                      | Sets the server class `GetEntityNetClass` returns                                                      |

These check what the plugin did to the game:

| Function                                                     | What it checks                                                            |
|--------------------------------------------------------------|---------------------------------------------------------------------------|
| `SPTest_AssertEntityInput(entity, input, value = "")`        | The plugin sent the entity that input (with that variant value, if given) |
| `SPTest_AssertCalled(text)` / `SPTest_AssertNotCalled(text)` | Some recorded call contains `text` / none does                            |
| `SPTest_CountCalls(text)`                                    | Returns how many recorded calls contain `text`, for your own assertion    |
| `SPTest_AssertNativeCalled(name, times = -1)`                | A mocked, stubbed or spied-on native was called `times` times (see below) |

Natives whose effect lives outside the fake server (`SDKCall`, `ClientCommand`, `ChangeClientTeam`, `KickClient`,
`EquipPlayerWeapon`, `TF2_RespawnPlayer`) are recorded as text such as `TF2_RespawnPlayer(3)`, which
`SPTest_AssertCalled`
searches. Game memory is a block per entity (`GetEntityAddress`) that reads zero until something stores to it: a test
sets up what a detour reads with `StoreToAddress`.

### Extensions and other plugins

The fake server implements what ships with SourceMod, not third-party extensions or library plugins (TF2 Attributes,
TF Econ Data, TF2Items, SteamWorks, Connect, your own plugin's API). If the plugin calls one, the test fails and names
it. You stand in for these yourself, usually in `BeforePluginStart` so they're in place before `OnPluginStart` runs:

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
plugin and the test share their memory. `SPTest_SpyNative(name)` counts the calls to a native the server already
implements
and keeps its behavior. `SPTest_NativeCalls`, `SPTest_AssertNativeCalled(name, times = -1)` and
`SPTest_AssertNativeNotCalled` work on any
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
attribute classes or rarities. Those aren't faked, so the test fails and names the native, and you can
`SPTest_MockNative` it.

You can write fakes of your own the same way. Declare a public named `__sptest_setup_<name>`, which the runner calls
before `BeforePluginStart`. In it, call `SPTest_MockNativeIfUsed` for each native and `SPTest_AddLibrary` for the
library.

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

`--coverage-profile lcov.info` also writes an LCOV tracefile with how many times each line ran, for editor gutters (such
as VS Code's Coverage Gutters) and CI coverage services.

## Configuration

`sptest.json`, the nearest one at or above the test file, sets what the plugin needs to compile and run:

```json
{
    "version": "1.12",
    "gameRoot": ".",
    "includes": [
        "https://raw.githubusercontent.com/asherkin/TF2Items/master/pawn/tf2items.inc"
    ],
    "convars": {
        "tf_bot_quota": "0"
    }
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
memory and the TF2 extension's natives (the item schema is what tests define).

It covers what ships with SourceMod: third-party extensions and plugins (TF2 Attributes, TF Econ Data, TF2Items,
SteamWorks) are for tests to fake. What the game itself would do in reaction (a team change killing the player, the
events it fires) is not modelled. A native it does not model is left unbound, so a plugin that calls one fails naming
it instead of getting a made-up answer.

## From Go

The same runner is a Go package, for running SourcePawn test files under `go test` or writing tests in Go:

```go
func TestPlugin(t *testing.T) {
sptest.RunFile(t, "../scripting/myplugin_test.sp") // each Test_ becomes a subtest

sptest.Load(t, "../scripting/myplugin.sp").
CreateEntity("func_smokevolume")
}
```

To stand in for an extension native from Go, use `sptest.WithNative(name, fn)`. It works with both `Load` and
`RunFile`, and the native is bound before the plugin starts:

```go
sptest.Load(t, "../scripting/myplugin.sp", sptest.WithNative("SteamWorks_IsConnected", func (c vm.Call) int32 {
return 1
}))
```

## Packages

| Package                            | What it is                                        |
|------------------------------------|---------------------------------------------------|
| `pkg/sptest`                       | The test runner, `sptest.inc` and the Go test API |
| `pkg/sourcemod`                    | The fake SourceMod server                         |
| `pkg/vm`                           | The SourcePawn interpreter                        |
| `pkg/smx`                          | The `.smx` file parser                            |
| `internal/keyvalues`               | The Valve KeyValues parser                        |
| `internal/toolchain`               | Fetches and runs the SourcePawn compiler          |
| `internal/console`, `internal/cli` | The command line                                  |

## Contributing

Issues and pull requests are welcome. To build and check the project:

```shell
go build ./...
go test ./...        # the first run downloads the SourceMod 1.12 toolchain
go vet ./...
gofmt -l -s .        # must print nothing
```

Code under `pkg/`, `internal/` and `cmd/` follows the rules in [`.ai/rules`](.ai/rules/index.md); read the ones that apply to a
file before changing it.

## Acknowledgements

sptest is not affiliated with AlliedModders. SourceMod and SourcePawn are the work of
[AlliedModders](https://www.sourcemod.net/), and the VM follows their
[reference interpreter](https://github.com/alliedmodders/sourcepawn).
