package sourcemod

import "testing"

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
