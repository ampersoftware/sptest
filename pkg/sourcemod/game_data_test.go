package sourcemod

import (
	"testing"

	"github.com/ampersoftware/sptest/pkg/keyvalues"
)

func TestGameData_MergesGameBlocksAndResolvesFunctions(t *testing.T) {
	loadServer(t, ``)
	root, err := keyvalues.Parse(`
"Games"
{
	"#default"
	{
		"Offsets" { "Spawn" { "windows" "22" "linux" "23" } }
	}
	"tf"
	{
		"Signatures" { "CTFPlayer::DropAmmoPack" { "linux" "@sym" } }
		"Functions"
		{
			"DropAmmoPack" { "signature" "CTFPlayer::DropAmmoPack" }
			"Spawn" { "offset" "Spawn" }
			"Broken" { "signature" "Missing" }
		}
	}
}`)
	if err != nil {
		t.Fatal(err)
	}

	g := newGameData("test", root)

	if got := g.offset("Spawn"); got != 23 {
		t.Errorf("offset(Spawn) = %d, want the linux value 23", got)
	}
	if got := g.offset("Missing"); got != -1 {
		t.Errorf("offset(Missing) = %d, want -1", got)
	}
	cases := []struct {
		name          string
		needSignature bool
		want          bool
	}{
		{"DropAmmoPack", true, true},
		{"Spawn", false, true},
		{"Spawn", true, false},
		{"Broken", true, false},
		{"Missing", false, false},
	}
	for _, c := range cases {
		if got := g.resolvesFunction(c.name, c.needSignature); got != c.want {
			t.Errorf("resolvesFunction(%s, %t) = %t, want %t", c.name, c.needSignature, got, c.want)
		}
	}
}
