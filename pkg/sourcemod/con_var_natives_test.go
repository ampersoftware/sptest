package sourcemod

import (
	"slices"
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
