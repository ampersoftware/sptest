package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestMemoryNatives_LoadWhatWasStoredInAnEntitysMemory(t *testing.T) {
	s := loadServer(t, `
public void OnEntityCreated(int entity, const char[] classname)
{
	Address address = GetEntityAddress(entity);
	StoreToAddress(address + view_as<Address>(8), 0x1234, NumberType_Int16);
	PrintToServer("%x %d %d", LoadFromAddress(address + view_as<Address>(8), NumberType_Int32),
		LoadFromAddress(address + view_as<Address>(12), NumberType_Int32),
		LoadFromAddress(view_as<Address>(0x5000), NumberType_Int8));
}
`)
	s.StoreMemory(0x5000, 3, 1)

	if _, err := s.CreateEntity("func_respawnroom"); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1234 0 3"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestMemoryNatives_RejectUnmappedAddresses(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { LoadFromAddress(view_as<Address>(0x7000), NumberType_Int32); }
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "is not mapped") {
		t.Errorf("Start() = %v, want an unmapped address error", err)
	}
}
