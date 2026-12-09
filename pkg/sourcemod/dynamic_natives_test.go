package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestDynamicNatives_CreatedNativesReadAndWriteTheCallersParameters(t *testing.T) {
	s := loadServer(t, `
native int Tool_Work(int value, int &total, const char[] name, int values[2], char[] out, int outLen, Function fn);

public void Callback() {}

public any Native_Work(Handle plugin, int numParams)
{
	int length;
	GetNativeStringLength(3, length);
	char name[16];
	int bytes;
	GetNativeString(3, name, sizeof(name), bytes);
	int values[2];
	GetNativeArray(4, values, 2);
	values[0] += 10;
	SetNativeArray(4, values, 2);
	SetNativeCellRef(2, GetNativeCellRef(2) + GetNativeCell(1));
	SetNativeString(5, "written", GetNativeCell(6));
	PrintToServer("%d %d %s %d %d %d", plugin == GetMyHandle(), numParams, name, length, bytes, GetNativeFunction(7) == Callback);
	return values[1] * 2;
}

public APLRes AskPluginLoad2(Handle myself, bool late, char[] error, int err_max)
{
	CreateNative("Tool_Work", Native_Work);
	return APLRes_Success;
}

public void OnPluginStart()
{
	int total = 5;
	int values[2] = {1, 2};
	char out[16];
	int result = Tool_Work(3, total, "scout", values, out, sizeof(out), Callback);
	PrintToServer("%d %d %d %s %d", result, total, values[0], out, GetFeatureStatus(FeatureType_Native, "Tool_Work") == FeatureStatus_Available);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"1 7 scout 5 5 1", "4 8 11 written 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestDynamicNatives_ThrowNativeErrorFailsTheNativeCall(t *testing.T) {
	s := loadServer(t, `
native void Tool_Fail(int code);

public any Native_Fail(Handle plugin, int numParams)
{
	return ThrowNativeError(SP_ERROR_NATIVE, "bad code %d", GetNativeCell(1));
}

public void OnPluginStart()
{
	CreateNative("Tool_Fail", Native_Fail);
	Tool_Fail(7);
	PrintToServer("not reached");
}
`)

	err := s.Start()

	if err == nil || !strings.Contains(err.Error(), "Tool_Fail: bad code 7") {
		t.Errorf("Start() = %v, want the native's error", err)
	}
	if len(s.Output()) != 0 {
		t.Errorf("Output() = %q, want the caller to stop at the failed native", s.Output())
	}
}

func TestDynamicNatives_GetNativeOutsideANativeRaisesAnError(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	GetNativeCell(1);
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "not called from inside a native function") {
		t.Errorf("Start() = %v, want the outside-a-native error", err)
	}
}

func TestDynamicNatives_GetNativeRejectsParameterNumbersPastTheArguments(t *testing.T) {
	s := loadServer(t, `
native void Tool_One(int value);

public any Native_One(Handle plugin, int numParams)
{
	return GetNativeCell(2);
}

public void OnPluginStart()
{
	CreateNative("Tool_One", Native_One);
	Tool_One(1);
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "invalid parameter number: 2") {
		t.Errorf("Start() = %v, want the parameter number error", err)
	}
}

func TestDynamicNatives_FormatNativeStringFormatsTheNativesParameters(t *testing.T) {
	s := loadServer(t, `
native void Tool_Print(char[] out, int maxlen, const char[] format, any ...);
native void Tool_Nulls(const char[] text, const float vec[3]);

public any Native_Print(Handle plugin, int numParams)
{
	int written;
	FormatNativeString(1, 3, 4, GetNativeCell(2), written);
	char local[32];
	FormatNativeString(0, 0, 5, sizeof(local), _, local, "local %d");
	PrintToServer("%d %s", written, local);
	return 0;
}

public any Native_Nulls(Handle plugin, int numParams)
{
	PrintToServer("%d %d", IsNativeParamNullString(1), IsNativeParamNullVector(2));
	return 0;
}

public void OnPluginStart()
{
	CreateNative("Tool_Print", Native_Print);
	CreateNative("Tool_Nulls", Native_Nulls);
	char out[32];
	Tool_Print(out, sizeof(out), "%s has %d", "scout", 125);
	PrintToServer(out);
	Tool_Nulls(NULL_STRING, NULL_VECTOR);
	float vec[3];
	Tool_Nulls("", vec);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"13 local 125", "scout has 125", "1 1", "0 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
