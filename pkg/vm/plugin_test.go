package vm

import (
	stderrors "errors"
	"slices"
	"testing"
)

func TestPlugin_PublicFindsExportedFunctionsByName(t *testing.T) {
	p := loadPlugin(t, `public void OnPluginStart() {}`, nil)

	fn, ok := p.Public("OnPluginStart")

	if !ok || !p.IsValidFunc(fn) || p.FuncName(fn) != "OnPluginStart" {
		t.Errorf("Public(OnPluginStart) = %d, %t; FuncName = %q", fn, ok, p.FuncName(fn))
	}
	if _, ok = p.Public("OnMapStart"); ok {
		t.Errorf("Public(OnMapStart) found a function the plugin does not declare")
	}
}

func TestPlugin_NullFuncIsZeroForModernPlugins(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)

	if p.NullFunc() != 0 || p.IsValidFunc(p.NullFunc()) {
		t.Errorf("NullFunc() = %d, want 0 and invalid", p.NullFunc())
	}
}

func TestPlugin_InvokeRejectsAnInvalidFunction(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)

	if _, err := p.Invoke(FuncID(2)); !stderrors.Is(err, ErrInvalidFunction) {
		t.Errorf("err = %v, want ErrInvalidFunction", err)
	}
}

func TestPlugin_InvokeNameRejectsAMissingPublic(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)

	if _, err := p.InvokeName("G"); !stderrors.Is(err, ErrNoPublic) {
		t.Errorf("err = %v, want ErrNoPublic", err)
	}
}

func TestPlugin_InvokeRejectsUnsupportedArgumentTypes(t *testing.T) {
	p := loadPlugin(t, `public void F(int x) {}`, nil)

	if _, err := p.InvokeName("F", struct{}{}); !stderrors.Is(err, ErrUnsupportedArgument) {
		t.Errorf("err = %v, want ErrUnsupportedArgument", err)
	}
}

func TestPlugin_InvokePassesStringsArraysAndReferences(t *testing.T) {
	p := loadPlugin(t, `
public int F(const char[] name, int values[3], int& count, float& ratio, bool& flag) {
	values[0] += 1; values[2] = name[0];
	count = 42; ratio = 0.5; flag = !flag;
	return name[1];
}`, nil)
	values, count, ratio, flag := []int32{10, 20, 30}, int32(0), float32(0), true

	got, err := p.InvokeName("F", "engi", values, &count, &ratio, &flag)

	if err != nil || got != 'n' {
		t.Fatalf("F() = %d, %v; want 'n'", got, err)
	}
	if !slices.Equal(values, []int32{11, 20, 'e'}) || count != 42 || ratio != 0.5 || flag {
		t.Errorf("values = %v, count = %d, ratio = %v, flag = %t", values, count, ratio, flag)
	}
}

func TestPlugin_InvokeRestoresMemoryAfterAnError(t *testing.T) {
	p := loadPlugin(t, `
public int Fail(int x) { int a[2]; return a[x]; }
public int Ok() { return 7; }`, nil)
	impl := p.(*plugin)
	sp, hp := impl.mem.sp, impl.mem.hp

	if _, err := p.InvokeName("Fail", 5); err == nil {
		t.Fatal("Fail(5) succeeded, want an out-of-bounds error")
	}

	if impl.mem.sp != sp || impl.mem.hp != hp || len(impl.in.stack) != 0 {
		t.Errorf("sp, hp, stack = %d, %d, %d; want %d, %d, 0", impl.mem.sp, impl.mem.hp, len(impl.in.stack), sp, hp)
	}
	if got, err := p.InvokeName("Ok"); err != nil || got != 7 {
		t.Errorf("Ok() = %d, %v after an error; want 7", got, err)
	}
}

func TestPlugin_InvokeRepanicsGoPanicsFromNatives(t *testing.T) {
	p := loadPlugin(t, `native void Boom(); public void F() { Boom(); }`, map[string]NativeFunc{
		"Boom": func(c Call) int32 { panic("bug in a fake") },
	})

	defer func() {
		if recovered := recover(); recovered != "bug in a fake" {
			t.Errorf("recovered %v, want the native's panic", recovered)
		}
	}()
	_, _ = p.InvokeName("F")
}

func TestPlugin_BindReplacesANativeAfterLoading(t *testing.T) {
	p := loadPlugin(t, `native int Value(); public int F() { return Value(); }`, map[string]NativeFunc{
		"Value": func(c Call) int32 { return 1 },
	})

	p.Bind("Value", func(c Call) int32 { return 2 })

	if got, _ := p.InvokeName("F"); got != 2 {
		t.Errorf("F() = %d, want the rebound native's 2", got)
	}
}

func TestPlugin_NativeReadsBackWhatBindBound(t *testing.T) {
	p := loadPlugin(t, `
native int A();
native int B();
public int F() { return A() + B(); }`, nil)

	p.Bind("A", func(c Call) int32 { return 7 })

	fn, ok := p.Native("A")
	if !ok || fn(nil) != 7 {
		t.Errorf("Native(A) = %v, %v, want the bound native", fn, ok)
	}
	if _, ok = p.Native("B"); ok {
		t.Errorf("Native(B) reported a binding for an unbound native")
	}
	if _, ok = p.Native("Missing"); ok {
		t.Errorf("Native(Missing) reported a binding for a native the plugin does not import")
	}
}

