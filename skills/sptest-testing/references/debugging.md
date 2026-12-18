# Debugging and investigating tests

## Reading a failure

```
   FAIL  Test_DeathCounts

  Event_Death: array index out of bounds (index 5, length 2)
      at Event_Death (scripting/myplugin.sp:17)
      at Test_DeathCounts (scripting/myplugin_test.sp:13)
```

- **First line**: the message. A `Name:` prefix is the public/forward that raised it (`OnPluginStart:`,
  `BeforePluginStart:`, a hook or timer callback). An assertion prefixes its own name (`AssertOutputContains: ...`).
- **`at` lines**: the SourcePawn call stack, innermost first, with file and line. The top frame is where it broke; the
  frame in the `_test.sp` is what triggered it.
- Errors raised in plugin callbacks during a server action (`SPTest_Wait`, `SPTest_Advance`, `SPTest_RunCommand`, `event.Fire()`,
  `SPTest_CreateEntity`, `SPTest_DamageEntity`) surface at the test line that performed the action, or after the test ends if raised
  elsewhere — either way the test fails.

## Error catalogue

| Message | Meaning | Fix |
| --- | --- | --- |
| `native "X" is not implemented (bind a fake for it)` | The plugin (or test) called a native the fake server doesn't model. | `SPTest_MockNative`/`SPTest_StubNative` it (in `BeforePluginStart` if a start forward calls it), include a bundled fake, or `WithNative` from Go. See test-doubles.md. If it's a core SourceMod native that should obviously work, it's a gap in sptest — report it. |
| `OnPluginStart: ...` (every test fails the same way) | Startup broke before any test ran. | Fix what start needs: game convars (`SPTest_GameConVar`), configs/gamedata (`gameRoot`), mocks in `BeforePluginStart`. |
| `the plugin failed while starting` + reason | `SetFailState` during start, not expected by the test. | Supply what it needs, or `SPTest_AssertFailState("...")` if that's the behaviour under test. |
| `the plugin refused to load: ...` | `AskPluginLoad2` returned `APLRes_Failure`/`APLRes_SilentFailure` (wrong game engine, missing library...). | Set up what it checks (`SPTest_AddLibrary`, ...) in `BeforePluginStart`, or `SPTest_AssertFailState` the refusal. |
| `native "LoadTranslations" is not implemented` | Translations aren't modelled. | `SPTest_StubNative("LoadTranslations")` in `BeforePluginStart`; `%t`/`%T` format as the phrase name, untranslated, so assert on the phrase name. |
| `the plugin called SetFailState("...")` | `SetFailState` during the test. | Same. |
| `the plugin does not use a native called "X"` | A double named a native the plugin never references (typo, wrong methodmap name). | Fix the name; methodmap natives are `Type.Method`, properties `Type.Prop.get`. |
| `the plugin has not created a detour of "X"` | `SPTest_CallDetour` on a function with no detour. | Check gamedata name, that `DynamicDetour.FromConf` + `Enable` ran, and the game root. |
| `X takes N arguments, got M` | `SPTest_CallDetour` arguments don't match gamedata. | Pass every argument after `thisPtr`. |
| `array index out of bounds`, `divide by zero`, `invalid handle`, `stack/heap low`, ... | Real script errors, the same as on a game server. | Usually a plugin bug — or the test fed unrealistic input (e.g. a userid that doesn't exist). Check which. |
| `risky: the test performed no assertions` (WARN) | Passed without asserting. | Add an assertion, or `SPTest_ExpectNoErrors()` if not throwing is the point. |
| `sourcemod: client rejected` | `OnClientConnect` returned false in `SPTest_ConnectClient`. | Expected? Test the decision directly; otherwise fix setup. |
| `sourcemod: no free client slots` / `no free entity slots` | Too many `SPTest_ConnectClient`/entities. | Disconnect or use fewer. |
| Something "doesn't happen" (callback, removal, command, query answer) | It happens on the next frame: `RequestFrame`, `ServerCommand`, `QueryClientConVar`, `KickClient`, `RemoveEntity`. | `SPTest_Wait()` after the action. |
| A stored entity reference resolves to -1 | The entity was removed; references carry a serial and don't follow a reused index. | Expected — re-find the entity, or fix the plugin if it should have kept it. |
| `spcomp failed for ...: ... error 017: undefined symbol "x"` | Compile error, with spcomp's file(line) and a caret. | Fix the code. Missing `#include <foo>` → add the include via `sptest.json` `includes`/`includeDirs` or an `include/` dir next to the test. |
| `no tests found in ... (declare public void Test_Name())` | No public `Test_` functions (forgot `public`?). | Declare them `public void Test_...()`. |
| `... is not a test file: test file names end in _test.sp` | Wrong file name. | Rename. |
| `sptest: invalid config file` | Bad JSON in `sptest.json`. | Fix it. |
| Download/network errors on first run | Toolchain not cached. | Need network once, or `sptest fetch 1.12`; `SPTEST_CACHE` relocates the cache. |

## Techniques

### Narrow it down

- `--filter Name` runs only tests whose name contains the text (case-insensitive). Run the failing test alone first.
- Comment out steps or split the test until one action reproduces the failure.

### Print values

- `SPTest_Warn("g_State=%d, client=%N", g_State, client);` — the test still passes or fails as before, and the text is
  shown in a `WARN` block after the run. Best printf-debugging tool. Remove when done.
- `SPTest_Fail("state is %d", g_State);` — stop right there with a value.
- `PrintToServer` in the plugin goes to the server output, which is **not** printed unless an output assertion fails.

### Dump everything the plugin printed or recorded

```sourcepawn
SPTest_AssertOutputContains("<dump>");   // fails with: got ["line", "line", ...] — the whole output
SPTest_AssertCalled("<dump>");           // fails with every recorded call (SDKCall, ClientCommand, ...)
```

Use temporarily to see what actually happened, then replace with the real assertion.

### See what code ran

```shell
sptest test scripting/myplugin_test.sp --filter Kills --coverage
```

`missed lines 13-19` tells you a hook or branch never ran: the event wasn't hooked, a guard returned early (client not
in game, wrong team, convar disabled), the timer didn't come due (needs `SPTest_Advance`), or the removal needed a `SPTest_Wait`.
Coverage counts only the plugin's own files (not the test file or anything on the include path) and adds up across
the tests that ran, so filter to one test to see that test's path.

