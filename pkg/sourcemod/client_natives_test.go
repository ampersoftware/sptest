package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestClientNatives_ReportNoClientsInGame(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	PrintToServer("%d %d %d", IsClientInGame(1), IsClientConnected(MaxClients), GetClientOfUserId(2));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"0 0 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestClientNatives_RejectClientsThatAreNotConnected(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { GetClientTeam(1); }
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "client 1 is not connected") {
		t.Errorf("Start() = %v, want a not connected error", err)
	}
}

func TestClientNatives_RejectInvalidClientIndexes(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { IsClientInGame(MaxClients + 1); }
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "is invalid") {
		t.Errorf("Start() = %v, want an invalid index error", err)
	}
}
