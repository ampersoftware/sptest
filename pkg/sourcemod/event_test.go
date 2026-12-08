package sourcemod

import "testing"

func TestEvent_CopiesTheFields(t *testing.T) {
	loadServer(t, ``)
	fields := map[string]any{"userid": 1}

	e := newEvent("player_death", fields)
	fields["userid"] = 2

	if e.name != "player_death" || e.fields["userid"] != 1 {
		t.Errorf("newEvent() = %+v, want its own copy of the fields", e)
	}
}
