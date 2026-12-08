package vm

import (
	stderrors "errors"
	"slices"
	"strings"
	"testing"
)

func TestInterpreter_RunsIntegerArithmeticAndCalls(t *testing.T) {
	p := loadPlugin(t, `
int Square(int x) { return x * x; }
public int Compute(int a, int b) {
	return Square(a) - b / 3 + (a % b) * -2 + (a << 2) - (b >> 1) + (a ^ b) + (a & b) + (a | b) + (~a);
}`, nil)

	a, b := int32(7), int32(4)
	want := a*a - b/3 + (a%b)*-2 + (a << 2) - (b >> 1) + (a ^ b) + (a & b) + (a | b) + (^a)
	if got, err := p.InvokeName("Compute", a, b); err != nil || got != want {
		t.Errorf("Compute(7, 4) = %d, %v; want %d", got, err, want)
	}
}

func TestInterpreter_RunsLoopsAndConditionals(t *testing.T) {
	p := loadPlugin(t, `
public int SumOdd(int limit) {
	int sum = 0;
	for (int i = 0; i < limit; i++) {
		if (i % 2 == 0) continue;
		if (i > 50) break;
		sum += i;
	}
	int j = 0;
	while (j < 3) { j++; }
	do { j--; } while (j > 1);
	return sum + j;
}`, nil)

	if got, err := p.InvokeName("SumOdd", 100); err != nil || got != 625+1 {
		t.Errorf("SumOdd(100) = %d, %v; want 626", got, err)
	}
}

func TestInterpreter_RunsSwitchStatements(t *testing.T) {
	p := loadPlugin(t, `
public int Classify(int x) {
	switch (x) {
		case 1: return 10;
		case 2, 3: return 20;
		case 100: return 30;
	}
	return -1;
}`, nil)

	for input, want := range map[int32]int32{1: 10, 2: 20, 3: 20, 100: 30, 7: -1} {
		if got, err := p.InvokeName("Classify", input); err != nil || got != want {
			t.Errorf("Classify(%d) = %d, %v; want %d", input, got, err, want)
		}
	}
}

func TestInterpreter_RunsRecursion(t *testing.T) {
	p := loadPlugin(t, `
int Fib(int n) { return n < 2 ? n : Fib(n - 1) + Fib(n - 2); }
public int Run(int n) { return Fib(n); }`, nil)

	if got, err := p.InvokeName("Run", 20); err != nil || got != 6765 {
		t.Errorf("Fib(20) = %d, %v; want 6765", got, err)
	}
}

func TestInterpreter_ReadsAndWritesGlobalsAndInitialisedArrays(t *testing.T) {
	p := loadPlugin(t, `
int g_Counter = 5;
int g_Table[] = {3, 1, 4, 1, 5};
char g_Names[][] = {"scout", "soldier", "pyro"};
public int Run() {
	g_Counter += 10;
	int total = 0;
	for (int i = 0; i < sizeof(g_Table); i++) total += g_Table[i];
	return g_Counter * 1000 + total * 10 + Length(g_Names[1]);
}
int Length(const char[] s) { int n = 0; while (s[n]) n++; return n; }`, nil)

	if got, err := p.InvokeName("Run"); err != nil || got != 15*1000+14*10+7 {
		t.Errorf("Run() = %d, %v; want %d", got, err, 15*1000+14*10+7)
	}
}

func TestInterpreter_AllocatesDynamicMultiDimensionalArrays(t *testing.T) {
	p := loadPlugin(t, `
public int Run(int x, int y, int z) {
	int[][][] grid = new int[x][y][z];
	for (int i = 0; i < x; i++)
		for (int j = 0; j < y; j++)
			for (int k = 0; k < z; k++)
				grid[i][j][k] = i * 100 + j * 10 + k;
	int[] flat = new int[x * y * z];
	int n = 0;
	for (int i = 0; i < x; i++)
		for (int j = 0; j < y; j++)
			for (int k = 0; k < z; k++)
				flat[n++] = grid[i][j][k];
	int sum = 0;
	for (int i = 0; i < n; i++) sum += flat[i];
	return sum + grid[x - 1][y - 1][z - 1] * 100000;
}`, nil)

	sum := int32(0)
	for i := range int32(3) {
		for j := range int32(4) {
			for k := range int32(5) {
				sum += i*100 + j*10 + k
			}
		}
	}
	want := sum + 234*100000
	if got, err := p.InvokeName("Run", 3, 4, 5); err != nil || got != want {
		t.Errorf("Run(3, 4, 5) = %d, %v; want %d", got, err, want)
	}
}

