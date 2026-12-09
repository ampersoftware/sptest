package sourcemod

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCoreNatives_CompareAndSearchStrings(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char copy[4];
	int copied = strcopy(copy, sizeof(copy), "engineer");
	PrintToServer("%d %d %d %d %d %d %s %d %d",
		strcmp("a", "b") < 0, strcmp("ABC", "abc", false), strncmp("abcd", "abxx", 2),
		StrContains("Hello World", "world"), StrContains("Hello World", "world", false),
		strlen("four"), copy, copied, StringToInt("42abc"));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 0 0 -1 6 4 eng 3 42"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCoreNatives_BuildPathResolvesAgainstTheGameRoot(t *testing.T) {
	root := t.TempDir()
	s := loadServer(t, `
public void OnPluginStart()
{
	char path[PLATFORM_MAX_PATH];
	BuildPath(Path_SM, path, sizeof(path), "configs/%s.cfg", "plugin");
	PrintToServer("%s", path);
}
`, WithGameRoot(root))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := filepath.ToSlash(filepath.Join(root, "configs", "plugin.cfg"))
	if got := s.Output(); len(got) != 1 || got[0] != want {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCoreNatives_RandomNumbersStayInRangeAndFollowTheSeed(t *testing.T) {
	source := `
public void OnPluginStart()
{
	for (int i = 0; i < 20; i++)
	{
		int n = GetRandomInt(3, 5);
		float f = GetRandomFloat(1.0, 2.0);
		if (n < 3 || n > 5 || f < 1.0 || f > 2.0) PrintToServer("out of range");
		PrintToServer("%d", n);
	}
}
`
	first := loadServer(t, source, WithSeed(7))
	second := loadServer(t, source, WithSeed(7))

	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	if err := second.Start(); err != nil {
		t.Fatal(err)
	}

	if slices.Contains(first.Output(), "out of range") {
		t.Errorf("Output() = %q, want every number in range", first.Output())
	}
	if !slices.Equal(first.Output(), second.Output()) {
		t.Errorf("same seed gave %q and %q", first.Output(), second.Output())
	}
}

func TestCoreNatives_LoggingAndTimeGoToTheOutput(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	LogMessage("hello %d", 1);
	LogError("bad %s", "thing");
	PrintToServer("%.2f", GetGameTime());
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"L hello 1", "L [ERROR] bad thing", "0.00"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCoreNatives_DeleteIgnoresNullAndRejectsClosedHandles(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ArrayList list = null;
	delete list;
	list = new ArrayList();
	ArrayList same = list;
	delete list;
	PrintToServer("deleted");
	delete same;
}
`)

	err := s.Start()

	if err == nil || !strings.Contains(err.Error(), "invalid handle") {
		t.Errorf("Start() = %v, want the second close to fail", err)
	}
	if got, want := s.Output(), []string{"deleted"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCoreNatives_VFormatFormatsTheCallersVariadicArguments(t *testing.T) {
	s := loadServer(t, `
void Log(const char[] format, any ...)
{
	char buffer[64];
	VFormat(buffer, sizeof(buffer), format, 2);
	PrintToServer("%s", buffer);
}
public void OnPluginStart() { Log("%s=%d", "answer", 42); }
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"answer=42"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCoreNatives_SetRandomSeedReseedsTheGenerator(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	SetRandomSeed(5);
	int first = GetRandomInt(0, 1000000);
	SetRandomSeed(5);
	PrintToServer("%d", first == GetRandomInt(0, 1000000));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if got := s.Seed(); got != 5 {
		t.Errorf("Seed() = %d, want 5", got)
	}
}

func TestCoreNatives_LibraryExistsFindsAddedLibrariesCaseSensitively(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	PrintToServer("%d %d %d", LibraryExists("tf2attributes"), LibraryExists("TF2Attributes"), LibraryExists("steamworks"));
}
`)
	s.AddLibrary("tf2attributes")

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 0 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCoreNatives_ThrowErrorRaisesAFormattedScriptError(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { ThrowError("bad entity %d", 7); }
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "bad entity 7") {
		t.Errorf("Start() = %v, want the error ThrowError raised", err)
	}
}

func TestCoreNatives_RecogniseNullStringAndNullVector(t *testing.T) {
	s := loadServer(t, `
void Check(const char[] text = NULL_STRING, const float vec[3] = NULL_VECTOR)
{
	PrintToServer("%d %d", IsNullString(text), IsNullVector(vec));
}

public void OnPluginStart()
{
	Check();
	float origin[3];
	Check("", origin);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 1", "0 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCoreNatives_URandomNumbersAreInRangeAndRepeatableBySeed(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	int seeds[2] = {7, 9};
	SetURandomSeed(seeds, 2);
	int first = GetURandomInt();
	float f = GetURandomFloat();
	SetURandomSeed(seeds, 2);
	PrintToServer("%d %d %d", first >= 0, f >= 0.0 && f < 1.0, first == GetURandomInt());
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 1 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestCoreNatives_ClonedHandlesOutliveTheOriginal(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ArrayList list = new ArrayList();
	list.Push(5);
	ArrayList copy = view_as<ArrayList>(CloneHandle(list));
	delete list;
	PrintToServer("%d %d %d", IsValidHandle(list), IsValidHandle(copy), copy.Get(0));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"0 1 5"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
