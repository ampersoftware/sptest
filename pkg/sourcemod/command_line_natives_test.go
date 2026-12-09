package sourcemod

import (
	"slices"
	"testing"
)

func TestCommandLineNatives_ReadParametersFromTheServerCommandLine(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char line[128], game[16], missing[16], flag[16];
	GetCommandLine(line, sizeof(line));
	GetCommandLineParam("-GAME", game, sizeof(game));
	GetCommandLineParam("-nope", missing, sizeof(missing), "fallback");
	GetCommandLineParam("-insecure", flag, sizeof(flag), "unused");
	PrintToServer("%s|%s|%s|%s|", line, game, missing, flag);
	PrintToServer("%d %d %.1f %.1f", GetCommandLineParamInt("+maxplayers"), GetCommandLineParamInt("-nope", 7),
		GetCommandLineParamFloat("+sv_rate"), GetCommandLineParamFloat("-nope", 1.5));
	PrintToServer("%d %d", FindCommandLineParam("-insecure"), FindCommandLineParam("-nope"));
}
`, WithCommandLine(`srcds -game tf -insecure +maxplayers 32 +sv_rate 2.5`))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"srcds -game tf -insecure +maxplayers 32 +sv_rate 2.5|tf|fallback||", "32 7 2.5 1.5", "1 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
