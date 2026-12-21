package sourcemod

import (
	"slices"
	"strings"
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

	if got, want := s.Output(), []string{"sm_echo 2 two words|two words three"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, want := messages(s), []string{"console #1: sm_echo 1 one|one"}; !slices.Equal(got, want) {
		t.Errorf("Messages() = %q, want %q", got, want)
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

	if got, want := messages(s), []string{"console #1: [SM] You do not have access to this command."}; !slices.Equal(got, want) {
		t.Errorf("Messages() = %q, want %q", got, want)
	}
	if got, want := s.Output(), []string{"reloaded"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCommandNatives_AdminCommandsRunForClientsWithTheirFlags(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { RegAdminCmd("sm_reload", OnReload, ADMFLAG_CONFIG); }
public Action OnReload(int client, int args) { ReplyToCommand(client, "reloaded"); return Plugin_Handled; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Config", "Root", "Kick"} {
		if _, err := s.ConnectClient(name, ClientHuman, 0); err != nil {
			t.Fatal(err)
		}
	}
	for client, flags := range map[int]int{1: 1 << 8, 2: 1 << 14, 3: 1 << 2} {
		if err := s.SetClientFlags(client, flags); err != nil {
			t.Fatal(err)
		}
	}

	for client := 1; client <= 3; client++ {
		if err := s.RunCommand(client, "sm_reload"); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{"console #1: reloaded", "console #2: reloaded", "console #3: [SM] You do not have access to this command."}
	if got := messages(s); !slices.Equal(got, want) {
		t.Errorf("Messages() = %q, want %q", got, want)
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

	if got, want := messages(s), []string{"chat #1: hi 0"}; !slices.Equal(got, want) {
		t.Errorf("Messages() = %q, want %q", got, want)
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

func TestCommandNatives_ChatTriggersRunCommandsAndSilentOnesHideTheMessage(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	RegConsoleCmd("sm_hello", Command_Hello);
}
public Action Command_Hello(int client, int args)
{
	char arg[16];
	GetCmdArg(1, arg, sizeof(arg));
	ReplyToCommand(client, "hello %s %d", arg, IsChatTrigger());
	return Plugin_Handled;
}
public Action OnClientSayCommand(int client, const char[] command, const char[] sArgs)
{
	PrintToServer("say %s [%s] %d", command, sArgs, IsChatTrigger());
	return StrEqual(sArgs, "blocked") ? Plugin_Handled : Plugin_Continue;
}
public void OnClientSayCommand_Post(int client, const char[] command, const char[] sArgs)
{
	PrintToServer("post [%s] %d", sArgs, IsChatTrigger());
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	client, _ := s.ConnectClient("Alice", ClientHuman, 0)

	for _, line := range []string{`say "!hello world"`, `say_team /hello`, `say "hi there"`, `say blocked`, `say !unknown`} {
		if err := s.RunCommand(client, line); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{
		"say say [!hello world] 1", "post [!hello world] 0",
		"say say_team [/hello] 1",
		"say say [hi there] 0", "post [hi there] 0",
		"say say [blocked] 0",
		"say say [!unknown] 0", "post [!unknown] 0",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, wantOutput := messages(s), []string{"chat #1: hello world 1", "chat #1: hello  1"}; !slices.Equal(got, wantOutput) {
		t.Errorf("Messages() = %q, want %q", got, wantOutput)
	}
}

func TestCommandNatives_CommandFlagsAndIterators(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	RegConsoleCmd("sm_b", Command_Any, "Second.", FCVAR_CHEAT);
	RegAdminCmd("sm_a", Command_Any, ADMFLAG_KICK, "First.");
	CreateConVar("sm_c", "1", "A convar.", FCVAR_NOTIFY);
	PrintToServer("flags %d %d %d", GetCommandFlags("sm_b") == FCVAR_CHEAT, GetCommandFlags("SM_C") == FCVAR_NOTIFY, GetCommandFlags("missing"));
	bool set = SetCommandFlags("sm_a", FCVAR_PROTECTED);
	PrintToServer("set %d %d %d", set, GetCommandFlags("sm_a") == FCVAR_PROTECTED, SetCommandFlags("missing", 0));

	char name[32], description[32];
	int flags, adminFlags;
	Handle iter = GetCommandIterator();
	while (ReadCommandIterator(iter, name, sizeof(name), adminFlags, description, sizeof(description)))
		PrintToServer("read %s %d %s", name, adminFlags == ADMFLAG_KICK, description);
	delete iter;

	CommandIterator it = new CommandIterator();
	while (it.Next())
	{
		it.GetName(name, sizeof(name));
		it.GetDescription(description, sizeof(description));
		PrintToServer("it %s %s %d %d %d", name, description, it.AdminFlags == ADMFLAG_KICK, it.ConVarFlags == FCVAR_CHEAT, it.Plugin == GetMyHandle());
	}

	bool isCommand;
	Handle search = FindFirstConCommand(name, sizeof(name), isCommand, flags, description, sizeof(description));
	do
	{
		if (StrContains(name, "sm_") == 0)
			PrintToServer("find %s %d %s", name, isCommand, description);
	}
	while (FindNextConCommand(search, name, sizeof(name), isCommand, flags, description, sizeof(description)));
	delete search;
	it.GetName(name, sizeof(name));
}
public Action Command_Any(int client, int args) { return Plugin_Handled; }
`)

	err := s.Start()

	if err == nil || !strings.Contains(err.Error(), "Invalid CommandIterator position") {
		t.Errorf("Start() = %v, want the iterator position error", err)
	}
	want := []string{
		"flags 1 1 -1",
		"set 1 1 0",
		"read sm_a 1 First.", "read sm_b 0 Second.",
		"it sm_a First. 1 0 1", "it sm_b Second. 0 1 1",
		"find sm_a 1 First.", "find sm_b 1 Second.", "find sm_c 0 A convar.",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCommandNatives_ServerCommandExCapturesTheOutput(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	RegServerCmd("sm_echo", Command_Echo);
	ServerCommand("sm_echo queued");
	char output[64], triggers[4];
	ServerCommandEx(output, sizeof(output), "sm_echo %s; sm_echo %s", "one", "two");
	PrintToServer("captured [%s]", output);
	GetPublicChatTriggers(triggers, sizeof(triggers));
	PrintToServer("%s", triggers);
	GetSilentChatTriggers(triggers, sizeof(triggers));
	PrintToServer("%s", triggers);
}
public Action Command_Echo(int args)
{
	char arg[16];
	GetCmdArg(1, arg, sizeof(arg));
	PrintToServer("echo %s", arg);
	return Plugin_Handled;
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"echo queued", "echo one", "echo two", "captured [echo one\necho two\n]", "!", "/"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCommandNatives_FakeClientCommandKeyValuesIsRecorded(t *testing.T) {
	s := loadServer(t, `
public void OnClientPutInServer(int client)
{
	KeyValues kv = new KeyValues("MVM_Upgrade");
	FakeClientCommandKeyValues(client, kv);
	delete kv;
}
`)

	if _, err := s.ConnectClient("Bot", ClientBot, 0); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Calls(), []string{`FakeClientCommandKeyValues(1, "MVM_Upgrade")`}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}
