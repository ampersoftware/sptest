package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestPluginNatives_IteratorsFindOnlyThePluginItself(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	PluginIterator it = new PluginIterator();
	int found;
	while (it.Next())
	{
		found += it.Plugin == GetMyHandle() ? 1 : 100;
	}
	delete it;

	Handle old = GetPluginIterator();
	int read;
	while (MorePlugins(old))
	{
		read += ReadPlugin(old) == GetMyHandle() ? 1 : 100;
	}
	delete old;
	PrintToServer("%d %d %d %d", found, read, FindPluginByNumber(1) == GetMyHandle(), FindPluginByNumber(2));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 1 1 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestPluginNatives_DescribeThePluginFromItsFileAndMyinfo(t *testing.T) {
	s := loadServer(t, `
public Plugin myinfo =
{
	name = "Tool",
	author = "someone",
	description = "does things",
	version = "1.2.3",
	url = ""
};

public void OnPluginStart()
{
	char file[64], name[32], author[32], description[32], version[16], url[16];
	GetPluginFilename(INVALID_HANDLE, file, sizeof(file));
	GetPluginInfo(INVALID_HANDLE, PlInfo_Name, name, sizeof(name));
	GetPluginInfo(GetMyHandle(), PlInfo_Author, author, sizeof(author));
	GetPluginInfo(INVALID_HANDLE, PlInfo_Description, description, sizeof(description));
	GetPluginInfo(INVALID_HANDLE, PlInfo_Version, version, sizeof(version));
	bool hasURL = GetPluginInfo(INVALID_HANDLE, PlInfo_URL, url, sizeof(url));
	PrintToServer("%s|%s|%s|%s|%s|%d", file, name, author, description, version, hasURL);
	PrintToServer("%d %d", GetPluginStatus(INVALID_HANDLE) == Plugin_Running, IsPluginDebugging(INVALID_HANDLE));
}
`, WithPluginFile("custom/tool.smx"))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"custom/tool.smx|Tool|someone|does things|1.2.3|0", "1 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestPluginNatives_RejectHandlesThatAreNotPlugins(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	GetPluginStatus(new ArrayList());
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "is not a plugin") {
		t.Errorf("Start() = %v, want the not-a-plugin error", err)
	}
}

func TestPluginNatives_FeatureStatusFollowsWhatTheServerImplements(t *testing.T) {
	s := loadServer(t, `
native void Unbound_Native();

public void NeverCalled()
{
	Unbound_Native();
}

public void OnPluginStart()
{
	PrintToServer("%d %d %d %d %d %d", CanTestFeatures(),
		GetFeatureStatus(FeatureType_Native, "CreateTimer") == FeatureStatus_Available,
		GetFeatureStatus(FeatureType_Native, "Unbound_Native") == FeatureStatus_Unavailable,
		GetFeatureStatus(FeatureType_Native, "Never_Heard_Of") == FeatureStatus_Unknown,
		GetFeatureStatus(FeatureType_Capability, "SDKHook_LogicalEntSupport") == FeatureStatus_Available,
		GetExtensionFileStatus("sdktools.ext") == 1 && GetExtensionFileStatus("unknown.ext") == -2);
	RequireFeature(FeatureType_Native, "CreateTimer");
	RequireFeature(FeatureType_Native, "Unbound_Native", "missing %s", "it");
}
`)

	err := s.Start()

	if got, want := s.Output(), []string{"1 1 1 1 1 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if message, failed := s.FailState(); !failed || message != "missing it" || err == nil {
		t.Errorf("FailState() = %q, %v and Start() = %v; want the plugin failed with its message", message, failed, err)
	}
}

func TestPluginNatives_FrameIteratorWalksTheCallStack(t *testing.T) {
	s := loadServer(t, `
void Inner()
{
	FrameIterator frames = new FrameIterator();
	char name[32];
	do
	{
		frames.GetFunctionName(name, sizeof(name));
		PrintToServer("%s %d", name, frames.LineNumber);
	}
	while (frames.Next());
	frames.Reset();
	frames.GetFunctionName(name, sizeof(name));
	char path[PLATFORM_MAX_PATH];
	frames.GetFilePath(path, sizeof(path));
	PrintToServer("%s %d", name, StrContains(path, "plugin.sp") != -1);
	delete frames;
}

public void OnPluginStart()
{
	Inner();
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"Inner 5", "OnPluginStart 23", "Inner 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestPluginNatives_LogStackTraceLogsTheMessageAndTheCallers(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	LogStackTrace("value is %d", 5);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	output := s.Output()
	if len(output) != 5 || output[0] != "L [ERROR] [SM] Stack trace requested: value is 5" ||
		!strings.HasPrefix(output[4], "L [ERROR] [SM]   [1] Line 5, ") || !strings.HasSuffix(output[4], "::OnPluginStart") {
		t.Errorf("Output() = %q, want the message, the plugin and the stack", output)
	}
}

func TestPluginNatives_ReadMapListReturnsTheMapCycleUntilItChanges(t *testing.T) {
	s := loadServer(t, `
int g_Serial = -1;
ArrayList g_Maps;

public void Read()
{
	Handle result = ReadMapList(g_Maps, g_Serial, "default", 0);
	if (g_Maps == null)
	{
		g_Maps = view_as<ArrayList>(result);
	}
	char last[64];
	g_Maps.GetString(g_Maps.Length - 1, last, sizeof(last));
	PrintToServer("%d %d %d %s", result != null, g_Serial, g_Maps.Length, last);
}
`, WithMapCycle("cp_badlands", "pl_upward"))
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if _, err := s.Plugin().InvokeName("Read"); err != nil {
			t.Fatal(err)
		}
	}
	s.SetMapCycle([]string{"koth_viaduct"})
	if _, err := s.Plugin().InvokeName("Read"); err != nil {
		t.Fatal(err)
	}

	want := []string{"1 1 2 pl_upward", "0 1 2 pl_upward", "1 2 3 koth_viaduct"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestPluginNatives_ReadMapListFailsWithoutAMapCycle(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	int serial = 3;
	Handle maps = ReadMapList(_, serial);
	SetMapListCompatBind("old", "old.txt");
	PrintToServer("%d %d", maps == null, serial);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 -1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestPluginNatives_ExtensionFileStatusFindsOnlyTheGamesOwnExtension(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	PrintToServer("%d %d %d", GetExtensionFileStatus("game.tf2.ext"), GetExtensionFileStatus("game.cstrike.ext"),
		GetExtensionFileStatus("sdktools.ext"));
}
`, WithGame("csgo"))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"-2 1 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