func TestInterpreter_PassesStringsAndByRefArgumentsToNatives(t *testing.T) {
	var recorded []string
	p := loadPlugin(t, `
native void Record(const char[] s);
native int Fill(char[] buffer, int maxlen, int& length);
public void Run() {
	char buffer[8];
	int length;
	Fill(buffer, sizeof(buffer), length);
	Record(buffer);
	buffer[0] = 'B';
	Record(buffer);
	char count[2];
	count[0] = '0' + length;
	Record(count);
}`, map[string]NativeFunc{
		"Record": func(c Call) int32 { recorded = append(recorded, c.String(1)); return 0 },
		"Fill": func(c Call) int32 {
			c.SetRef(3, c.SetString(1, int32(c.Int(2)), "brrrrrrrrrr"))
			return 0
		},
	})

	if _, err := p.InvokeName("Run"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"brrrrrr", "Brrrrrr", "7"}; !slices.Equal(recorded, want) {
		t.Errorf("recorded %q, want %q", recorded, want)
	}
}

func TestInterpreter_RunsFloatArithmeticThroughCoreNatives(t *testing.T) {
	p := loadPlugin(t, `
public float Run(float a, int b) {
	float x = a * 2.0 + float(b) / 4.0 - 0.5;
	if (x > 10.0 && !(x < 0.0)) x = x - 1.0;
	return x;
}`, nil)

	got, err := p.InvokeName("Run", float32(5.25), 6)
	if want := float32(5.25*2+6.0/4-0.5) - 1; err != nil || CellFloat(got) != want {
		t.Errorf("Run(5.25, 6) = %v, %v; want %v", CellFloat(got), err, want)
	}
}

func TestInterpreter_RunsEnumStructsAndMethodmapCalls(t *testing.T) {
	p := loadPlugin(t, `
enum struct Item {
	int index;
	char name[16];
	int Score() { return this.index * 2; }
}
methodmap Counter __nullable__ {
	public Counter(int start) { return view_as<Counter>(start); }
	property int Value {
		public get() { return view_as<int>(this); }
	}
	public int Plus(int n) { return this.Value + n; }
}
public int Run() {
	Item items[3];
	for (int i = 0; i < 3; i++) { items[i].index = i + 1; }
	Copy(items[2].name, sizeof(Item::name), "wrench");
	Counter c = new Counter(40);
	return items[2].Score() * 100 + c.Plus(2) + items[2].name[1];
}
void Copy(char[] dst, int maxlen, const char[] src) {
	int i = 0;
	for (; i < maxlen - 1 && src[i]; i++) dst[i] = src[i];
	dst[i] = 0;
}`, nil)

	if got, err := p.InvokeName("Run"); err != nil || got != 6*100+42+'r' {
		t.Errorf("Run() = %d, %v; want %d", got, err, 6*100+42+'r')
	}
}

func TestInterpreter_CallsBackIntoThePluginFromANative(t *testing.T) {
	p := loadPlugin(t, `
typedef Callback = function int (int value);
native int CallTwice(Callback cb, int value);
int Double(int value) { return value * 2; }
public int Run() { return CallTwice(Double, 5); }`, map[string]NativeFunc{
		"CallTwice": func(c Call) int32 {
			first, err := c.Plugin().Invoke(c.Func(1), c.Arg(2))
			if err != nil {
				c.Throw("%v", err)
			}
			second, err := c.Plugin().Invoke(c.Func(1), first)
			if err != nil {
				c.Throw("%v", err)
			}
			return second
		},
	})

	if got, err := p.InvokeName("Run"); err != nil || got != 20 {
		t.Errorf("Run() = %d, %v; want 20", got, err)
	}
}

