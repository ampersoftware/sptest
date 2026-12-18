package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestEventNatives_ReadFieldsWithDefaults(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { HookEvent("player_hurt", OnHurt); }
void OnHurt(Event event, const char[] name, bool dontBroadcast)
{
	char weapon[32], missing[32], eventName[32];
	event.GetString("weapon", weapon, sizeof(weapon));
	event.GetString("missing", missing, sizeof(missing), "none");
	event.GetName(eventName, sizeof(eventName));
	PrintToServer("%d %d %.1f %d %d %s %s %s",
		event.GetInt("userid"), event.GetInt("missing", 7),
		event.GetFloat("damage"), event.GetBool("crit"), event.GetBool("missing", true),
		weapon, missing, eventName);
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	err := s.FireEvent("player_hurt", map[string]any{"userid": 3, "damage": float32(12.5), "crit": true, "weapon": "wrench"})
	if err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"3 7 12.5 1 1 wrench none player_hurt"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestEventNatives_PreHooksCanChangeFieldsForPostHooks(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	HookEvent("player_death", OnPre, EventHookMode_Pre);
	HookEvent("player_death", OnPost);
}
Action OnPre(Event event, const char[] name, bool dontBroadcast)
{
	event.SetInt("userid", 9);
	event.SetString("weapon", "sentry");
	return Plugin_Changed;
}
void OnPost(Event event, const char[] name, bool dontBroadcast)
{
	char weapon[16];
	event.GetString("weapon", weapon, sizeof(weapon));
	PrintToServer("%d %s", event.GetInt("userid"), weapon);
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.FireEvent("player_death", map[string]any{"userid": 1}); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"9 sentry"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestEventNatives_UnhookEventStopsTheHookAndRejectsUnknownHooks(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	HookEvent("round_start", OnRound);
	UnhookEvent("round_start", OnRound);
	UnhookEvent("round_start", OnRound);
}
void OnRound(Event event, const char[] name, bool dontBroadcast) { PrintToServer("round"); }
`)

	err := s.Start()

	if err == nil || !strings.Contains(err.Error(), "no hook") {
		t.Errorf("Start() = %v, want the second unhook to fail", err)
	}
	if err = s.FireEvent("round_start", nil); err != nil {
		t.Fatal(err)
	}
	if got := s.Output(); len(got) != 0 {
		t.Errorf("Output() = %q, want no hook to run", got)
	}
}

func TestEventNatives_CreateEventAndFireRunTheHooks(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { HookEvent("player_death", OnDeath); }
void OnDeath(Event event, const char[] name, bool dontBroadcast)
{
	char weapon[16];
	event.GetString("weapon", weapon, sizeof(weapon));
	PrintToServer("%s %d %s %d", name, event.GetInt("userid"), weapon, dontBroadcast);
}
public void OnMapStart()
{
	Event event = CreateEvent("player_death");
	event.SetInt("userid", 2);
	event.SetString("weapon", "wrench");
	event.BroadcastDisabled = true;
	event.Fire();

	Handle legacy = CreateEvent("player_death");
	SetEventInt(legacy, "userid", 3);
	FireEvent(legacy);

	Event cancelled = CreateEvent("player_death");
	cancelled.Cancel();
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	open := s.handles.count()

	if err := s.StartMap("ctf_2fort"); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"player_death 2 wrench 1", "player_death 3  0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got := s.handles.count(); got != open {
		t.Errorf("open handles = %d, want %d (every event closed)", got, open)
	}
}

func TestEventNatives_FireToClientIsRecordedAndKeepsTheEventOpen(t *testing.T) {
	s := loadServer(t, `
public void Send(int client)
{
	Event event = CreateEvent("player_death", true);
	SetEventBroadcast(event, true);
	char name[32];
	GetEventName(event, name, sizeof(name));
	event.FireToClient(client);
	PrintToServer("%s %d", name, event.BroadcastDisabled);
	event.Cancel();
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, _ := s.ConnectClient("Alice", ClientHuman, 0)

	if _, err := s.plugin.InvokeName("Send", int32(client)); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"player_death 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, want := s.Calls(), []string{`Event.FireToClient(1, "player_death")`}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}
