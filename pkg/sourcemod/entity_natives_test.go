package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestEntityNatives_CreateEntityByNameAndDispatchSpawnMakeALiveEntity(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnPluginStart()
{
	int entity = CreateEntityByName("info_target");
	DispatchSpawn(entity);
	char classname[64];
	GetEntityClassname(entity, classname, sizeof(classname));
	PrintToServer("%s %d", classname, IsValidEntity(entity));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"info_target 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if ent := s.entities.get(s.Entities("info_target")[0]); !ent.spawned {
		t.Error("entity not spawned")
	}
}

func TestEntityNatives_StoresPropertiesByTypeAndElement(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnPluginStart()
{
	int entity = CreateEntityByName("obj_sentrygun");
	SetEntProp(entity, Prop_Send, "m_iHealth", 150);
	SetEntProp(entity, Prop_Send, "m_iAmmo", 7, _, 2);
	SetEntPropFloat(entity, Prop_Send, "m_flModelScale", 1.5);
	SetEntPropString(entity, Prop_Data, "m_iName", "sentry");
	float origin[3] = {1.0, 2.0, 3.0};
	SetEntPropVector(entity, Prop_Send, "m_vecOrigin", origin);
	float read[3];
	GetEntPropVector(entity, Prop_Send, "m_vecOrigin", read);
	char name[32];
	GetEntPropString(entity, Prop_Data, "m_iName", name, sizeof(name));
	PrintToServer("%d %d %d %.1f %s %.0f %d",
		GetEntProp(entity, Prop_Send, "m_iHealth"),
		GetEntProp(entity, Prop_Send, "m_iAmmo", _, 2),
		GetEntProp(entity, Prop_Send, "m_iAmmo"),
		GetEntPropFloat(entity, Prop_Send, "m_flModelScale"),
		name, read[2],
		GetEntPropEnt(entity, Prop_Send, "m_hBuilder"));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"150 7 0 1.5 sentry 3 -1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestEntityNatives_FindEntityByClassnameWalksEntitiesInOrder(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnPluginStart()
{
	int entity = -1;
	while ((entity = FindEntityByClassname(entity, "tf_ammo_pack")) != -1)
	{
		PrintToServer("%d", entity);
	}
}
`)
	for range 2 {
		if _, err := s.CreateEntity("tf_ammo_pack"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.CreateEntity("prop_dynamic"); err != nil {
		t.Fatal(err)
	}

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"34", "35"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestEntityNatives_RecordsInputsAndKillsAtTheEndOfTheFrame(t *testing.T) {
	s := loadServer(t, `
#include <sdktools>
public void OnEntityCreated(int entity, const char[] classname)
{
	SetVariantInt(5);
	AcceptEntityInput(entity, "SetHealth");
	AcceptEntityInput(entity, "Kill");
}
`)

	index, err := s.CreateEntity("prop_physics")
	if err != nil {
		t.Fatal(err)
	}

	ent := s.entities.get(index)
	if len(ent.inputs) != 2 || ent.inputs[0] != newEntityInput("SetHealth", "5") || ent.inputs[1].Name != "Kill" {
		t.Errorf("inputs = %+v, want SetHealth(5) then Kill", ent.inputs)
	}
	if err = s.RunFrames(1); err != nil {
		t.Fatal(err)
	}
	if s.IsValidEntity(index) {
		t.Error("entity still valid after Kill and a frame")
	}
}

func TestEntityNatives_RejectInvalidEntities(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { PrintToServer("%d", IsValidEntity(500)); RemoveEntity(500); }
`)

	err := s.Start()

	if err == nil || !strings.Contains(err.Error(), "RemoveEntity") {
		t.Errorf("Start() = %v, want RemoveEntity to fail", err)
	}
	if got, want := s.Output(), []string{"0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestEntityNatives_SDKHookRecordsTheHook(t *testing.T) {
	s := loadServer(t, `
#include <sdkhooks>
public void OnEntityCreated(int entity, const char[] classname) { SDKHook(entity, SDKHook_OnTakeDamage, OnTakeDamage); }
Action OnTakeDamage(int victim, int &attacker, int &inflictor, float &damage, int &damagetype) { return Plugin_Continue; }
`)

	index, err := s.CreateEntity("obj_sentrygun")
	if err != nil {
		t.Fatal(err)
	}

	if hooks := s.entities.get(index).hooks; len(hooks) != 1 || s.plugin.FuncName(hooks[0].callback) != "OnTakeDamage" {
		t.Errorf("hooks = %+v, want OnTakeDamage", hooks)
	}
}

func TestEntityNatives_SDKUnhookRemovesAHookAndTakeDamageRunsTheRest(t *testing.T) {
	s := loadServer(t, `
#include <sdkhooks>
public void OnEntityCreated(int entity, const char[] classname)
{
	SDKHook(entity, SDKHook_OnTakeDamage, OnFirst);
	SDKHook(entity, SDKHook_OnTakeDamage, OnSecond);
	SDKUnhook(entity, SDKHook_OnTakeDamage, OnFirst);
	SDKHooks_TakeDamage(entity, 0, 0, 5.0, DMG_BURN, _, _, _, false);
	SDKHooks_TakeDamage(entity, 0, 0, 6.0);
}
public Action OnFirst(int victim, int &attacker, int &inflictor, float &damage, int &damagetype)
{
	PrintToServer("first");
	return Plugin_Continue;
}
public Action OnSecond(int victim, int &attacker, int &inflictor, float &damage, int &damagetype)
{
	PrintToServer("second %.0f %d", damage, damagetype);
	return Plugin_Continue;
}
`)

	if _, err := s.CreateEntity("obj_sentrygun"); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"second 5 8"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
