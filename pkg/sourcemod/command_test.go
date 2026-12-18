package sourcemod

import "testing"

func TestCommand_HoldsWhatWasRegistered(t *testing.T) {
	loadServer(t, ``)

	cmd := newCommand("sm_test", 3, "Does things.", 8, 256)

	if cmd.name != "sm_test" || cmd.callback != 3 || cmd.description != "Does things." || cmd.adminFlags != 8 || cmd.flags != 256 {
		t.Errorf("newCommand() = %+v", cmd)
	}
}
