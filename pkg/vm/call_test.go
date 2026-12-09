package vm

import (
	"slices"
	"strings"
	"testing"
)

func TestCall_ExposesTypedArguments(t *testing.T) {
	var name string
	var count, integer int
	var flag bool
	var number float32
	var fn FuncID
	p := loadPlugin(t, `
native void Inspect(int i, bool b, float f, Function fn, const char[] s);
void Target() {}
public void F() { Inspect(-3, true, 2.5, Target, "pyro"); }`, map[string]NativeFunc{
		"Inspect": func(c Call) int32 {
			name, count = c.Name(), c.Count()
			integer, flag, number, fn = c.Int(1), c.Bool(2), c.Float(3), c.Func(4)
			if c.String(5) != "pyro" {
				c.Throw("string = %q", c.String(5))
			}
			return 0
		},
	})

	if _, err := p.InvokeName("F"); err != nil {
		t.Fatal(err)
	}
	if name != "Inspect" || count != 5 || integer != -3 || !flag || number != 2.5 || p.FuncName(fn) != "Target" {
		t.Errorf("name=%q count=%d int=%d bool=%t float=%v fn=%q", name, count, integer, flag, number, p.FuncName(fn))
	}
}

func TestCall_WritesReferencesAndArrays(t *testing.T) {
	p := loadPlugin(t, `
native void Out(int& i, float& f, int values[3]);
public int F() {
	int i; float f; int values[3] = {1, 2, 3};
	Out(i, f, values);
	return i + RoundToFloor(f) + values[0] + values[1] + values[2];
}`, map[string]NativeFunc{
		"Out": func(c Call) int32 {
			c.SetRef(1, c.Ref(1)+10)
			c.SetRefFloat(2, 4.75)
			values := c.Array(3, 3)
			slices.Reverse(values)
			c.SetArray(3, values)
			return 0
		},
	})

	if got, err := p.InvokeName("F"); err != nil || got != 10+4+6 {
		t.Errorf("F() = %d, %v; want 20", got, err)
	}
}

func TestCall_ThrowAbortsTheNativeWithItsName(t *testing.T) {
	p := loadPlugin(t, `native void Explode(int code); public void F() { Explode(7); }`, map[string]NativeFunc{
		"Explode": func(c Call) int32 { c.Throw("code %d", c.Int(1)); return 0 },
	})

	if _, err := p.InvokeName("F"); err == nil || !strings.HasPrefix(err.Error(), "Explode: code 7") {
		t.Errorf("err = %v, want it to start with %q", err, "Explode: code 7")
	}
}

func TestCall_ArgRejectsAnIndexPastTheArguments(t *testing.T) {
	p := loadPlugin(t, `native void One(int a); public void F() { One(1); }`, map[string]NativeFunc{
		"One": func(c Call) int32 { return c.Arg(2) },
	})

	if _, err := p.InvokeName("F"); err == nil || !strings.Contains(err.Error(), "argument 2 out of range (1 passed)") {
		t.Errorf("err = %v, want an argument range error", err)
	}
}

func TestCall_ReadsTheArgumentsOfTheCallingFunction(t *testing.T) {
	var count int
	var first, second int32
	p := loadPlugin(t, `
native void Inspect();
void Caller(int a, any ...) { Inspect(); }
public void F() { Caller(7, 9); }`, map[string]NativeFunc{
		"Inspect": func(c Call) int32 {
			count, first = c.LocalCount(), c.LocalArg(1)
			second = c.Plugin().ReadCell(c.LocalArg(2))
			return 0
		},
	})

	if _, err := p.InvokeName("F"); err != nil {
		t.Fatal(err)
	}
	if count != 2 || first != 7 || second != 9 {
		t.Errorf("LocalCount() = %d, LocalArg(1) = %d, *LocalArg(2) = %d, want 2, 7, 9", count, first, second)
	}
}

func TestCall_StackListsTheFunctionsThatCalledTheNative(t *testing.T) {
	var stack []StackFrame
	p := loadPlugin(t, `
native void Where();
void Inner()
{
	Where();
}
public void F()
{
	Inner();
}`, map[string]NativeFunc{
		"Where": func(c Call) int32 {
			stack = c.Stack()
			return 0
		},
	})

	if _, err := p.InvokeName("F"); err != nil {
		t.Fatal(err)
	}

	if len(stack) != 2 || stack[0].Function != "Inner" || stack[0].Line != 5 || stack[1].Function != "F" || stack[1].Line != 9 {
		t.Errorf("Stack() = %+v, want Inner at line 5 then F at line 9", stack)
	}
}
