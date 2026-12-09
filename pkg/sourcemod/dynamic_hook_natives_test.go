package sourcemod

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDynamicHookNatives_DetourCallbacksReadParamsAndSetTheReturn(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "gamedata"), 0o755); err != nil {
		t.Fatal(err)
	}
	gamedata := `
"Games"
{
	"tf"
	{
		"Signatures" { "PointIsWithin" { "linux" "@sym" } }
		"Functions"
		{
			"CFuncRespawnRoom::PointIsWithin"
			{
				"signature" "PointIsWithin"
				"callconv"  "thiscall"
				"return"    "bool"
				"this"      "entity"
				"arguments" { "point" { "type" "vectorptr" } "team" { "type" "int" } }
			}
		}
	}
}`
	if err := os.WriteFile(filepath.Join(root, "gamedata", "test.txt"), []byte(gamedata), 0o644); err != nil {
		t.Fatal(err)
	}
	s := loadServer(t, `
#include <dhooks>
public void OnPluginStart()
{
	DynamicDetour detour = DynamicDetour.FromConf(new GameData("test"), "CFuncRespawnRoom::PointIsWithin");
	detour.Enable(Hook_Pre, OnPointIsWithin);
	detour.Enable(Hook_Post, OnPointIsWithinPost);
}
MRESReturn OnPointIsWithin(int entity, DHookReturn ret, DHookParam params)
{
	float point[3];
	params.GetVector(1, point);
	PrintToServer("%d %.0f %d %d", entity, point[2], params.Get(2), DHookGetParam(params, 0));
	ret.Value = true;
	return MRES_Supercede;
}
MRESReturn OnPointIsWithinPost(int entity, DHookReturn ret, DHookParam params)
{
	PrintToServer("post %d", ret.Value);
	return MRES_Ignored;
}
`, WithGameRoot(root))
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	result, value, err := s.CallDetour("CFuncRespawnRoom::PointIsWithin", 70, [3]float32{1, 2, 3}, int32(2))
	if err != nil {
		t.Fatal(err)
	}

	if result != 3 || value != 1 {
		t.Errorf("CallDetour() = %d, %d, want MRES_Supercede (3), 1", result, value)
	}
	if got, want := s.Output(), []string{"70 3 2 2", "post 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, ok := s.DetourArgTypes("CFuncRespawnRoom::PointIsWithin"); !ok || !slices.Equal(got, []string{"vectorptr", "int"}) {
		t.Errorf("DetourArgTypes() = %q, %v, want [vectorptr int]", got, ok)
	}
	if _, _, err = s.CallDetour("Missing", 0); !errors.Is(err, ErrNoDetour) {
		t.Errorf("CallDetour(Missing) = %v, want ErrNoDetour", err)
	}
	if _, _, err = s.CallDetour("CFuncRespawnRoom::PointIsWithin", 70); err == nil {
		t.Error("CallDetour() with too few params succeeded")
	}
}
