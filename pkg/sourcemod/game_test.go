package sourcemod

import "testing"

func TestGame_MatchesGamedataByFolderDescriptionAndEngine(t *testing.T) {
	tf, csgo, nd := games["tf"], games["csgo"], games["nucleardawn"]

	if !tf.matchesGame("tf") || !tf.matchesGame("TF") || !tf.matchesGame("Team Fortress") {
		t.Error("tf does not match its folder, case-insensitively, or its description")
	}
	if tf.matchesGame("cstrike") || tf.matchesGame("team fortress") {
		t.Error("tf matches another folder, or its description in another case")
	}
	if !tf.matchesEngine("tf2") || !tf.matchesEngine("orangebox_valve") || tf.matchesEngine("css") {
		t.Error("tf does not match exactly tf2 and its base engine orangebox_valve")
	}
	if !nd.matchesEngine("left4dead2") || csgo.baseEngineName() != "" || csgo.matchesEngine("") {
		t.Error("Nuclear Dawn does not match left4dead2, or CS:GO has a base engine")
	}
}

func TestGame_LoadsOnlyItsOwnGameExtension(t *testing.T) {
	cases := []struct {
		folder, extension string
		lacks             []string
	}{
		{"tf", "game.tf2.ext", []string{"game.cstrike.ext", "games/game.cstrike.ext"}},
		{"cstrike", "game.cstrike.ext", []string{"game.tf2.ext"}},
		{"csgo", "game.cstrike.ext", []string{"game.tf2.ext"}},
		{"left4dead2", "", []string{"game.tf2.ext", "games/game.cstrike.ext"}},
	}
	for _, c := range cases {
		g := games[c.folder]
		if got := g.extension(); got != c.extension {
			t.Errorf("%s: extension() = %q, want %q", c.folder, got, c.extension)
		}
		for _, file := range c.lacks {
			if !g.lacksExtension(file) {
				t.Errorf("%s: lacksExtension(%q) = false, want true", c.folder, file)
			}
		}
		if g.lacksExtension("sdktools.ext") || (c.extension != "" && g.lacksExtension("games/"+c.extension)) {
			t.Errorf("%s: lacks sdktools or its own game extension", c.folder)
		}
	}
}

func TestGame_CommandLineStartsTheGamesDedicatedServer(t *testing.T) {
	if got, want := games["csgo"].commandLine(), "./srcds_linux -game csgo -console +maxplayers 24 +map unknown"; got != want {
		t.Errorf("commandLine() = %q, want %q", got, want)
	}
}
