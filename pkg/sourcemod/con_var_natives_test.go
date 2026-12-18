package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestConVarNatives_CreateConVarReturnsTheExistingConVar(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ConVar first = CreateConVar("sm_test", "5", "A test convar.");
	ConVar second = CreateConVar("sm_test", "9");
	PrintToServer("%d %d", first == second, second.IntValue);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 5"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestConVarNatives_FindConVarReturnsNullForAMissingConVar(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { PrintToServer("%d", FindConVar("missing") == null); }
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestConVarNatives_ReadsAndWritesEveryType(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ConVar cv = FindConVar("mp_test");
	cv.SetFloat(2.5);
	PrintToServer("%.1f %d %d", cv.FloatValue, cv.IntValue, cv.BoolValue);
	cv.SetBool(false);
	char value[16], def[16], name[16];
	cv.GetString(value, sizeof(value));
	cv.GetDefault(def, sizeof(def));
	cv.GetName(name, sizeof(name));
	PrintToServer("%s %s %s", value, def, name);
	cv.RestoreDefault();
	PrintToServer("%d", cv.IntValue);
}
`)
	s.AddConVar("mp_test", "7")

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"2.5 2 1", "0 7 mp_test", "7"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestConVarNatives_ChangeHooksSeeTheOldAndNewValue(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ConVar cv = CreateConVar("sm_test", "1");
	cv.AddChangeHook(OnChanged);
	cv.SetInt(2);
	cv.SetInt(2);
}
void OnChanged(ConVar convar, const char[] oldValue, const char[] newValue) { PrintToServer("%s -> %s", oldValue, newValue); }
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 -> 2"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestConVarNatives_BoundsFlagsAndDescription(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ConVar cv = CreateConVar("sm_test", "5", "A test convar.", FCVAR_NOTIFY, true, 1.0, true, 10.0);
	float lower, upper;
	bool hasLower = cv.GetBounds(ConVarBound_Lower, lower);
	bool hasUpper = cv.GetBounds(ConVarBound_Upper, upper);
	PrintToServer("bounds %d %.1f %d %.1f", hasLower, lower, hasUpper, upper);
	cv.IntValue = 50;
	PrintToServer("clamped %d", cv.IntValue);
	cv.SetBounds(ConVarBound_Upper, false);
	cv.IntValue = 50;
	SetConVarBounds(cv, ConVarBound_Lower, true, 2.0);
	PrintToServer("unbounded %d upper %d", cv.IntValue, GetConVarBounds(cv, ConVarBound_Upper, upper));
	char text[32];
	cv.GetDescription(text, sizeof(text));
	PrintToServer("%s %d", text, cv.Flags == FCVAR_NOTIFY);
	cv.Flags |= FCVAR_PROTECTED;
	SetConVarFlags(cv, GetConVarFlags(cv) | FCVAR_CHEAT);
	PrintToServer("flags %d", cv.Flags == FCVAR_NOTIFY | FCVAR_PROTECTED | FCVAR_CHEAT);
	GetConVarName(cv, text, sizeof(text));
	PrintToServer("%s plugin %d", text, cv.Plugin == GetMyHandle());
	PrintToServer("game plugin %d", FindConVar("mp_timelimit").Plugin == null);
	ResetConVar(cv);
	GetConVarDefault(cv, text, sizeof(text));
	PrintToServer("reset %d default %s", cv.IntValue, text);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"bounds 1 1.0 1 10.0",
		"clamped 10",
		"unbounded 50 upper 0",
		"A test convar. 1",
		"flags 1",
		"sm_test plugin 1",
		"game plugin 1",
		"reset 5 default 5",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestConVarNatives_RemoveChangeHookStopsItAndRaisesForAnUnknownOne(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ConVar cv = CreateConVar("sm_test", "1");
	cv.AddChangeHook(OnChanged);
	cv.IntValue = 2;
	UnhookConVarChange(cv, OnChanged);
	cv.IntValue = 3;
	cv.RemoveChangeHook(OnChanged);
}
void OnChanged(ConVar convar, const char[] oldValue, const char[] newValue) { PrintToServer("%s -> %s", oldValue, newValue); }
`)

	err := s.Start()

	if err == nil || !strings.Contains(err.Error(), `Convar "sm_test" has no active hook`) {
		t.Errorf("Start() = %v, want the no active hook error", err)
	}
	if got, want := s.Output(), []string{"1 -> 2"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestConVarNatives_ReplicateToClientIsRecordedAndRefusesBots(t *testing.T) {
	s := loadServer(t, `
public void Replicate(int client)
{
	ConVar cv = CreateConVar("sm_test", "1");
	PrintToServer("%d", cv.ReplicateToClient(client, "2"));
	PrintToServer("%d", SendConVarValue(client, cv, "3"));
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	human, _ := s.ConnectClient("Alice", ClientHuman, 0)
	bot, _ := s.ConnectClient("Bot", ClientBot, 0)

	if _, err := s.plugin.InvokeName("Replicate", int32(human)); err != nil {
		t.Fatal(err)
	}
	_, err := s.plugin.InvokeName("Replicate", int32(bot))

	if err == nil || !strings.Contains(err.Error(), "is fake and cannot be targeted") {
		t.Errorf("Replicate(bot) = %v, want the fake client error", err)
	}
	want := []string{`SendConVarValue(1, "sm_test", "2")`, `SendConVarValue(1, "sm_test", "3")`}
	if got := s.Calls(); !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestConVarNatives_QueryClientConVarAnswersOnTheNextFrame(t *testing.T) {
	s := loadServer(t, `
public void Query(int client)
{
	PrintToServer("cookie %d", QueryClientConVar(client, "cl_interp", OnQueried, 7));
}
public void OnQueried(QueryCookie cookie, int client, ConVarQueryResult result, const char[] name, const char[] value, any data)
{
	PrintToServer("%d %d %d %s=%s %d", cookie, client, result, name, value, data);
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	human, _ := s.ConnectClient("Alice", ClientHuman, 0)
	bot, _ := s.ConnectClient("Bot", ClientBot, 0)
	other, _ := s.ConnectClient("Bob", ClientHuman, 0)
	if err := s.SetClientConVar(human, "cl_interp", "0.1"); err != nil {
		t.Fatal(err)
	}

	for _, client := range []int{human, bot, other} {
		if _, err := s.plugin.InvokeName("Query", int32(client)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DisconnectClient(other); err != nil {
		t.Fatal(err)
	}
	if err := s.RunFrames(1); err != nil {
		t.Fatal(err)
	}

	want := []string{"cookie 1", "cookie 0", "cookie 2", "2 3 -1 = 7", "1 1 0 cl_interp=0.1 7"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
