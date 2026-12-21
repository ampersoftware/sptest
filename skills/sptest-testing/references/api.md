# sptest.inc reference

Every native `#include <sptest>` provides, grouped by purpose. Formatted messages (`message, any ...`) work like
`Format`. Server-driving natives that make the plugin raise a script error rethrow it in the test, at the line that
called them.

## Lifecycle

```sourcepawn
forward void BeforePluginStart();   // runs before OnPluginStart in every test
```

Order per test: `__sptest_setup_*` publics (from included fakes) → `BeforePluginStart` → `AskPluginLoad2` →
`OnPluginStart` → `OnLibraryAdded` (each library added so far, by name) → `OnAllPluginsLoaded` → `OnMapInit` →
`OnMapStart` → `OnAutoConfigsBuffered` → `OnConfigsExecuted` → `Test_*`. Every test has a fresh server and plugin. If
`AskPluginLoad2` returns anything but `APLRes_Success`, the plugin fails with its error and the start forwards don't
run (test that with `SPTest_AssertFailState`).

## Driving the server

| Native | What it does |
| --- | --- |
| `void SPTest_GameConVar(const char[] name, const char[] value)` | Registers a convar the game defines so `FindConVar` finds it. Call from `BeforePluginStart`. |
| `void SPTest_SetConVar(const char[] name, const char[] value)` | Sets a convar, running the plugin's change hooks. |
| `int SPTest_CreateEntity(const char[] classname)` | Spawns an entity like the map would, firing `OnEntityCreated`. Returns its index. |
| `void SPTest_Wait(int frames = 1)` | Runs frames. Each frame: queued `ServerCommand`s run, then `RequestFrame` callbacks, due timers, `QueryClientConVar` answers, `OnGameFrame`; at its end kicked clients disconnect and removed entities are deleted (`OnEntityDestroyed`). |
| `void SPTest_Advance(float seconds)` | Runs frames until that much game time passed, firing due timers. |
| `void SPTest_StartMap(const char[] map)` | Changes map: `OnMapEnd` for the running map, kills `TIMER_FLAG_NO_MAPCHANGE` timers, clears precaches, then `OnMapInit`, `OnMapStart`, `OnAutoConfigsBuffered`, `OnConfigsExecuted`. |
| `void SPTest_SetGameRoot(const char[] path)` | Points the server at another `addons/sourcemod` stand-in, relative to the current one. Call from `BeforePluginStart` (e.g. a missing dir to test "no config"). |
| `void SPTest_ForceRandomInt(int value)` | Next `GetRandomInt` returns `value` (must be within that call's bounds). Queues. |
| `void SPTest_ForceRandomFloat(float value)` | Same for `GetRandomFloat`. |

Events use SourceMod's own API; hooks run immediately:

```sourcepawn
Event event = CreateEvent("player_death");
event.SetInt("userid", GetClientUserId(victim));
event.SetInt("attacker", GetClientUserId(killer));
event.Fire();               // or FireEvent(event)
```

## Clients and commands

```sourcepawn
enum ClientKind { ClientKind_Human, ClientKind_Bot, ClientKind_SourceTV, ClientKind_Replay };
```

| Native | What it does |
| --- | --- |
| `int SPTest_ConnectClient(const char[] name, ClientKind kind = ClientKind_Human, int accountId = 0)` | Connects to the lowest free slot (MaxClients is 33): `OnClientConnect`, `OnClientConnected`, `OnClientPutInServer`, `OnClientAuthorized`, `OnClientPostAdminCheck`. Joins with no team, no class, dead. Humans with `accountId` 0 get one derived from their userid; fake clients have none. Fails if `OnClientConnect` rejects. |
| `void SPTest_DisconnectClient(int client)` | Runs `OnClientDisconnect` and `OnClientDisconnect_Post`. |
| `void SPTest_SetClientConVar(int client, const char[] name, const char[] value)` | Sets a convar on the client's own game (`cl_language`, `rate`, …). `QueryClientConVar` answers with it on the next frame (`ConVarQuery_NotFound` for one never set), `GetClientInfo` reads it, `GetClientDataRate` reads `rate`. |
| `void SPTest_SetClientFlags(int client, int flags)` | Sets the client's `ADMFLAG_*` admin flags, which admin commands, `CheckCommandAccess` and `GetUserFlagBits` read. Clients connect with none. |
| `void SPTest_SetClientIP(int client, const char[] ip)` | Sets the `"a.b.c.d:port"` address `GetClientIP` reads. Humans default to `192.0.2.<index>:27005`, fake clients to `127.0.0.1`. |
| `void SPTest_RunCommand(int client, const char[] command, any ...)` | Runs a console command line as `client` (0 = server console): `OnClientCommand`, command listeners, then the registered command. Replies end up in the output. `say`/`say_team` from a client also run `OnClientSayCommand`, a `!name`/`/name` chat trigger (the command `name` or `sm_name`, replying to chat) and `OnClientSayCommand_Post` (not after a silent `/` trigger). |

## The game

| Native | What it does |
| --- | --- |
| `float SPTest_DamageEntity(int victim, int attacker, float damage, int damageType = 0)` | Runs the victim's `SDKHook_OnTakeDamage` hooks (which may change/block it) and post hooks. Returns damage dealt, `0.0` if blocked. |
| `int SPTest_CallDetour(const char[] name, any &returnValue, any thisPtr = 0, any ...)` | Runs the plugin's DHooks detour callbacks for gamedata function `name` as if the game called it. `thisPtr` is an entity index or address, as gamedata says; then the arguments (`float[3]` for a vector, a string for a string, a value otherwise). Returns the pre callback's `MRESReturn` (0 without one); `returnValue` gets the return the callbacks set. Fails if the plugin hasn't detoured `name` or the argument count is wrong. |
| `void SPTest_DefineItem(int itemDefIndex, int slot)` | Adds an item to the schema: `EquipPlayerWeapon` puts a weapon with that `m_iItemDefinitionIndex` in `slot`. |
| `void SPTest_SetEntityNetClass(int entity, const char[] netClass)` | Sets the server class (`CObjectSentrygun`, …) `GetEntityNetClass` gives. Entities have none until set, and `GetEntityNetClass` returns false for them. |

Game memory: each entity has a block at `GetEntityAddress(entity)` that reads zero until stored to. Set up what a detour
or `LoadFromAddress` reads with `StoreToAddress(GetEntityAddress(e) + view_as<Address>(offset), value, NumberType_Int32)`.

## Assertions

| Native | Failure message |
| --- | --- |
| `void SPTest_Assert(bool condition, const char[] message = "", any ...)` | `expected the condition to be true` (or your message) |
| `void SPTest_AssertEquals(any expected, any actual, const char[] message = "", any ...)` | `expected 1, got 0` — raw cell compare |
| `void SPTest_AssertFloatEquals(float expected, float actual, float tolerance = 0.0001, const char[] message = "", any ...)` | `expected 1.5, got 2` |
| `void SPTest_AssertStrEquals(const char[] expected, const char[] actual, const char[] message = "", any ...)` | `expected "a", got "b"` |
| `void SPTest_AssertEntityExists(const char[] classname)` | `expected an entity "x" to exist, found none` |
| `void SPTest_AssertEntityDoesntExist(const char[] classname)` | `expected no entity "x", found 2 (indexes [34 35])` |
| `void SPTest_AssertEntityCount(const char[] classname, int count)` | `expected 3 entities "x", found 1` |
| `void SPTest_AssertConVar(const char[] name, const char[] value)` | `expected convar "x" to be "1", got "0"` / `...but it does not exist` |
| `void SPTest_AssertOutputContains(const char[] text)` | `expected output containing "x", got [every output line]` |
| `void SPTest_AssertMessage(int client, MessageDest dest, const char[] text)` | `expected a message like "chat #1: x", the client got [its messages]` |
| `void SPTest_AssertNoMessage(int client, MessageDest dest, const char[] text = "")` | `expected no message like "chat #1: x", got "chat #1: x y"` |
| `void SPTest_AssertFailState(const char[] text = "")` | `expected the plugin to call SetFailState, but it did not` / `expected the plugin to fail with "x", got "y"` |
| `void SPTest_AssertEntityInput(int entity, const char[] input, const char[] value = "")` | `expected entity 34 to receive input SetTime(42), got [...]` — `value` is the `SetVariant*` value before `AcceptEntityInput`; `""` matches any |
| `void SPTest_AssertCalled(const char[] text)` | `expected a call containing "x", got [every recorded call]` |
| `void SPTest_AssertNotCalled(const char[] text)` | `expected no call containing "x", got [matches]` |
| `int SPTest_CountCalls(const char[] text)` | (returns how many recorded calls contain `text`) |
| `void SPTest_Fail(const char[] message, any ...)` | your message |
| `void SPTest_ExpectNoErrors()` | — counts as an assertion; states the test only checks nothing throws |
| `void SPTest_Warn(const char[] message, any ...)` | — passes with a warning shown after the run |
| `void SPTest_Skip(const char[] reason, any ...)` | — ends the test as skipped, showing the reason |

The message argument of `SPTest_Assert*` is prepended to the failure for context:
`SPTest_AssertEquals(3, g_Kills[client], "kills of client %d", client)`.

`SPTest_AssertFailState` also marks the fail state as expected, so a plugin that fails in `OnPluginStart` can be tested:

```sourcepawn
public void BeforePluginStart() { SPTest_SetGameRoot("missing"); }
public void Test_FailsWithoutItsConfig() { SPTest_AssertFailState("could not read configs/myplugin.cfg"); }
```

## Output and recorded calls

Output lines (`SPTest_AssertOutputContains`):

| Source | Line |
| --- | --- |
| `PrintToServer` | `text` |
| `LogMessage` | `L text` |
| `LogError` | `L [ERROR] text` |
| `LogToGame` | `L text` |
| `PrintToConsole(0, ...)`, `ReplyToCommand(0, ...)` | `text` |

Messages to clients are not output lines. Check them with `SPTest_AssertMessage(client, dest, text)` and
`SPTest_AssertNoMessage(client, dest, text = "")`, where `dest` says where the message went:

| Source | `MessageDest` |
| --- | --- |
| `PrintToChat`, `PrintToChatAll`, `ReplyToCommand` to a command run from a chat trigger | `MessageDest_Chat` |
| `PrintToConsole`, `ReplyToCommand` to a command run from the client's console | `MessageDest_Console` |
| `PrintCenterText` | `MessageDest_Center` |
| `PrintHintText` | `MessageDest_Hint` |
| `ShowHudText` / `ShowSyncHudText` (`ClearSyncHud` draws an empty one) | `MessageDest_Hud` |

Recorded calls (`SPTest_AssertCalled`, `SPTest_AssertNotCalled`, `SPTest_CountCalls`) are rendered as `Name(arg, arg)`: strings quoted,
floats `%g`, others as numbers, e.g. `ChangeClientTeam(1, 2)`, `ClientCommand(1, "say hi")`, `TF2_RespawnPlayer(3)`,
`SDKCall(...)`. Matching is substring, so `SPTest_AssertCalled("TF2_RespawnPlayer(")` matches any client.

## Test doubles

See [test-doubles.md](test-doubles.md).

| Native | What it does |
| --- | --- |
| `void SPTest_MockNative(const char[] name, Function fake)` | The native runs `fake` (declared with the native's signature) instead. Counts calls. |
| `bool SPTest_MockNativeIfUsed(const char[] name, Function fake)` | Mocks only if the plugin uses the native; returns whether it did. For whole-extension fakes. |
| `void SPTest_StubNative(const char[] name, any value = 0)` | The native does nothing but return `value`. Counts calls. |
| `void SPTest_SpyNative(const char[] name)` | Counts calls; the native keeps its behaviour (must be implemented). |
| `int SPTest_NativeCalls(const char[] name)` | Calls since it was mocked/stubbed/spied. |
| `void SPTest_AssertNativeCalled(const char[] name, int times = -1)` | Exactly `times`, or at least once with -1. |
| `void SPTest_AssertNativeNotCalled(const char[] name)` | |
| `void SPTest_AddLibrary(const char[] name)` | Registers a library so `LibraryExists(name)` is true (case-sensitive). From `BeforePluginStart` the plugin gets `OnLibraryAdded` after `OnPluginStart`; from a test, straight away. |

## What the fake server models

- **Plugin lifecycle**: `AskPluginLoad2`/`AskPluginLoad`, the start and map forwards above, `OnLibraryAdded`,
  `SetFailState`, `MarkNativeAsOptional`, `RegPluginLibrary`, `GetFeatureStatus`/`RequireFeature`,
  `GetExtensionFileStatus` (SourceMod's bundled extensions are running), `GetMyHandle`, plugin iterators and info,
  `LogStackTrace`, `FrameIterator`.
- **Forwards and dynamic natives**: `CreateGlobalForward` (calls the public of that name, so a test file can declare it
  to receive the forward), `CreateForward` + `AddToForward`, `Call_Start*`/`Call_Push*`/`Call_Finish`,
  `GetFunctionByName`, `RequestFrame`; `CreateNative` with `GetNative*`/`SetNative*`/`ThrowNativeError` — so a test
  can call the plugin's own natives once `AskPluginLoad2` has created them.
- **Entities**: props (`Get/SetEntProp*`, vectors, strings, arrays), entity data (`FindSendPropInfo`, `FindDataMapInfo`,
  `Get/SetEntData*`), `FindEntityByClassname`, `CreateEntityByName` + `DispatchSpawn`, `RemoveEntity`,
  `AcceptEntityInput` + `SetVariant*`, entity references (with serials: a reference to a deleted entity stops
  resolving), edict flags, `GetEntityNetClass` (set by `SPTest_SetEntityNetClass`), `OnEntityCreated`/
  `OnEntityDestroyed`, SDKHooks (`SDKHook`, damage, `SDKHooks_TakeDamage` and `SDKHooks_DropWeapon` recorded).
- **Convars**: create, find, change hooks, every getter/setter, flags, bounds, defaults, `ResetConVar`,
  `SendConVarValue` (recorded), `QueryClientConVar` (answered next frame from `SPTest_SetClientConVar`).
- **Timers and time**: `CreateTimer`, `KillTimer`, `TriggerTimer`, `GetGameTime`, `GetTickedTime`, `GetTime`/
  `FormatTime`/`ParseTime` (the clock starts at 2025-01-01 00:00:00 UTC and moves with game time), `GetMapTimeLeft`/
  `GetMapTimeLimit`/`ExtendMapTimeLimit` (from `mp_timelimit`).
- **Events**: hook (pre/post), create, fire, cancel, get/set fields, `GetEventName`, broadcast flag,
  `Event.FireToClient` (recorded).
- **Commands**: `RegConsoleCmd`/`RegAdminCmd`/`RegServerCmd`, listeners, `GetCmdArg*`, `ReplyToCommand` and reply
  sources, `ServerCommand` (runs next frame) / `ServerCommandEx` / `InsertServerCommand` / `ServerExecute`, command
  flags and iterators, chat triggers (`!`, `/`) and `OnClientSayCommand(_Post)`, `FakeClientCommand`, server tags.
- **Clients**: slots, userids, serials, names, teams, life state, auth IDs and account IDs, IPs, fake/SourceTV/Replay,
  `GetClientInfo` and the client's convars, health/armor/frags/deaths/model/origin and network stats (from props or
  fixed defaults), weapon slots, `KickClient` (recorded, disconnects at frame end), `ClientCommand` (recorded). Clients
  connect with no admin flags until `SPTest_SetClientFlags` gives them some; the console has every flag. Admin commands,
  `CheckCommandAccess` (all the flags, or root), `Get`/`SetUserFlagBits`, `Add`/`RemoveUserFlags`, `GetUserAdmin` (the
  client's index for a client with flags, else `INVALID_ADMIN_ID`), `GetAdminFlags` and `GetAdminFlag` read them.
- **Messages**: `PrintToChat`/`Hint`/`Center`/`Console`, `PrintToServer`, `LogMessage`/`LogError`/`LogToGame`, HUD text
  (`SetHudTextParams*`, `ShowHudText`, HUD synchronizers), `ShowVGUIPanel` and `CreateDialog` (recorded).
- **Data structures**: ArrayList, ArrayStack, StringMap (with snapshots), DataPack, KeyValues (files, strings, export),
  sorting (`SortIntegers`, `SortCustom1D`, `ArrayList.Sort`, …), handles (`CloneHandle`, `delete`).
- **Strings, vectors, maths**: core string natives, `Format` family, float natives, vector natives, random numbers
  (seedable and forceable), command-line params (`GetCommandLineParam*`).
- **Game and map**: `GetEngineVersion`, game folder/description, tick count/interval, `IsMapValid`/`FindMap`/
  `GetMapDisplayName`/`ReadMapList` (the current map, plus the map cycle set from Go), precaching, `GetClientsInRange`.
- **Gamedata and memory**: `LoadGameConfigFile` (offsets, keys, addresses, signatures), SDK call setup checked against the
  plugin's real gamedata, `SDKCall` (recorded), DHooks detours (driven with `SPTest_CallDetour`), hooks and their
  params/returns, entity memory (`GetEntityAddress`, `LoadFromAddress`/`StoreToAddress`; gamedata addresses and
  signatures also point at zeroed blocks a test can store to).
- **TF2**: `TF2_RespawnPlayer` and `TF2_RemoveWearable` (recorded). `tf2_stocks.inc` stocks that read props
  (`TF2_GetClientTeam`, `TF2_GetPlayerClass`) work because they go through `GetClientTeam`/`GetEntProp`.

Not modelled: what the game does in reaction (a team change killing the player, events the game fires, round flow),
other TF2 extension natives (`TF2_SetPlayerClass`, `TF2_AddCondition`, ...), file I/O beyond KeyValues/gamedata
(`OpenFile`, `FileExists`, directories), `AutoExecConfig` (a no-op: no cfg is executed), menus, translations,
clientprefs, databases, `OnPluginEnd`, third-party extensions and other plugins. Calling an unmodelled native fails
naming it — mock it. The list grows; when unsure, run the test and see, or (inside the sptest repository)
`grep -rn '"NativeName"' pkg/sourcemod/*_natives.go`.