func TestPlugin_UnboundNativesListsNativesWithoutABinding(t *testing.T) {
	p := loadPlugin(t, `
native void A();
native void B();
public void F() { A(); B(); }`, map[string]NativeFunc{
		"A": func(c Call) int32 { return 0 },
	})

	if got := p.UnboundNatives(); !slices.Contains(got, "B") || slices.Contains(got, "A") {
		t.Errorf("UnboundNatives() = %v, want B listed and A not", got)
	}
	if got := p.Natives(); !slices.Contains(got, "A") || !slices.Contains(got, "B") {
		t.Errorf("Natives() = %v, want A and B", got)
	}
}

func TestPlugin_MaxLoopIterationsReadsBackWhatWasSet(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)

	p.SetMaxLoopIterations(123)

	if p.MaxLoopIterations() != 123 {
		t.Errorf("MaxLoopIterations() = %d, want 123", p.MaxLoopIterations())
	}
}

func TestPlugin_ReadsAndWritesMemory(t *testing.T) {
	p := loadPlugin(t, `
public char g_Buffer[16] = "hello";`, nil)
	impl := p.(*plugin)
	address := int32(0)
	for _, pubvar := range impl.image.Pubvars() {
		if pubvar.Name == "g_Buffer" {
			address = int32(pubvar.Address)
		}
	}

	if got := p.ReadString(address); got != "hello" {
		t.Errorf("ReadString() = %q, want hello", got)
	}
	if n := p.WriteString(address, 4, "wrench"); n != 3 || p.ReadString(address) != "wre" {
		t.Errorf("WriteString() = %d, then %q; want 3, wre", n, p.ReadString(address))
	}
	p.WriteCell(address, 'X')
	if p.ReadCell(address)&0xff != 'X' {
		t.Errorf("ReadCell() = %#x, want 'X' in the low byte", p.ReadCell(address))
	}
}

func TestPlugin_SubArrayFollowsTheIndirectionVectorOfLocalAndGlobalArrays(t *testing.T) {
	var rows []string
	p := loadPlugin(t, `
native void Rows(char[][] names, int count);
public char g_Names[3][8] = {"alpha", "bravo", "charlie"};
public void F()
{
	char names[2][8];
	names[0] = "delta";
	names[1] = "echo";
	Rows(names, 2);
	Rows(g_Names, 3);
}`, map[string]NativeFunc{
		"Rows": func(c Call) int32 {
			for i := range c.Int(2) {
				rows = append(rows, c.Plugin().ReadString(c.Plugin().SubArray(c.Arg(1), i)))
			}
			return 0
		},
	})

	if _, err := p.InvokeName("F"); err != nil {
		t.Fatal(err)
	}

	want := []string{"delta", "echo", "alpha", "bravo", "charlie"}
	if !slices.Equal(rows, want) {
		t.Errorf("rows = %q, want %q", rows, want)
	}
}

func TestPlugin_MemoryAccessOutsideInvokePanicsWithAMessage(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)

	defer func() {
		if message, ok := recover().(string); !ok || message == "" {
			t.Errorf("recovered %v, want a vm: message", message)
		}
	}()
	p.ReadCell(-4)
}

func TestPlugin_RecognisesNullStringAndNullVector(t *testing.T) {
	var isNullString, isNullVector, plainIsNull bool
	p := loadPlugin(t, `
#include <sourcemod>
native void Check(const char[] s, const float v[3], const char[] plain);
public void F() { Check(NULL_STRING, NULL_VECTOR, "x"); }`, map[string]NativeFunc{
		"Check": func(c Call) int32 {
			isNullString = c.Plugin().IsNullString(c.Arg(1))
			isNullVector = c.Plugin().IsNullVector(c.Arg(2))
			plainIsNull = c.Plugin().IsNullString(c.Arg(3))
			return 0
		},
	})

	if _, err := p.InvokeName("F"); err != nil {
		t.Fatal(err)
	}
	if !isNullString || !isNullVector || plainIsNull {
		t.Errorf("IsNullString = %t, IsNullVector = %t, plain IsNullString = %t", isNullString, isNullVector, plainIsNull)
	}
}

func TestPlugin_PubvarFindsPublicVariables(t *testing.T) {
	p := loadPlugin(t, `public int g_Value = 9; public int F() { return g_Value; }`, nil)

	address, ok := p.Pubvar("g_Value")
	if !ok {
		t.Fatal("Pubvar(g_Value) not found")
	}
	p.WriteCell(address, 12)

	if got, err := p.InvokeName("F"); err != nil || got != 12 {
		t.Errorf("F() = %d, %v after writing the pubvar; want 12", got, err)
	}
	if _, ok = p.Pubvar("g_Missing"); ok {
		t.Error("Pubvar(g_Missing) found a variable that does not exist")
	}
}

func TestPlugin_CoverageReadsBackWhatSetCoverageSet(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)
	c := NewCoverage(p.Image())

	if p.Coverage() != nil {
		t.Errorf("Coverage() before SetCoverage = %v, want nil", p.Coverage())
	}
	p.SetCoverage(c)
	if p.Coverage() != c {
		t.Errorf("Coverage() = %v, want the coverage set", p.Coverage())
	}
	p.SetCoverage(nil)
	if p.Coverage() != nil {
		t.Errorf("Coverage() after SetCoverage(nil) = %v, want nil", p.Coverage())
	}
}

func TestPlugin_SetCoveragePanicsForACoverageOfAnotherImage(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)
	other := loadPlugin(t, `public void G() {}`, nil)

	defer func() {
		if recover() == nil {
			t.Errorf("SetCoverage with another image's coverage did not panic")
		}
	}()
	p.SetCoverage(NewCoverage(other.Image()))
}
