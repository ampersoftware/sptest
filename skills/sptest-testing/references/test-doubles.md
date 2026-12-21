# Test doubles: natives the server doesn't model

The fake server implements what ships with SourceMod. Natives of third-party extensions and library plugins
(SteamWorks, Connect, TF2 Attributes, TF Econ Data, TF2Items, another plugin's API) stay unbound, and calling one
fails:

```
OnPluginStart: native "SteamWorks_GetPublicIP" is not implemented (bind a fake for it)
    at OnPluginStart (scripting/myplugin.sp:12)
```

That is the cue to stand in for it. Never change the plugin, `#undef` the native, or mark it optional to dodge this.

Natives the plugin under test creates itself (`CreateNative` in `AskPluginLoad2`) are real: the test calls them
without a double (see recipes.md, "A library plugin's own API").

## Choosing a double

| You need | Use |
| --- | --- |
| The native to just return a constant | `SPTest_StubNative("Name", value)` |
| It to read arguments, write by-ref/array/string outputs, or return a computed value | `SPTest_MockNative("Name", Fake_Name)` |
| To count calls to a native the server already implements, keeping its behaviour | `SPTest_SpyNative("Name")` |
| `LibraryExists("name")` to be true | `SPTest_AddLibrary("name")` |
| A whole TF2 extension | `#include <sptest/tf2attributes>`, `<sptest/tf_econ_data>`, `<sptest/tf2items>` |
| JSON and HTTP from REST in Pawn | `#include <sptest/ripext>` |
| TCP and UDP sockets from the Socket extension | `#include <sptest/socket>` |

All of them last for the current test only. Put them in `BeforePluginStart` when `OnPluginStart` (or `OnMapStart`,
`OnConfigsExecuted`, `OnLibraryAdded`...) calls the native; otherwise in the test itself. The name must be a native
the plugin actually references, or the test fails with `the plugin does not use a native called "X"` — this catches
typos.

Doubles also work on natives the server does implement, to override its behaviour for one test.

## SPTest_MockNative

Declare the fake with the native's exact parameters and return type. The plugin and test share memory, so the fake
reads strings/arrays and writes by-reference arguments exactly as the real native would:

```sourcepawn
#include "myplugin.sp"
#include <sptest>

bool Fake_GetPublicIP(int ipaddr[4])
{
    ipaddr = {127, 0, 0, 1};
    return true;
}

int Fake_GetUserMessage(int client, char[] buffer, int maxlen)
{
    return strcopy(buffer, maxlen, "hello");
}

public void BeforePluginStart()
{
    SPTest_MockNative("SteamWorks_GetPublicIP", Fake_GetPublicIP);
    SPTest_StubNative("SteamWorks_IsConnected", true);
}

public void Test_AnnouncesTheAddress()
{
    SPTest_AssertOutputContains("127.0.0.1");
    SPTest_AssertNativeCalled("SteamWorks_GetPublicIP", 1);
}
```

A fake can record what it received into test globals for later assertions:

```sourcepawn
int g_LastClient = -1;
char g_LastName[64];

void Fake_SetByName(int entity, const char[] name, float value)
{
    g_LastClient = entity;
    strcopy(g_LastName, sizeof(g_LastName), name);
}
```

Globals in the test file reset with every test, like the plugin's.

Methodmap natives are named `Type.Method` (e.g. `ArrayList.Push`), property accessors `Type.Prop.get`/`.set`.

## Counting calls

```sourcepawn
SPTest_SpyNative("PrintToChat");                       // keeps printing, counts
SPTest_RunCommand(client, "sm_spam");
SPTest_AssertNativeCalled("PrintToChat", 3);           // exactly 3; -1 (default) = at least once
SPTest_AssertNativeNotCalled("KickClient");            // must be mocked/stubbed/spied first
int n = SPTest_NativeCalls("PrintToChat");
```

For natives the server *records* (SDKCall, ClientCommand, ChangeClientTeam, KickClient, EquipPlayerWeapon,
TF2_RespawnPlayer, ...) prefer `SPTest_AssertCalled("KickClient(2")` / `SPTest_CountCalls(...)` — no spy needed, and arguments are
checked too.

## Bundled fakes

Include them in the test file after the plugin and `<sptest>`. The plugin still compiles against the **real** include,
so it must be on the include path (`"includes"` URL or `"includeDirs"` in `sptest.json`, or `include/` next to the test).

```sourcepawn
#include "myplugin.sp"
#include <sptest>
#include <sptest/tf2attributes>   // attributes stored per entity; library "tf2attributes"
#include <sptest/tf_econ_data>    // item schema the test defines; library "tf_econ_data"
#include <sptest/tf2items>        // items as real handles; GiveNamedItem creates the entity; library "TF2Items"
#include <sptest/ripext>          // JSON as jansson does it; HTTP requests wait for the test; library "ripext"
#include <sptest/socket>          // sockets as real handles; the test plays the remote side; no library
```

Helpers they add for tests:

- **tf2attributes**: `TF2AttribFake_DefineAttribute(defIndex, name)` links a name and index (once any is defined,
  `TF2Attrib_IsValidAttributeName` accepts only defined names); `TF2AttribFake_Has(entity, name)`;
  `TF2AttribFake_Get(entity, name, fallback = 0.0)`. Natives needing game attribute classes or schema
  (`TF2Attrib_HookValue*`, `TF2Attrib_GetStaticAttribs`, `TF2Attrib_GetSOCAttribs`, ...) are not faked — `SPTest_MockNative` them.
- **tf_econ_data**: `TF2EconFake_DefineItem(itemdef, classname, loadoutSlot = -1, name, ...)` adds a schema item
  (`loadoutSlot` is the loadout slot for `TF2Econ_GetItemLoadoutSlot`; call `SPTest_DefineItem(itemdef, slot)` too for the
  weapon slot `EquipPlayerWeapon` uses). `TF2Econ_TranslateWeaponEntForClass` knows multi-class weapons. Attributes,
  qualities, rarities, particles and addresses are not faked.
- **tf2items**: items are handles (`delete`/`CloseHandle` work); `TF2Items_GiveNamedItem` creates and spawns the entity
  with def index, quality, level and owner, but doesn't equip it (`EquipPlayerWeapon` does, in the `SPTest_DefineItem` slot).
  `TF2ItemsFake_GetAttribute(entity, attribute, float &value)` reads an attribute the item set. The
  `TF2Items_OnGiveNamedItem` forwards are the game's to fire: call the plugin's forward from the test to test it.
- **ripext**: needs `ripext.inc`, `ripext/json.inc` and `ripext/http.inc` (three `"includes"` URLs under
  `https://raw.githubusercontent.com/ErikMinekus/sm-ripext/a607852767015fe358537092eba9f3611fb20b3f/pawn/scripting/include/`;
  the path below `include/` is kept). JSON handles are real and shared
  like jansson's; `ToString` output and `FromString` errors match jansson (floats are 32-bit, so a float read from
  JSON is written back with the float's digits). No request leaves the server: each one waits until
  `RIPExtFake_Respond(status, body = "", headers = "")` answers the oldest now, or `RIPExtFake_RespondError(error)`
  fails it, or `RIPExtFake_SetResponse(method, url, status, body, headers)` answers matching ones on the next frame
  (`SPTest_Wait`; set it in `BeforePluginStart` for requests `OnPluginStart` makes). Headers are `"Name: value"`
  lines. Inspect with `RIPExtFake_RequestCount()`, `RIPExtFake_WaitingCount()`, `RIPExtFake_FindRequest(method, url)`,
  `RIPExtFake_AssertRequested(method, url)` / `AssertNotRequested`, and per request (index, or -1 for the last)
  `RIPExtFake_GetRequestURL`, `GetRequestMethod`, `GetRequestBody`, `GetRequestData` (the posted JSON as a handle) and
  `GetRequestHeader`. A URL without `?` matches with or without the query; method `""` matches any. Files for
  `DownloadFile`, `UploadFile`, `ToFile` and `FromFile` live in memory: `RIPExtFake_SetFile(path, contents)`,
  `RIPExtFake_GetFile(path, buffer, maxlength)`.
- **socket**: needs `socket.inc` (`https://raw.githubusercontent.com/JoinedSenses/sm-ext-socket/f699399524dd0c0f4710400b38dda0f0f9e7d5d8/scripting/include/socket.inc`).
  The `SocketCreate` natives and the `Socket` methodmap both work, and raise the extension's errors (sending on a
  socket that is not connected, connecting one that is, `Listen` without `Bind`). No connection leaves the server: a
  connect waits until `SocketFake_Accept(socket = -1)` or `SocketFake_Refuse(socket = -1, errorNum = 111)` answers it;
  `SocketFake_Incoming(socket, remoteIP, remotePort)` connects to a listening socket and returns the child's index;
  `SocketFake_Receive(socket, data, size = -1)`, `SocketFake_Disconnect(socket = -1)` and
  `SocketFake_Error(socket, errorType, errorNum = 0)` act for the remote side. Each runs the plugin's callback now. Sends
  complete on the next frame (`SPTest_Wait`), running the SendqueueEmpty callback. Sockets are named by index in
  creation order (children included), or -1 for the last, and stay listed after the plugin closes them:
  `SocketFake_SocketCount()`, `SocketFake_FindSocket(host, port = 0)`, `SocketFake_IsClosed`, `IsConnecting`,
  `IsListening`, `GetRemote`, `GetBound`, `GetOption`. What the plugin sent, byte for byte: `SocketFake_GetSent`,
  `SentLength`, `SendCount`, `GetSend(socket, send, ...)`, `GetSendTarget` (where a `SendTo` went), `ClearSent`, and
  `SocketFake_AssertSent(socket, text)` / `AssertNotSent`. As in the extension, `SocketIsConnected` means open: true
  from `Connect` (before it completes) until the plugin disconnects, even after the remote side closes.
  `SocketFake_SetHostName(name)` sets what `SocketGetHostName` returns.

