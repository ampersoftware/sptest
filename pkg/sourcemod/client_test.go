package sourcemod

import "testing"

func TestClient_RendersAuthIDsForHumans(t *testing.T) {
	loadServer(t, ``)

	cl := newClient(1, 2, "Alice", ClientHuman, 8307981, 1, 0)

	for authType, want := range map[int32]string{
		authIDEngine:    "[U:1:8307981]",
		authIDSteam2:    "STEAM_1:1:4153990",
		authIDSteam3:    "[U:1:8307981]",
		authIDSteamID64: "76561197968573709",
	} {
		if got, ok := cl.authID(authType); !ok || got != want {
			t.Errorf("authID(%d) = %q, %v, want %q", authType, got, ok, want)
		}
	}
}

func TestClient_FakeClientsOnlyHaveTheEngineAuthIDBOT(t *testing.T) {
	loadServer(t, ``)

	cl := newClient(1, 2, "Bot", ClientBot, 0, 1, 0)

	if got, ok := cl.authID(authIDEngine); !ok || got != "BOT" {
		t.Errorf("authID(engine) = %q, %v, want BOT", got, ok)
	}
	if _, ok := cl.authID(authIDSteam2); ok {
		t.Error("authID(steam2) succeeded for a bot")
	}
	if !cl.fake() {
		t.Error("fake() = false for a bot")
	}
}

func TestClient_SlotOfFindsTheSlotAWeaponIsEquippedIn(t *testing.T) {
	loadServer(t, ``)

	cl := newClient(1, 2, "Alice", ClientHuman, 1, 1, 0)
	cl.weapons[2] = 70

	if got := cl.slotOf(70); got != 2 {
		t.Errorf("slotOf(70) = %d, want 2", got)
	}
	if got := cl.slotOf(71); got != -1 {
		t.Errorf("slotOf(71) = %d, want -1", got)
	}
}

func TestClient_HasAccessNeedsEveryFlagUnlessItHasRoot(t *testing.T) {
	loadServer(t, ``)

	cl := newClient(1, 2, "Alice", ClientHuman, 0, 1, 0)
	cl.flags = 1<<3 | 1<<4 // ADMFLAG_BAN | ADMFLAG_UNBAN

	for flags, want := range map[int32]bool{0: true, 1 << 3: true, 1<<3 | 1<<4: true, 1<<3 | 1<<5: false, 1 << 14: false} {
		if got := cl.hasAccess(flags); got != want {
			t.Errorf("hasAccess(%b) = %t, want %t", flags, got, want)
		}
	}
	cl.flags = adminRoot
	if !cl.hasAccess(1 << 5) {
		t.Error("hasAccess() = false for root, want true")
	}
}
