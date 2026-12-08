# sptest

Test SourceMod plugins without a game server.

sptest compiles your plugin with the real SourcePawn compiler, runs it in a SourcePawn VM written in pure Go on a
fake SourceMod server, and lets you write tests in SourcePawn, Pest style:

```sourcepawn
// scripting/myplugin_tests.sp
#include "myplugin.sp"
#include <sptest>

public void Test_RemovesSmokeVolumes()
{
    CreateEntity("func_smokevolume");
    Wait();
    AssertEntityDoesntExist("func_smokevolume");
}
```

```shell
$ sptest test scripting/myplugin_tests.sp
  Compiling scripting/myplugin_tests.sp ................................... DONE
  Test_RemovesSmokeVolumes ................................................. 1ms

   PASS  1 tests passed (790ms).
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

```sourcepawn
public void BeforePluginStart()
{
    // Convars the game defines, which the plugin finds with FindConVar.
    GameConVar("tf_bot_quota", "0");
}

public void Test_AppliesBotConfig()
{
    AssertConVar("tf_bot_quota", "16");
    Assert(g_hBotNames.Length > 0, "expected bot names from the config");
}
```

| Driving the server                                  | Assertions                                     |
|-----------------------------------------------------|------------------------------------------------|
| `CreateEntity(classname)` spawns like the map would | `Assert(condition, message, ...)`              |
| `Wait(frames = 1)` runs frames (deferred removals)  | `AssertEquals(expected, actual, message, ...)` |
| `Advance(seconds)` runs frames, firing timers       | `AssertFloatEquals` / `AssertStrEquals`        |
| `SetConVar(name, value)` runs change hooks          | `AssertEntityExists` / `AssertEntityDoesntExist` / `AssertEntityCount` |
| `StartMap(map)`                                     | `AssertConVar(name, value)`                    |
| `GameConVar(name, value)` registers a game convar   | `AssertOutputContains(text)`                   |
|                                                     | `AssertFailState(text)` / `Fail(message, ...)` |

Game events are fired with SourceMod's own API, which runs the plugin's hooks straight away:

```sourcepawn
Event event = CreateEvent("player_death");
event.SetInt("userid", 2);
event.Fire();   // or FireEvent(event)
```

`sptest include scripting/include` writes `sptest.inc` where your editor can find it.

## Configuration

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
Flags on `sptest test` (`--sm`, `--include`, `--game-root`, `--filter`) add to it.

## What the fake server does

The server models entities and their properties, convars, timers, game events, console commands, KeyValues,
ArrayLists, gamedata (SDK call setup and DHooks are checked against the plugin's real gamedata files) and the core
string and formatting natives. There are no clients in game. A native it does not model is left unbound, so a plugin
that calls one fails naming it instead of getting a made-up answer.

## From Go

The same runner is a Go package, for running SourcePawn test files under `go test` or writing tests in Go:

```go
func TestPlugin(t *testing.T) {
	sptest.RunFile(t, "../scripting/myplugin_tests.sp") // each Test_ becomes a subtest

	sptest.Load(t, "../scripting/myplugin.sp").
		CreateEntity("func_smokevolume")
}
```

## Packages

- `pkg/sptest` — the test runner, `sptest.inc` and the Go test API.
- `pkg/sourcemod` — the fake SourceMod server.
- `pkg/vm` — the SourcePawn interpreter; `pkg/smx` parses `.smx` files; `pkg/keyvalues` parses Valve KeyValues.
- `pkg/toolchain` — fetches and runs the compiler.
- `pkg/console`, `internal/cli` — the command line.
