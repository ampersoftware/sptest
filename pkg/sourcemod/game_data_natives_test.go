package sourcemod

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGameDataNatives_SetUpCallsAndHooksFromGamedata(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "gamedata"), 0o755); err != nil {
		t.Fatal(err)
	}
	gamedata := `
"Games"
{
	"tf"
	{
		"Offsets" { "CTFGameRules::HandleSwitchTeams" { "linux" "170" } }
		"Signatures" { "CTFPlayer::DropAmmoPack" { "linux" "@sym" } }
		"Functions"
		{
			"CTFGameRules::HandleSwitchTeams" { "offset" "CTFGameRules::HandleSwitchTeams" }
			"CTFPlayer::DropAmmoPack" { "signature" "CTFPlayer::DropAmmoPack" }
		}
	}
}`
	if err := os.WriteFile(filepath.Join(root, "gamedata", "test.txt"), []byte(gamedata), 0o644); err != nil {
		t.Fatal(err)
	}
	s := loadServer(t, `
#include <sdktools>
#include <dhooks>
public void OnPluginStart()
{
	GameData conf = new GameData("test");
	StartPrepSDKCall(SDKCall_Player);
	bool found = PrepSDKCall_SetFromConf(conf, SDKConf_Signature, "CTFPlayer::DropAmmoPack");
	PrepSDKCall_AddParameter(SDKType_PlainOldData, SDKPass_Plain);
	Handle call = EndPrepSDKCall();
	StartPrepSDKCall(SDKCall_Player);
	bool missing = PrepSDKCall_SetFromConf(conf, SDKConf_Signature, "Missing");
	Handle missingCall = EndPrepSDKCall();

	DynamicDetour detour = DynamicDetour.FromConf(conf, "CTFPlayer::DropAmmoPack");
	DynamicHook hook = DynamicHook.FromConf(conf, "CTFGameRules::HandleSwitchTeams");
	DynamicDetour missingDetour = DynamicDetour.FromConf(conf, "CTFGameRules::HandleSwitchTeams");
	detour.Enable(Hook_Pre, OnDetour);
	hook.HookGamerules(Hook_Post, OnDetour);

	PrintToServer("%d %d %d %d %d %d %d %d", found, call != null, missing, missingCall == null,
		detour != null, hook != null, missingDetour == null, conf.GetOffset("CTFGameRules::HandleSwitchTeams"));
}
MRESReturn OnDetour(Address pThis) { return MRES_Ignored; }
`, WithGameRoot(root))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 1 0 1 1 1 1 170"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestGameDataNatives_GameDataThrowsForAMissingFile(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { new GameData("missing"); }
`, WithGameRoot(t.TempDir()))

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), `unable to open gamedata file "missing"`) {
		t.Errorf("Start() = %v, want the missing gamedata error", err)
	}
}

func TestGameDataNatives_SDKCallIsRecordedWithItsArguments(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "gamedata"), 0o755); err != nil {
		t.Fatal(err)
	}
	gamedata := `"Games" { "tf" { "Signatures" { "CTFBot::BecomeEngiBot" { "linux" "@sym" } } } }`
	if err := os.WriteFile(filepath.Join(root, "gamedata", "test.txt"), []byte(gamedata), 0o644); err != nil {
		t.Fatal(err)
	}
	s := loadServer(t, `
#include <sdktools>
public void OnPluginStart()
{
	StartPrepSDKCall(SDKCall_Player);
	PrepSDKCall_SetFromConf(new GameData("test"), SDKConf_Signature, "CTFBot::BecomeEngiBot");
	PrepSDKCall_AddParameter(SDKType_String, SDKPass_Pointer);
	PrepSDKCall_AddParameter(SDKType_Float, SDKPass_Plain);
	PrepSDKCall_AddParameter(SDKType_Vector, SDKPass_ByRef);
	PrepSDKCall_SetReturnInfo(SDKType_CBaseEntity, SDKPass_Pointer);
	Handle call = EndPrepSDKCall();
	float origin[3] = {1.0, 2.0, 3.0};
	PrintToServer("%d", SDKCall(call, 4, "engineer", 0.5, origin));
}
`, WithGameRoot(root))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"-1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got, want := s.Calls(), []string{`SDKCall("CTFBot::BecomeEngiBot", 4, "engineer", 0.5, {1, 2, 3})`}; !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestGameDataNatives_ReadKeysAddressesAndSignatures(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "gamedata"), 0o755); err != nil {
		t.Fatal(err)
	}
	gamedata := `
"Games"
{
	"tf"
	{
		"Keys" { "Mode" "mvm" }
		"Signatures" { "Sig" { "linux" "@sym" } }
		"Addresses" { "Rules" { "signature" "Sig" "read" "4" } }
	}
}`
	if err := os.WriteFile(filepath.Join(root, "gamedata", "test.txt"), []byte(gamedata), 0o644); err != nil {
		t.Fatal(err)
	}
	s := loadServer(t, `
public void OnPluginStart()
{
	GameData conf = new GameData("test");
	char mode[8], missing[8] = "kept";
	bool found = conf.GetKeyValue("Mode", mode, sizeof(mode));
	bool notFound = GameConfGetKeyValue(conf, "Missing", missing, sizeof(missing));
	Address rules = conf.GetAddress("Rules");
	PrintToServer("%d %s %d %s", found, mode, notFound, missing);
	PrintToServer("%d %d %d", LoadFromAddress(rules + view_as<Address>(8), NumberType_Int32),
		GameConfGetAddress(conf, "Missing") == Address_Null, conf.GetMemSig("Missing") == Address_Null);
	PrintToServer("%x %x", rules, conf.GetMemSig("Sig"));
}
`, WithGameRoot(root))
	s.StoreMemory(s.GameDataAddress("Rules")+8, 77, 4)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"1 mvm 0 kept", "77 1 1", fmt.Sprintf("%x %x", s.GameDataAddress("Rules"), s.GameDataSignature("Sig"))}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
