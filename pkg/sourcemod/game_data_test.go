package sourcemod

import (
	"testing"

	"github.com/ampersoftware/sptest/internal/keyvalues"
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

	g := newGameData("test", root, games["tf"])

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

func TestGameData_ReadsKeysAndResolvesAddresses(t *testing.T) {
	loadServer(t, ``)
	root, err := keyvalues.Parse(`
"Games"
{
	"tf"
	{
		"Keys"
		{
			"Plain" "value"
			"PerPlatform" { "windows" "win" "linux" "lin" }
		}
		"Signatures" { "Sig" { "linux" "@sym" } }
		"Addresses"
		{
			"FromSig" { "signature" "Sig" }
			"Broken" { "signature" "Missing" }
		}
	}
}`)
	if err != nil {
		t.Fatal(err)
	}

	g := newGameData("test", root, games["tf"])

	if value, ok := g.keyValue("Plain"); !ok || value != "value" {
		t.Errorf("keyValue(Plain) = %q, %v; want value", value, ok)
	}
	if value, ok := g.keyValue("PerPlatform"); !ok || value != "lin" {
		t.Errorf("keyValue(PerPlatform) = %q, %v; want the linux value", value, ok)
	}
	if _, ok := g.keyValue("Missing"); ok {
		t.Error("keyValue(Missing) is ok, want false")
	}
	if !g.resolvesAddress("FromSig") || g.resolvesAddress("Broken") || g.resolvesAddress("Missing") {
		t.Error("resolvesAddress() is wrong: want only FromSig to resolve")
	}
}

func TestGameData_ReadsOnlyTheBlocksOfTheServersGame(t *testing.T) {
	root, err := keyvalues.Parse(`
"Games"
{
	"#default" { "Offsets" { "Shared" { "linux" "1" } "Override" { "linux" "1" } } }
	"tf" { "Offsets" { "Override" { "linux" "2" } "TFOnly" { "linux" "3" } } }
	"Counter-Strike: Source" { "Offsets" { "Override" { "linux" "4" } } }
	"#default"
	{
		"Offsets" { "BeforeSupported" { "linux" "5" } }
		"#supported" { "engine" "orangebox_valve" }
		"Offsets" { "Source2009" { "linux" "6" } }
	}
	"#default"
	{
		"#supported" { "game" "csgo" "engine" "csgo" }
		"Offsets" { "CSGOOnly" { "linux" "7" } }
	}
}`)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		folder string
		want   map[string]int32
	}{
		{"tf", map[string]int32{"Shared": 1, "Override": 2, "TFOnly": 3, "BeforeSupported": 5, "Source2009": 6, "CSGOOnly": -1}},
		{"cstrike", map[string]int32{"Shared": 1, "Override": 4, "TFOnly": -1, "Source2009": 6, "CSGOOnly": -1}},
		{"csgo", map[string]int32{"Shared": 1, "Override": 1, "TFOnly": -1, "BeforeSupported": 5, "Source2009": -1, "CSGOOnly": 7}},
	}
	for _, c := range cases {
		g := newGameData("test", root, games[c.folder])
		for name, want := range c.want {
			if got := g.offset(name); got != want {
				t.Errorf("%s: offset(%s) = %d, want %d", c.folder, name, got, want)
			}
		}
	}
}
