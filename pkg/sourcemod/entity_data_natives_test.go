package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestEntityDataNatives_OffsetsReachTheSamePropertiesAsGetEntProp(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnPluginStart()
{
	int ent = CreateEntityByName("prop_dynamic");
	int health = FindSendPropInfo("CBaseEntity", "m_iHealth");
	PropFieldType type;
	SetEntProp(ent, Prop_Data, "m_iHealth", 70000);
	int data = FindDataMapInfo(ent, "m_iHealth", type);
	PrintToServer("same %d %d type %d", health == data, health == FindSendPropOffs("CBaseEntity", "m_iHealth"), type);
	PrintToServer("%d %d %d", GetEntData(ent, health), GetEntData(ent, health, 2), GetEntData(ent, health, 1));
	SetEntData(ent, health, 125);
	int speed = FindSendPropInfo("CBaseEntity", "m_flSpeed");
	SetEntDataFloat(ent, speed, 2.5, true);
	int origin = FindSendPropInfo("CBaseEntity", "m_vecOrigin");
	SetEntDataVector(ent, origin, view_as<float>({1.0, 2.0, 3.0}));
	int model = FindDataMapInfo(ent, "m_ModelName");
	PrintToServer("copied %d", SetEntDataString(ent, model, "models/crate.mdl", 7));
	float vec[3];
	char text[32];
	GetEntPropVector(ent, Prop_Send, "m_vecOrigin", vec);
	GetEntPropString(ent, Prop_Data, "m_ModelName", text, sizeof(text));
	PrintToServer("%d %.1f %.0f %s %d", GetEntProp(ent, Prop_Send, "m_iHealth"), GetEntPropFloat(ent, Prop_Send, "m_flSpeed"),
		vec[2], text, GetEdictFlags(ent) & FL_EDICT_CHANGED);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"same 1 1 type 1", "70000 4464 112", "copied 6", "125 2.5 3 models 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestEntityDataNatives_OtherOffsetsReachTheEntitysMemory(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnPluginStart()
{
	int ent = CreateEntityByName("prop_dynamic");
	SetEntData(ent, 8, 0x01020304);
	SetEntDataFloat(ent, 12, 1.5);
	SetEntDataString(ent, 16, "hi", 8);
	char text[8];
	GetEntDataString(ent, 16, text, sizeof(text));
	Address base = GetEntityAddress(ent);
	PrintToServer("%d %d %.1f %s", GetEntData(ent, 8, 1), LoadFromAddress(base + view_as<Address>(8), NumberType_Int32) == 0x01020304,
		GetEntDataFloat(ent, 12), text);
	GetEntData(ent, 0);
}
`)

	err := s.Start()

	if err == nil || !strings.Contains(err.Error(), "Offset 0 is invalid") {
		t.Errorf("Start() = %v, want the invalid offset error", err)
	}
	if got, want := s.Output(), []string{"4 1 1.5 hi"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestEntityDataNatives_EntityHandlesHoldIndexesUntilTheEntityIsGone(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
int g_Owner, g_Target, g_Offset;
public void OnPluginStart()
{
	g_Owner = CreateEntityByName("prop_dynamic");
	g_Target = CreateEntityByName("prop_dynamic");
	g_Offset = FindSendPropInfo("CBaseEntity", "m_hOwnerEntity");
	SetEntDataEnt2(g_Owner, g_Offset, g_Target);
	SetEntDataEnt2(g_Owner, 32, EntIndexToEntRef(g_Target));
	Address slot = GetEntityAddress(g_Owner) + view_as<Address>(64);
	StoreEntityToHandleAddress(slot, g_Target);
	PrintToServer("%d %d %d", GetEntDataEnt2(g_Owner, g_Offset) == g_Target, GetEntDataEnt2(g_Owner, 32) == g_Target,
		LoadEntityFromHandleAddress(slot) == g_Target);
	SetEntDataEnt(g_Owner, 40, 0);
	PrintToServer("%d %d", GetEntDataEnt2(g_Owner, 40), GetEntDataEnt(g_Owner, 40));
	RemoveEntity(g_Target);
}
public void Check()
{
	Address slot = GetEntityAddress(g_Owner) + view_as<Address>(64);
	PrintToServer("%d %d %d", GetEntDataEnt2(g_Owner, g_Offset), GetEntDataEnt2(g_Owner, 32), LoadEntityFromHandleAddress(slot));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if err := s.RunFrames(1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Check"); err != nil {
		t.Fatal(err)
	}

	want := []string{"1 1 1", "-1 0", "-1 -1 -1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestEntityDataNatives_HandleAddressesRefuseNullAndReservedMemory(t *testing.T) {
	s := loadServer(t, `
public void Load(int address) { LoadEntityFromHandleAddress(view_as<Address>(address)); }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	for address, want := range map[int32]string{0: "Address cannot be null", 0x100: "pointing to reserved memory"} {
		if _, err := s.plugin.InvokeName("Load", address); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Load(%#x) = %v, want %q", address, err, want)
		}
	}
}
