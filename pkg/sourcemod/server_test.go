package sourcemod

import (
	"errors"
	"slices"
	"strings"
	"testing"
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
	if got, want := s.GameTime(), 3*TickInterval; got != want {
		t.Errorf("GameTime() = %v, want %v", got, want)
	}
}

func TestServer_AdvanceRunsEnoughFramesForTheTimeToPass(t *testing.T) {
	s := loadServer(t, ``)

	if err := s.Advance(1); err != nil {
		t.Fatalf("Advance() = %v", err)
	}

	if got := s.GameTime(); got < 1 || got > 1+TickInterval {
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
