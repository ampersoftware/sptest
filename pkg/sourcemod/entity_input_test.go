package sourcemod

import "testing"

func TestEntityInput_HoldsTheNameAndVariant(t *testing.T) {
	loadServer(t, ``)

	input := newEntityInput("SetHealth", "5")

	if input.Name != "SetHealth" || input.Value != "5" {
		t.Errorf("newEntityInput() = %+v", input)
	}
}