func TestInterpreter_ReportsOutOfBoundsAccessWithTheCallStack(t *testing.T) {
	p := loadPlugin(t, `
int Get(int values[4], int index) {
	return values[index];
}
public int Run(int index) {
	int values[4];
	return Get(values, index);
}`, nil)

	_, err := p.InvokeName("Run", 9)

	var runtimeErr *RuntimeError
	if !stderrors.As(err, &runtimeErr) {
		t.Fatalf("err = %v, want a *RuntimeError", err)
	}
	if !strings.Contains(runtimeErr.Message, "out of bounds (index 9, length 4)") {
		t.Errorf("message = %q, want an out-of-bounds error", runtimeErr.Message)
	}
	if len(runtimeErr.Stack) != 2 || runtimeErr.Stack[0].Function != "Get" || runtimeErr.Stack[1].Function != "Run" {
		t.Fatalf("stack = %+v, want Get then Run", runtimeErr.Stack)
	}
	if runtimeErr.Stack[0].Line != 3 {
		t.Errorf("Get's line = %d, want 3", runtimeErr.Stack[0].Line)
	}
}

func TestInterpreter_FailsWhenCallingAnUnboundNative(t *testing.T) {
	p := loadPlugin(t, `
native void TF2_RespawnPlayer(int client);
public void Run() { TF2_RespawnPlayer(1); }`, nil)

	_, err := p.InvokeName("Run")

	if err == nil || !strings.Contains(err.Error(), `native "TF2_RespawnPlayer" is not implemented`) {
		t.Errorf("err = %v, want an unbound native error naming TF2_RespawnPlayer", err)
	}
}

func TestInterpreter_FailsOnDivisionByZero(t *testing.T) {
	p := loadPlugin(t, `public int Run(int a, int b) { return a / b; }`, nil)

	if _, err := p.InvokeName("Run", 1, 0); err == nil || !strings.Contains(err.Error(), "divide by zero") {
		t.Errorf("err = %v, want divide by zero", err)
	}
}

func TestInterpreter_StopsInfiniteLoops(t *testing.T) {
	p := loadPlugin(t, `public void Run() { int i; for (;;) { i++; } }`, nil)
	p.SetMaxLoopIterations(1000)

	if _, err := p.InvokeName("Run"); err == nil || !strings.Contains(err.Error(), "more than 1000 loop iterations") {
		t.Errorf("err = %v, want a loop limit error", err)
	}
}

func TestInterpreter_StopsInfiniteRecursion(t *testing.T) {
	p := loadPlugin(t, `
int Forever(int n) { return Forever(n + 1); }
public int Run() { return Forever(0); }`, nil)

	_, err := p.InvokeName("Run")

	var runtimeErr *RuntimeError
	if !stderrors.As(err, &runtimeErr) || len(runtimeErr.Stack) < 2 || runtimeErr.Stack[0].Function != "Forever" {
		t.Errorf("err = %v, want a runtime error raised inside Forever", err)
	}
}

func TestInterpreter_ReportsInvalidMemoryAccessWithTheCallStack(t *testing.T) {
	p := loadPlugin(t, `
int Get(int[] values, int index) { return values[index]; }
public int Run(int index) {
	int values[4];
	return Get(values, index);
}`, nil)

	_, err := p.InvokeName("Run", 100000)

	var runtimeErr *RuntimeError
	if !stderrors.As(err, &runtimeErr) || !strings.Contains(runtimeErr.Message, "invalid memory access") {
		t.Fatalf("err = %v, want an invalid memory access error", err)
	}
	if len(runtimeErr.Stack) != 2 || runtimeErr.Stack[0].Function != "Get" {
		t.Errorf("stack = %+v, want Get then Run", runtimeErr.Stack)
	}
}
