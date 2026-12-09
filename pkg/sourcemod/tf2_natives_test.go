package sourcemod

import (
	"slices"
	"testing"
)

func TestTF2Natives_RespawnPlayerBringsThePlayerBackAlive(t *testing.T) {
	s := loadServer(t, `
#include <tf2>
public void OnClientPutInServer(int client)
{
	PrintToServer("%d", IsPlayerAlive(client));
	TF2_RespawnPlayer(client);
	PrintToServer("%d", IsPlayerAlive(client));
}
`)

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"0", "1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, want := s.Calls(), []string{"TF2_RespawnPlayer(1)"}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}
