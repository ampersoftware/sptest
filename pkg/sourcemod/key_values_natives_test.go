package sourcemod

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestKeyValuesNatives_ImportAFileAndWalkIt(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "configs"), 0o755); err != nil {
		t.Fatal(err)
	}
	config := `"Config" { "Bots" { "Count" "16" "Scale" "1.5" "Names" { "name" "Alpha" "name" "Bravo" } } }`
	if err := os.WriteFile(filepath.Join(root, "configs", "test.cfg"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	s := loadServer(t, `
public void OnPluginStart()
{
	char path[PLATFORM_MAX_PATH], section[32], name[32];
	BuildPath(Path_SM, path, sizeof(path), "configs/test.cfg");
	KeyValues kv = new KeyValues("Config");
	if (!kv.ImportFromFile(path)) SetFailState("import failed");
	kv.JumpToKey("Bots");
	PrintToServer("%d %.1f %d", kv.GetNum("Count"), kv.GetFloat("Scale"), kv.GetNum("Missing", -1));
	kv.JumpToKey("Names");
	kv.GotoFirstSubKey(false);
	do
	{
		kv.GetSectionName(section, sizeof(section));
		kv.GetString(NULL_STRING, name, sizeof(name));
		PrintToServer("%s=%s", section, name);
	} while (kv.GotoNextKey(false));
	kv.Rewind();
	PrintToServer("%d", kv.JumpToKey("Bots"));
	delete kv;
}
`, WithGameRoot(root))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"16 1.5 -1", "name=Alpha", "name=Bravo", "1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestKeyValuesNatives_ImportFromFileFailsForAMissingFile(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	KeyValues kv = new KeyValues("Config");
	PrintToServer("%d", kv.ImportFromFile("missing.cfg"));
}
`, WithGameRoot(t.TempDir()))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestKeyValuesNatives_SetValuesAndCreateKeys(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	KeyValues kv = new KeyValues("Root", "first", "one");
	kv.SetNum("num", 3);
	kv.SetFloat("float", 0.25);
	kv.JumpToKey("New", true);
	kv.SetString("key", "value");
	char first[8], value[8];
	kv.GetString("key", value, sizeof(value));
	kv.Rewind();
	kv.GetString("first", first, sizeof(first));
	PrintToServer("%s %d %.2f %s", first, kv.GetNum("num"), kv.GetFloat("float"), value);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"one 3 0.25 value"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
