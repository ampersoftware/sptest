package sourcemod

import (
	"fmt"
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

func TestKeyValuesNatives_TypedValuesReadBackLikeValve(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	KeyValues kv = new KeyValues("Root");
	kv.SetFloat("float", 0.25);
	kv.SetColor("color", 1, 2, 3, 4);
	kv.SetVector("vec", view_as<float>({1.5, -2.0, 3.0}));
	kv.SetUInt64("big", {5, 1});
	kv.SetString("text", "7 8");
	int r, g, b, a, big[2];
	float vec[3];
	char text[32];
	kv.GetColor("color", r, g, b, a);
	PrintToServer("color %d %d %d %d type %d num %d", r, g, b, a, kv.GetDataType("color"), kv.GetNum("color", -1));
	kv.GetColor("text", r, g, b, a);
	PrintToServer("text %d %d %d %d", r, g, b, a);
	kv.GetVector("vec", vec);
	PrintToServer("vec %.1f %.1f %.1f", vec[0], vec[1], vec[2]);
	kv.GetUInt64("big", big);
	PrintToServer("big %d %d type %d", big[0], big[1], kv.GetDataType("big"));
	PrintToServer("float type %d", kv.GetDataType("float"));
	kv.GetString("float", text, sizeof(text));
	PrintToServer("float %s type %d", text, kv.GetDataType("float"));
	kv.GetString("color", text, sizeof(text), "none");
	PrintToServer("color %s missing %d", text, kv.GetDataType("missing"));
	delete kv;
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"color 1 2 3 4 type 6 num 0",
		"text 7 8 0 0",
		"vec 1.5 -2.0 3.0",
		"big 5 1 type 7",
		"float type 3",
		"float 0.250000 type 1",
		"color none missing 0",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestKeyValuesNatives_DeleteKeysAndSavePositions(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	KeyValues kv = new KeyValues("Root");
	kv.ImportFromString("\"Root\" { \"Players\" { \"a\" \"1\" \"b\" \"2\" \"c\" \"3\" } }");
	kv.JumpToKey("Players");
	int saved = kv.SavePosition();
	PrintToServer("save %d nodes %d", saved, kv.NodesInStack());
	kv.GoBack();
	int deleted = kv.DeleteKey("b");
	PrintToServer("delete %d %d", deleted, kv.DeleteKey("missing"));
	kv.GotoFirstSubKey(false);
	char name[8];
	PrintToServer("this %d", kv.DeleteThis());
	kv.GetSectionName(name, sizeof(name));
	PrintToServer("at %s", name);
	PrintToServer("this %d", kv.DeleteThis());
	kv.GetSectionName(name, sizeof(name));
	PrintToServer("at %s", name);
	delete kv;
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"save 1 nodes 2", "delete 1 0", "this 1", "at c", "this -1", "at Players"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestKeyValuesNatives_SymbolsFindKeysIgnoringCase(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	KeyValues kv = new KeyValues("Root");
	kv.JumpToKey("Section/Inner", true);
	kv.GoBack();
	int section, inner;
	kv.GetSectionSymbol(section);
	kv.GetNameSymbol("Inner", inner);
	kv.GoBack();
	char name[16];
	PrintToServer("find %d", kv.FindKeyById(section, name, sizeof(name)));
	PrintToServer("name %s", name);
	int fromRoot = kv.JumpToKeySymbol(inner);
	PrintToServer("jump %d %d", fromRoot, kv.JumpToKeySymbol(section));
	PrintToServer("missing %d", kv.JumpToKeySymbol(12345));
	delete kv;
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"find 1", "name Section", "jump 0 1", "missing 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestKeyValuesNatives_ImportCopiesTheSubKeysOfAnotherKeyValues(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	KeyValues from = new KeyValues("From");
	from.SetNum("Inner/num", 5);
	KeyValues to = new KeyValues("To");
	to.Import(from);
	KeyValues legacy = CreateKeyValues("Legacy");
	KvCopySubkeys(from, legacy);
	from.SetNum("Inner/num", 6);
	PrintToServer("%d %d %d", to.GetNum("Inner/num"), KvGetNum(legacy, "Inner/num"), to.GetDataType("Inner/num"));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"5 5 2"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestKeyValuesNatives_ExportToAStringAndAFile(t *testing.T) {
	root := t.TempDir()
	s := loadServer(t, `
public void OnPluginStart()
{
	KeyValues kv = new KeyValues("Root");
	kv.SetNum("num", 3);
	char text[64];
	int written = kv.ExportToString(text, sizeof(text));
	PrintToServer("%d %d", written, kv.ExportLength);
	PrintToServer("%s", text);
	PrintToServer("file %d", kv.ExportToFile("out.cfg"));
	PrintToServer("legacy %d", KeyValuesToFile(kv, "legacy.cfg"));
	KeyValues loaded = new KeyValues("Root");
	int imported = StringToKeyValues(loaded, text);
	PrintToServer("string %d %d", imported, loaded.GetNum("num"));
}
`, WithGameRoot(root))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	text := "\"Root\"\n{\n\t\"num\"\t\t\"3\"\n}\n"
	want := []string{fmt.Sprintf("%d %d", len(text), len(text)), text, "file 1", "legacy 1", "string 1 3"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	for _, name := range []string{"out.cfg", "legacy.cfg"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if got := string(data); got != text {
			t.Errorf("%s = %q, want %q", name, got, text)
		}
	}
}
