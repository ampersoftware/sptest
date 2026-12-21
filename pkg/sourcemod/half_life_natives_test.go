package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestHalfLifeNatives_DescribeTheGameAndTheServer(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char folder[8], description[32], steam3[32], steam64[32];
	GetGameFolderName(folder, sizeof(folder));
	GetGameDescription(description, sizeof(description));
	GetServerAuthId(AuthId_Steam3, steam3, sizeof(steam3));
	GetServerAuthId(AuthId_SteamID64, steam64, sizeof(steam64));
	PrintToServer("%d %d %d %s %s", GetEngineVersion() == Engine_TF2, GuessSDKVersion() == SOURCE_SDK_EPISODE2VALVE,
		IsDedicatedServer(), folder, description);
	PrintToServer("%s %s %d", steam3, steam64, GetServerSteamAccountId());
	LogToGame("game %d", 1);
}
public void Tick() { PrintToServer("%d %.3f", GetGameTickCount(), GetGameFrameTime()); }
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if err := s.RunFrames(3); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Tick"); err != nil {
		t.Fatal(err)
	}

	want := []string{"1 1 1 tf Team Fortress", "[G:1:1] 85568392920039425 1", "L game 1", "3 0.015"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestHalfLifeNatives_FindMapsInTheCycleAndTheOneRunning(t *testing.T) {
	s := loadServer(t, `
public void Find(const char[] map)
{
	char found[64], display[64];
	FindMapResult result = FindMap(map, found, sizeof(found));
	bool known = GetMapDisplayName(map, display, sizeof(display));
	PrintToServer("%s: %d %d %s %d %s", map, IsMapValid(map), result, found, known, display);
}
`)
	s.SetMapCycle([]string{"cp_dustbowl", "workshop/ctf_example.ugc123"})
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if err := s.StartMap("pl_upward"); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"CP_DUSTBOWL", "cp_dust", "pl_upward", "workshop/ctf_example.ugc123", "koth_missing"} {
		if _, err := s.plugin.InvokeName("Find", name); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{
		"CP_DUSTBOWL: 1 0 cp_dustbowl 1 cp_dustbowl",
		"cp_dust: 1 2 cp_dustbowl 1 cp_dustbowl",
		"pl_upward: 1 0 pl_upward 1 pl_upward",
		"workshop/ctf_example.ugc123: 1 0 workshop/ctf_example.ugc123 1 ctf_example",
		"koth_missing: 0 1  0 koth_missing",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestHalfLifeNatives_PrecacheTablesHandOutIndexesUntilTheMapChanges(t *testing.T) {
	s := loadServer(t, `
public void Precache()
{
	int first = PrecacheModel("models/a.mdl");
	int second = PrecacheModel("models/b.mdl");
	int again = PrecacheModel("models/a.mdl");
	bool sound = PrecacheSound("ui/hit.wav");
	PrintToServer("%d %d %d %d %d", first, second, again, sound, PrecacheDecal("decals/x"));
	Check();
}
public void Check()
{
	PrintToServer("%d %d %d %d", IsModelPrecached("models/a.mdl"), IsSoundPrecached("ui/hit.wav"),
		IsDecalPrecached("decals/x"), IsGenericPrecached("models/a.mdl"));
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if _, err := s.plugin.InvokeName("Precache"); err != nil {
		t.Fatal(err)
	}
	if err := s.StartMap("cp_dustbowl"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.plugin.InvokeName("Check"); err != nil {
		t.Fatal(err)
	}

	want := []string{"1 2 1 1 1", "1 1 1 0", "0 0 0 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestHalfLifeNatives_HudTextPicksChannelsLikeSourceMod(t *testing.T) {
	s := loadServer(t, `
Handle g_Sync;
public void Show(int client)
{
	SetHudTextParams(-1.0, 0.2, 5.0, 255, 255, 255, 255);
	g_Sync = CreateHudSynchronizer();
	int auto1 = ShowHudText(client, -1, "auto %d", 1);
	int auto2 = ShowHudText(client, -1, "auto %d", 2);
	int pinned = ShowHudText(client, 8, "pinned");
	PrintToServer("channels %d %d %d", auto1, auto2, pinned);
	ShowSyncHudText(client, g_Sync, "sync %d", 1);
	ShowSyncHudText(client, g_Sync, "sync %d", 2);
	ClearSyncHud(client, g_Sync);
}
public void Early(int client) { ShowHudText(client, 0, "too early"); }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, _ := s.ConnectClient("Alice", ClientHuman, 0)

	if _, err := s.plugin.InvokeName("Early", int32(client)); err == nil || !strings.Contains(err.Error(), "first requires a call to SetHudTextParams") {
		t.Errorf("Early() = %v, want the parameters error", err)
	}
	if _, err := s.plugin.InvokeName("Show", int32(client)); err != nil {
		t.Fatal(err)
	}

	want := []string{"hud #1: auto 1", "hud #1: auto 2", "hud #1: pinned", "hud #1: sync 1", "hud #1: sync 2", "hud #1: "}
	if got := messages(s); !slices.Equal(got, want) {
		t.Errorf("Messages() = %q, want %q", got, want)
	}
	if got, wantOutput := s.Output(), []string{"channels 0 1 2"}; !slices.Equal(got, wantOutput) {
		t.Errorf("Output() = %q, want %q", got, wantOutput)
	}
	sync := s.clients[client].hudOwner[3]
	if sync == nil || s.clients[client].hudUsed[3] != 6 {
		t.Errorf("channel 3 owner %v last used by message %d, want the synchronizer's, by the sixth", sync, s.clients[client].hudUsed[3])
	}
}

func TestHalfLifeNatives_ClientsInRangePanelsAndDialogs(t *testing.T) {
	s := loadServer(t, `
public void Show(int client)
{
	int clients[MAXPLAYERS];
	int count = GetClientsInRange(view_as<float>({0.0, 0.0, 0.0}), RangeType_Visibility, clients, sizeof(clients));
	PrintToServer("%d %d %d", count, clients[0], clients[1]);
	ShowVGUIPanel(client, "info", null, false);
	KeyValues kv = new KeyValues("dialog", "title", "Hello");
	CreateDialog(client, kv, DialogType_Msg);
	delete kv;
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, _ := s.ConnectClient("Alice", ClientHuman, 0)
	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}

	if _, err := s.plugin.InvokeName("Show", int32(client)); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"2 1 2"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, want := s.Calls(), []string{`ShowVGUIPanel(1, "info", false)`, `CreateDialog(1, 0, "Hello")`}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestHalfLifeNatives_DescribeTheGameTheServerRuns(t *testing.T) {
	cases := []struct{ game, want string }{
		{"tf", "17 35 tf Team Fortress 0.015000"},
		{"cstrike", "13 34 cstrike Counter-Strike: Source 0.015000"},
		{"csgo", "12 80 csgo Counter-Strike: Global Offensive 0.015625"},
		{"left4dead2", "7 50 left4dead2 Left 4 Dead 2 0.033333"},
		{"insurgency", "21 0 insurgency Insurgency 0.015625"},
	}
	for _, c := range cases {
		s := loadServer(t, `
public void OnPluginStart()
{
	char folder[32], description[64];
	GetGameFolderName(folder, sizeof(folder));
	GetGameDescription(description, sizeof(description));
	PrintToServer("%d %d %s %s %f", GetEngineVersion(), GuessSDKVersion(), folder, description, GetTickInterval());
}
`, WithGame(c.game))

		if err := s.Start(); err != nil {
			t.Fatal(err)
		}

		if got := s.Output(); len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: Output() = %q, want %q", c.game, got, c.want)
		}
	}
}
