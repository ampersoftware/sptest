package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestStringNatives_ParseAndPrintNumbers(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	int value;
	int read = StringToIntEx("  -42abc", value);
	PrintToServer("%d %d %d %d %d", value, read, StringToInt("ff", 16), StringToInt("0x1F", 16), StringToInt("017", 0));

	int big[2];
	read = StringToInt64("8589934593", big);
	char text[32];
	Int64ToString(big, text, sizeof(text));
	PrintToServer("%d %d %d %s", big[0], big[1], read, text);

	float f;
	read = StringToFloatEx("2.5e2xyz", f);
	FloatToString(1.5, text, sizeof(text));
	PrintToServer("%.1f %d %s", f, read, text);
	PrintToServer("%d", StringToFloatEx("abc", f));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"-42 5 255 31 15", "1 2 10 8589934593", "250.0 5 1.500000", "0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestStringNatives_BreakSplitTrimAndStrip(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char source[64] = "  sm_slap \"Big Bob\"  5 ";
	char arg[32];
	int next = BreakString(source, arg, sizeof(arg));
	PrintToServer("[%s] %d", arg, next);
	int more = BreakString(source[next], arg, sizeof(arg));
	PrintToServer("[%s] %d", arg, more);
	PrintToServer("%d", BreakString(source[next + more], arg, sizeof(arg)));

	char part[16];
	int index = SplitString("key=value", "=", part, sizeof(part));
	PrintToServer("%s %d %d", part, index, SplitString("novalue", "=", part, sizeof(part)));

	char padded[32] = " \t hello world \n";
	int written = TrimString(padded);
	PrintToServer("[%s] %d", padded, written);

	char quoted[16] = "\"quoted\"";
	bool stripped = StripQuotes(quoted);
	char half[16] = "\"half";
	PrintToServer("%s %d %d", quoted, stripped, StripQuotes(half));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"[sm_slap] 10", "[Big Bob] 11", "-1", "key 4 -1", "[hello world] 11", "quoted 1 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestStringNatives_ReplaceAllOrTheFirstMatch(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char text[32] = "Red vs RED vs red";
	int count = ReplaceString(text, sizeof(text), "red", "blu", false);
	PrintToServer("%s %d", text, count);

	char exact[32] = "a-b-c";
	PrintToServer("%d %s", ReplaceString(exact, sizeof(exact), "-", "+"), exact);

	char first[32] = "one two two";
	int end = ReplaceStringEx(first, sizeof(first), "two", "2");
	PrintToServer("%s %d %d", first, end, ReplaceStringEx(first, sizeof(first), "zzz", "y"));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"blu vs blu vs blu 3", "2 a+b+c", "one 2 two 5 -1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestStringNatives_RejectReplacingAnEmptySearch(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char text[8] = "abc";
	ReplaceString(text, sizeof(text), "", "x");
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "cannot replace searches of empty strings") {
		t.Errorf("Start() = %v, want an empty search error", err)
	}
}

func TestStringNatives_ClassifyCharacters(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	PrintToServer("%d%d%d %d%d %d%d %d%d",
		IsCharAlpha('a'), IsCharAlpha('1'), IsCharNumeric('7'),
		IsCharSpace(' '), IsCharSpace('x'),
		IsCharUpper('Q'), IsCharLower('Q'),
		IsCharMB('a'), IsCharMB(0xE2));
	PrintToServer("%d %d", GetCharBytes("é"), GetCharBytes("a"));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"101 10 10 03", "2 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
