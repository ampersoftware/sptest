package sourcemod

import (
	"slices"
	"testing"
)

func TestCommandNatives_RegisterCommandsByLowerCasedName(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	RegAdminCmd("sm_Reload", OnReload, ADMFLAG_CONFIG, "Reloads the config.");
	RegConsoleCmd("sm_join", OnReload);
}
Action OnReload(int client, int args) { return Plugin_Handled; }
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	reload, join := s.commands["sm_reload"], s.commands["sm_join"]
	if reload == nil || reload.name != "sm_Reload" || reload.description != "Reloads the config." || reload.adminFlags == 0 {
		t.Errorf("sm_reload = %+v", reload)
	}
	if join == nil || join.adminFlags != 0 || s.plugin.FuncName(join.callback) != "OnReload" {
		t.Errorf("sm_join = %+v", join)
	}
}

func TestCommandNatives_AddCommandListenerRecordsListenersPerCommand(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	AddCommandListener(OnJoinTeam, "JoinTeam");
	AddCommandListener(OnAny);
}
Action OnJoinTeam(int client, const char[] command, int argc) { return Plugin_Continue; }
Action OnAny(int client, const char[] command, int argc) { return Plugin_Continue; }
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got := s.listeners["jointeam"]; len(got) != 1 || s.plugin.FuncName(got[0]) != "OnJoinTeam" {
		t.Errorf("jointeam listeners = %v", got)
	}
	if got := s.listeners[""]; len(got) != 1 {
		t.Errorf("listeners for every command = %v, want one", got)
	}
}

func TestCommandNatives_RunCommandPassesArgumentsToTheCommand(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { RegConsoleCmd("sm_echo", OnEcho); }
public Action OnEcho(int client, int args)
{
	char name[32], first[32], all[64];
	GetCmdArg(0, name, sizeof(name));
	GetCmdArg(1, first, sizeof(first));
	GetCmdArgString(all, sizeof(all));
	ReplyToCommand(client, "%s %d %s|%s", name, args, first, all);
	return Plugin_Handled;
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConnectClient("Alice", ClientHuman, 0); err != nil {
		t.Fatal(err)
	}

	if err := s.RunCommand(0, `sm_echo "two words" three`); err != nil {
		t.Fatal(err)
	}
	if err := s.RunCommand(1, "sm_echo one"); err != nil {
		t.Fatal(err)
	}

	want := []string{"sm_echo 2 two words|two words three", "[console #1] sm_echo 1 one|one"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCommandNatives_ListenersRunFirstAndCanBlockTheCommand(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	AddCommandListener(OnJoinTeam, "jointeam");
	AddCommandListener(OnAny);
}
public Action OnJoinTeam(int client, const char[] command, int argc)
{
	char team[16];
	GetCmdArg(1, team, sizeof(team));
	PrintToServer("%s %N %s %d", command, client, team, argc);
	return StrEqual(team, "blue") ? Plugin_Handled : Plugin_Continue;
}
public Action OnAny(int client, const char[] command, int argc)
{
	PrintToServer("any %s", command);
	return Plugin_Continue;
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConnectClient("Alice", ClientHuman, 0); err != nil {
		t.Fatal(err)
	}

	for _, line := range []string{"jointeam red", "jointeam blue"} {
		if err := s.RunCommand(1, line); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{"jointeam Alice red 1", "any jointeam", "jointeam Alice blue 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCommandNatives_AdminCommandsAreRefusedToClients(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { RegAdminCmd("sm_reload", OnReload, ADMFLAG_CONFIG); }
public Action OnReload(int client, int args) { ReplyToCommand(client, "reloaded"); return Plugin_Handled; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConnectClient("Alice", ClientHuman, 0); err != nil {
		t.Fatal(err)
	}

	if err := s.RunCommand(1, "sm_reload"); err != nil {
		t.Fatal(err)
	}
	if err := s.RunCommand(0, "sm_reload"); err != nil {
		t.Fatal(err)
	}

	want := []string{"[console #1] [SM] You do not have access to this command.", "reloaded"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCommandNatives_ServerCommandRunsOnTheNextFrame(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	RegServerCmd("sm_ping", OnPing);
	ServerCommand("sm_ping %d; sm_ping 2", 1);
	PrintToServer("queued");
}
public Action OnPing(int args) { PrintToServer("ping %d", GetCmdArgInt(1)); return Plugin_Handled; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.RunFrames(1); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"queued", "ping 1", "ping 2"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCommandNatives_FakeClientCommandRunsAndClientCommandIsRecorded(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { AddCommandListener(OnAutoTeam, "autoteam"); }
public void OnClientPutInServer(int client)
{
	FakeClientCommand(client, "autoteam");
	ClientCommand(client, "say %s", "hi");
}
public Action OnAutoTeam(int client, const char[] command, int argc) { PrintToServer("autoteam %d", client); return Plugin_Handled; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"autoteam 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, want := s.Calls(), []string{`ClientCommand(1, "say hi")`}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestCommandNatives_ReplyToChatWhenTheReplySourceIsChat(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { RegConsoleCmd("sm_hi", OnHi); }
public Action OnHi(int client, int args)
{
	ReplySource previous = SetCmdReplySource(SM_REPLY_TO_CHAT);
	ReplyToCommand(client, "hi %d", previous);
	return Plugin_Handled;
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConnectClient("Alice", ClientHuman, 0); err != nil {
		t.Fatal(err)
	}

	if err := s.RunCommand(1, "sm_hi"); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"[chat #1] hi 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCommandNatives_RemoveCommandListenerStopsIt(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	AddCommandListener(OnSay, "say");
	RemoveCommandListener(OnSay, "say");
}
public Action OnSay(int client, const char[] command, int argc) { PrintToServer("say"); return Plugin_Continue; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.RunCommand(0, "say hi"); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{`Unknown command "say"`}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
