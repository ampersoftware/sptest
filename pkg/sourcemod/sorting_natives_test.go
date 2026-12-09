package sourcemod

import (
	"slices"
	"testing"
)

func TestSortingNatives_SortIntegersFloatsAndStrings(t *testing.T) {
	s := loadServer(t, `
char g_Names[3][8] = {"charlie", "alpha", "bravo"};

public void OnPluginStart()
{
	int numbers[4] = {3, -1, 10, 2};
	SortIntegers(numbers, 4);
	PrintToServer("%d %d %d %d", numbers[0], numbers[1], numbers[2], numbers[3]);
	SortIntegers(numbers, 4, Sort_Descending);
	PrintToServer("%d %d %d %d", numbers[0], numbers[1], numbers[2], numbers[3]);

	float floats[3] = {2.5, -0.5, 1.0};
	SortFloats(floats, 3);
	PrintToServer("%.1f %.1f %.1f", floats[0], floats[1], floats[2]);

	SortStrings(g_Names, 3);
	PrintToServer("%s %s %s", g_Names[0], g_Names[1], g_Names[2]);
	char local[3][8] = {"b", "c", "a"};
	SortStrings(local, 3, Sort_Descending);
	PrintToServer("%s %s %s", local[0], local[1], local[2]);

	int shuffled[5] = {1, 2, 3, 4, 5};
	SortIntegers(shuffled, 5, Sort_Random);
	int sum;
	for (int i = 0; i < 5; i++) sum += shuffled[i];
	PrintToServer("%d", sum);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"-1 2 3 10", "10 3 2 -1", "-0.5 1.0 2.5", "alpha bravo charlie", "c b a", "15"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestSortingNatives_SortWithThePluginsComparison(t *testing.T) {
	s := loadServer(t, `
int ByDistanceFromFive(int a, int b, const int[] array, Handle hndl)
{
	return Abs(a - 5) - Abs(b - 5);
}

int Abs(int x) { return x < 0 ? -x : x; }

int ByScore(int[] a, int[] b, const int[][] array, Handle hndl)
{
	return b[1] - a[1];
}

public void OnPluginStart()
{
	int numbers[4] = {1, 9, 6, 5};
	SortCustom1D(numbers, 4, ByDistanceFromFive);
	PrintToServer("%d %d %d %d", numbers[0], numbers[1], numbers[2], numbers[3]);

	int players[3][2] = {{1, 10}, {2, 30}, {3, 20}};
	SortCustom2D(players, 3, ByScore);
	PrintToServer("%d %d %d", players[0][0], players[1][0], players[2][0]);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"5 6 1 9", "2 3 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestSortingNatives_SortArrayLists(t *testing.T) {
	s := loadServer(t, `
int Reverse(int index1, int index2, Handle array, Handle hndl)
{
	return index2 - index1;
}

public void OnPluginStart()
{
	ArrayList names = new ArrayList(ByteCountToCells(8));
	names.PushString("delta");
	names.PushString("alpha");
	names.PushString("charlie");
	names.Sort(Sort_Ascending, Sort_String);
	char a[8], b[8], c[8];
	names.GetString(0, a, sizeof(a));
	names.GetString(1, b, sizeof(b));
	names.GetString(2, c, sizeof(c));
	PrintToServer("%s %s %s", a, b, c);

	ArrayList floats = new ArrayList();
	floats.Push(2.0);
	floats.Push(-1.0);
	SortADTArray(floats, Sort_Descending, Sort_Float);
	PrintToServer("%.1f %.1f", floats.Get(0), floats.Get(1));

	ArrayList ints = new ArrayList();
	ints.Push(1);
	ints.Push(2);
	ints.Push(3);
	ints.SortCustom(Reverse);
	PrintToServer("%d %d %d", ints.Get(0), ints.Get(1), ints.Get(2));
	SortADTArray(ints, Sort_Ascending, Sort_Integer);
	PrintToServer("%d", ints.Get(0));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"alpha charlie delta", "2.0 -1.0", "3 2 1", "1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
