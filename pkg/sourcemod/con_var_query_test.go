package sourcemod

import (
	"slices"
	"testing"
)

func TestConVarQuery_AnswersWithTheClientsValueOrNotFound(t *testing.T) {
	s := loadServer(t, `
public void OnQueried(QueryCookie cookie, int client, ConVarQueryResult result, const char[] name, const char[] value, any data)
{
	PrintToServer("%d %d %d %s=%s %d", cookie, client, result, name, value, data);
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, err := s.ConnectClient("Alice", ClientHuman, 0)
	if err != nil {
		t.Fatal(err)
	}
	callback, _ := s.plugin.Public("OnQueried")
	if err = s.SetClientConVar(client, "cl_interp", "0.1"); err != nil {
		t.Fatal(err)
	}

	newConVarQuery(3, client, "cl_interp", callback, 7).answer(s, s.clients[client])
	newConVarQuery(4, client, "missing", callback, 8).answer(s, s.clients[client])
	newConVarQuery(5, client, "cl_interp", callback, 9).cancel(s)

	want := []string{"3 1 0 cl_interp=0.1 7", "4 1 1 missing= 8", "5 1 -1 = 9"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
