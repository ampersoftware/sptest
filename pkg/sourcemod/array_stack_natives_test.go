package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestArrayStackNatives_PushAndPopValuesStringsAndArrays(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ArrayStack stack = new ArrayStack(ByteCountToCells(16));
	stack.Push(7);
	stack.PushString("hello");
	int pair[2] = {3, 4};
	stack.PushArray(pair, 2);
	PrintToServer("%d %d %d", stack.Length, stack.BlockSize, stack.Empty);

	int read[2];
	stack.PopArray(read, 2);
	char text[16];
	int written;
	stack.TopString(text, sizeof(text), written);
	PrintToServer("%d %d %s %d %d", read[0], read[1], text, written, stack.Top(0, true));
	stack.PopString(text, sizeof(text));
	ArrayStack copy = stack.Clone();
	int last = stack.Pop();
	PrintToServer("%d %d %d", last, stack.Empty, copy.Length);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"3 4 0", "3 4 hello 5 104", "7 1 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestArrayStackNatives_OldFunctionsReturnFalseOnAnEmptyStack(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	Handle stack = CreateStack();
	PushStackCell(stack, 9);
	int value;
	bool first = PopStackCell(stack, value);
	bool second = PopStackCell(stack, value);
	char text[8];
	int cells[1];
	PrintToServer("%d %d %d %d %d %d %d", first, value, second, IsStackEmpty(stack),
		PopStackString(stack, text, sizeof(text)), PopStackArray(stack, cells), GetStackBlockSize(stack));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1 9 0 1 0 0 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestArrayStackNatives_PoppingAnEmptyStackIsAnError(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ArrayStack stack = new ArrayStack();
	stack.Pop();
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "stack is empty") {
		t.Errorf("Start() = %v, want a stack is empty error", err)
	}
}