Read the fake's source for the exact helper signatures: `sptest includes <fake> --dir <dir>` writes them out, or in the sptest
repository they are in `pkg/sptest/include/sptest/`.

## Writing a reusable fake of your own

For an extension used across many test files, write an include the same way the bundled ones are written: declare a
public named `__sptest_setup_<name>`, which the runner calls before `BeforePluginStart` in every test, and in it
`SPTest_MockNativeIfUsed` each native (a plugin uses only some of them) and `SPTest_AddLibrary` the library.

```sourcepawn
// scripting/include/sptest_steamworks.inc
#if defined _sptest_steamworks_included
 #endinput
#endif
#define _sptest_steamworks_included

#include <sptest>
#include <SteamWorks>

static bool g_SteamWorksFakeConnected = true;

stock void SteamWorksFake_SetConnected(bool connected) { g_SteamWorksFakeConnected = connected; }

static bool SteamWorksFake_IsConnected() { return g_SteamWorksFakeConnected; }

public void __sptest_setup_steamworks()
{
    g_SteamWorksFakeConnected = true;
    SPTest_MockNativeIfUsed("SteamWorks_IsConnected", SteamWorksFake_IsConnected);
    SPTest_AddLibrary("SteamWorks");
}
```

## From Go

`sptest.WithNative(name, fn)` binds a Go function before the plugin starts, for both `Load` and `RunFile`. See
[go-api.md](go-api.md).
