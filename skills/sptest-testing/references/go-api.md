# Go API (`github.com/ampersoftware/sptest/pkg/sptest`)

Use it to run SourcePawn test files under `go test` (CI in a Go repo), or to write tests in Go when they need to inspect
the server directly.

## Run SourcePawn test files under go test

```go
func TestMyPlugin(t *testing.T) {
	sptest.RunFile(t, "../scripting/myplugin_test.sp") // each Test_ becomes a subtest
}
```

`go test -run 'TestMyPlugin/Test_Kills'` runs one. A failing `Test_` reports its error and stack via `t.Fatal`.

For finer control: `suite, err := sptest.Compile(path, opts...)`, then `suite.Tests()`, `suite.Run(name) Result`
(`Err`, `Skipped`, `SkipReason`, `Warnings`, `Duration`, `Passed()`, `Warned()`) and `suite.Coverage()`;
`sptest.MergeCoverage(reports...)` and `sptest.WriteLCOV(w, files)` for coverage.

## Tests in Go

`Load` compiles the plugin itself (no test file), starts it (`AskPluginLoad2`, `OnPluginStart`, `OnLibraryAdded`,
`OnAllPluginsLoaded`, then `OnMapInit` through `OnConfigsExecuted`) and returns a chainable `Plugin`. Every method fails the test on a script error.

```go
func TestRemovesSmokeVolumes(t *testing.T) {
	p := sptest.Load(t, "../scripting/myplugin.sp", sptest.WithConVar("tf_bot_quota", "0"))
	p.CreateEntity("func_smokevolume")
	p.Wait().AssertEntityDoesntExist("func_smokevolume")
}

func TestCountsKills(t *testing.T) {
	p := sptest.Load(t, "../scripting/myplugin.sp")
	killer := p.ConnectClient("Killer", sourcemod.ClientHuman)
	victim := p.ConnectClient("Victim", sourcemod.ClientHuman)
	p.FireEvent("player_death", map[string]any{
		"userid":   p.Server().ClientUserID(victim),
		"attacker": p.Server().ClientUserID(killer),
	})
	if out := p.Server().Output(); len(out) == 0 {
		t.Fatalf("expected a kill message, got none")
	}
}
```

`Plugin` methods: `StartMap`, `Wait`, `RunFrames(n)`, `Advance(seconds)`, `CreateEntity`, `FireEvent(name, fields)`,
`SetConVar`, `ConnectClient(name, kind)`, `DisconnectClient`, `RunCommand(client, line)`,
`DamageEntity(victim, attacker, damage)`, `AssertEntityExists`, `AssertEntityDoesntExist`, `AssertEntityCount`,
`AssertConVar`, `AssertOutputContains`, `AssertMessage(client, dest, text)`/`AssertNoMessage`, `AssertFailState`, `AssertEntityInput(entity, input, value)`, `AssertCalled`,
`AssertNotCalled`, plus `T()` and `Server()`.

`Server()` (a `sourcemod.Server`) exposes everything else:

- what happened: `Output()`, `Calls()`, `Errors()`, `FailState()`;
- entities: `Entities(classname)`, `EntityClassname(i)`, `IsValidEntity(i)`, `EntityInputs(i)`, `EntityAddress(i)`,
  `SetEntityNetClass`/`EntityNetClass`, `DamageEntity`;
- memory: `LoadMemory`/`StoreMemory`, `GameDataAddress(name)`/`GameDataSignature(name)` (the fake addresses gamedata
  `Addresses`/`Signatures` resolve to);
- convars: `ConVar(name)`, `AddConVar`, `SetConVar`;
- clients: `ConnectClient`, `DisconnectClient`, `IsClientInGame`, `ClientUserID`, `ClientName`, `SetClientIP`/
  `ClientIP`, `SetClientFlags`/`ClientFlags`, `SetClientConVar`/`ClientConVar`, `RunCommand`;
- libraries: `AddLibrary`, `RemoveLibrary` (runs `OnLibraryRemoved` — only reachable from Go), `LibraryExists`;
- map and time: `StartMap`, `MapName`, `SetMapCycle`/`MapCycle` (what `ReadMapList`, `IsMapValid` and `FindMap` see),
  `RunFrames`, `Advance`, `GameTime()`, `SetTime`/`Time` (the wall clock `GetTime` reads), `SetCommandLine`/
  `CommandLine`;
- game: `FireEvent`, `CallDetour(name, this, params...)`, `DetourArgTypes`, `DefineItem`, `SetSeed`/`Seed`,
  `ForceRandomInt`/`Float`, `SetGameRoot`/`GameRoot`;
- `Plugin()` (the VM plugin: `Invoke`, `Bind`, memory access).

## Options (both `Load` and `Compile`/`RunFile`; applied after `sptest.json`)

| Option | Effect |
| --- | --- |
| `WithVersion("1.11")` | SourceMod version to compile with (default `1.12`). |
| `WithIncludeURL(urls...)` | Download third-party `.inc` files onto the include path. |
| `WithIncludeDir(dirs...)` | Local include directories. |
| `WithGameRoot(dir)` | The `addons/sourcemod` stand-in. |
| `WithMap(name)` | Starting map (default `itemtest`). |
| `WithConVar(name, value)` | Register a game convar before start. |
| `WithServerOption(opts...)` | Pass through to the fake server: `sourcemod.WithMaxClients(n)`, `WithSeed(s)`, `WithTime(t)` (wall clock at start), `WithCommandLine(line)`, `WithMapCycle(maps...)`, `WithPluginFile(name)` (what `GetPluginFilename` gives). |
| `WithNative(name, fn)` | Bind a Go fake before the plugin starts, over any server binding. |

## Go native fakes

```go
sptest.Load(t, "../scripting/myplugin.sp",
	sptest.WithNative("SteamWorks_IsConnected", func(c vm.Call) int32 { return 1 }),
	sptest.WithNative("SteamWorks_GetPublicIP", func(c vm.Call) int32 {
		c.SetArray(1, []int32{127, 0, 0, 1})
		return 1
	}),
	sptest.WithNative("MyLib_GetName", func(c vm.Call) int32 {
		return c.SetString(2, int32(c.Int(3)), "bob") // (client, char[] buf, int maxlen)
	}),
)
```

`vm.Call` arguments are 1-based: `Count`, `Arg` (raw cell), `Int`, `Bool`, `Float`, `String`, `Func`, `Ref`/`SetRef`/
`SetRefFloat` (by-reference cells), `Array(i, n)`/`SetArray`, `SetString(i, maxBytes, s)`, `Throw(format, ...)` (raise a
native error). Return a float with `int32(math.Float32bits(f))`.
