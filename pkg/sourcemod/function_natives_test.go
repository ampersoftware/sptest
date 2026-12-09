package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestFunctionNatives_PrivateForwardCallsEveryAddedFunctionWithPushedArguments(t *testing.T) {
	s := loadServer(t, `
public Action First(int value, int &total, const char[] name)
{
	total += value;
	PrintToServer("first %d %s", value, name);
	return Plugin_Continue;
}

public Action Second(int value, int &total, const char[] name)
{
	total *= 2;
	PrintToServer("second %d %s", value, name);
	return Plugin_Handled;
}

public void OnPluginStart()
{
	PrivateForward fwd = new PrivateForward(ET_Event, Param_Cell, Param_CellByRef, Param_String);
	fwd.AddFunction(INVALID_HANDLE, First);
	fwd.AddFunction(GetMyHandle(), Second);
	int total = 1;
	Action result;
	Call_StartForward(fwd);
	Call_PushCell(4);
	Call_PushCellRef(total);
	Call_PushString("scout");
	int error = Call_Finish(result);
	PrintToServer("%d %d %d %d", fwd.FunctionCount, total, result, error);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"first 4 scout", "second 4 scout", "2 10 3 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFunctionNatives_HookForwardStopsAtPluginStop(t *testing.T) {
	s := loadServer(t, `
public Action Stops() { return Plugin_Stop; }
public Action Never() { PrintToServer("never"); return Plugin_Continue; }

public void OnPluginStart()
{
	Handle fwd = CreateForward(ET_Hook);
	AddToForward(fwd, INVALID_HANDLE, Stops);
	AddToForward(fwd, INVALID_HANDLE, Never);
	Action result;
	Call_StartForward(fwd);
	Call_Finish(result);
	PrintToServer("%d", result);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"4"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFunctionNatives_GlobalForwardCallsThePublicOfItsName(t *testing.T) {
	s := loadServer(t, `
public int Plugin_OnThing(int value)
{
	return value + 1;
}

public void OnPluginStart()
{
	GlobalForward fwd = new GlobalForward("Plugin_OnThing", ET_Single, Param_Cell);
	GlobalForward missing = new GlobalForward("Plugin_OnMissing", ET_Single);
	int result;
	Call_StartForward(fwd);
	Call_PushCell(41);
	Call_Finish(result);
	PrintToServer("%d %d %d", result, fwd.FunctionCount, missing.FunctionCount);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"42 1 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFunctionNatives_RemovingFunctionsTakesThemOutOfTheForward(t *testing.T) {
	s := loadServer(t, `
public void Target() {}

public void OnPluginStart()
{
	PrivateForward fwd = new PrivateForward(ET_Ignore);
	fwd.AddFunction(INVALID_HANDLE, Target);
	fwd.AddFunction(INVALID_HANDLE, Target);
	fwd.AddFunction(INVALID_HANDLE, Target);
	bool removed = fwd.RemoveFunction(INVALID_HANDLE, Target);
	int afterOne = fwd.FunctionCount;
	int all = fwd.RemoveAllFunctions(INVALID_HANDLE);
	bool again = RemoveFromForward(fwd, INVALID_HANDLE, Target);
	PrintToServer("%d %d %d %d", removed, afterOne, all, again);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 2 2 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFunctionNatives_CallStartFunctionCopiesBackOnlyWhenAsked(t *testing.T) {
	s := loadServer(t, `
public float Change(int values[2], int copy[2], char[] text, float &f)
{
	values[0] = 9;
	copy[0] = 9;
	text[0] = 'X';
	f = 2.5;
	return 0.5;
}

public void OnPluginStart()
{
	int values[2] = {1, 2};
	int copy[2] = {1, 2};
	char text[8] = "abc";
	float f = 1.0;
	float result;
	Call_StartFunction(INVALID_HANDLE, GetFunctionByName(INVALID_HANDLE, "Change"));
	Call_PushArrayEx(values, 2, SM_PARAM_COPYBACK);
	Call_PushArray(copy, 2);
	Call_PushStringEx(text, sizeof(text), 0, SM_PARAM_COPYBACK);
	Call_PushFloatRef(f);
	Call_Finish(result);
	PrintToServer("%d %d %s %.1f %.1f", values[0], copy[0], text, f, result);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"9 1 Xbc 2.5 0.5"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFunctionNatives_PushesNullStringAndNullVector(t *testing.T) {
	s := loadServer(t, `
public void Check(const char[] text, const float vec[3])
{
	PrintToServer("%d %d", IsNullString(text), IsNullVector(vec));
}

public void OnPluginStart()
{
	Call_StartFunction(INVALID_HANDLE, Check);
	Call_PushNullString();
	Call_PushNullVector();
	Call_Finish();
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFunctionNatives_CallFinishReturnsAnErrorCodeWhenTheFunctionFails(t *testing.T) {
	s := loadServer(t, `
public void Fails() { ThrowError("boom"); }

public void OnPluginStart()
{
	Call_StartFunction(INVALID_HANDLE, Fails);
	PrintToServer("%d", Call_Finish());
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("Start() = %v, want the error Fails raised", err)
	}

	if got, want := s.Output(), []string{"23"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFunctionNatives_StartingACallDuringAnotherRaisesAnError(t *testing.T) {
	s := loadServer(t, `
public void Target() {}

public void OnPluginStart()
{
	Call_StartFunction(INVALID_HANDLE, Target);
	Call_StartFunction(INVALID_HANDLE, Target);
}
`)

	if err := s.Start(); err == nil {
		t.Fatal("Start() succeeded, want the error of the second Call_StartFunction")
	}
}

func TestFunctionNatives_CancelledCallsDoNotRun(t *testing.T) {
	s := loadServer(t, `
public void Target() { PrintToServer("ran"); }

public void OnPluginStart()
{
	Call_StartFunction(INVALID_HANDLE, Target);
	Call_Cancel();
	Call_StartFunction(INVALID_HANDLE, Target);
	Call_Finish();
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"ran"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFunctionNatives_RequestFrameRunsTheCallbackOnTheNextFrame(t *testing.T) {
	s := loadServer(t, `
public void Later(any data)
{
	PrintToServer("later %d", data);
	RequestFrame(Again);
}

public void Again()
{
	PrintToServer("again");
}

public void OnPluginStart()
{
	RequestFrame(Later, 7);
	PrintToServer("start");
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if err := s.RunFrames(1); err != nil {
		t.Fatal(err)
	}
	if got, want := s.Output(), []string{"start", "later 7"}; !slices.Equal(got, want) {
		t.Errorf("Output() after one frame = %q, want %q", got, want)
	}
	if err := s.RunFrames(1); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"start", "later 7", "again"}; !slices.Equal(got, want) {
		t.Errorf("Output() after two frames = %q, want %q", got, want)
	}
}