### Inspect the server from Go

For questions SourcePawn can't easily answer, load the plugin from a Go test and inspect `Server()`:
`Output()`, `Calls()`, `Errors()`, `FailState()`, `Entities(classname)`, `EntityInputs(i)`, `ConVar(name)`,
`ClientName(i)`, `LoadMemory(addr, size)`. See go-api.md.

## Is it the plugin, the test, or sptest?

1. **The test** — most common. Missing `SPTest_Wait`/`SPTest_Advance`, events not fired, client state not set (no team, dead),
   double installed too late, wrong expected value, `SPTest_AssertEquals` on floats/strings.
2. **The plugin** — a genuine bug the test found. Report it to the user with the failing test as evidence; don't
   rewrite the test to agree with the bug, and only fix the plugin if that's the task.
3. **sptest** — the fake server behaves differently from SourceMod for a native it models (wrong return, missing
   forward), or a core SourceMod native is unbound. Confirm against SourceMod's documented behaviour, then report it
   (or, inside the sptest repository, fix `pkg/sourcemod`). In the meantime a `SPTest_MockNative` in the test can stand in.
   Remember the deliberate non-goal: the game's own reactions aren't modelled, so that alone is not a bug.

Inside the sptest repository you can check whether a native is modelled with
`grep -rn '"NativeName"' pkg/sourcemod/*_natives.go`.
