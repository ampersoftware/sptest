package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestArrayListNatives_StoreValuesStringsAndArrays(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ArrayList names = new ArrayList(ByteCountToCells(32));
	names.PushString("Alpha");
	names.PushString("Bravo");
	char name[32];
	names.GetString(1, name, sizeof(name));
	PrintToServer("%s %d %d %d %c", name, names.Length, names.FindString("Alpha"), names.FindString("x"), names.Get(0, 1, true));

	ArrayList items = new ArrayList(3);
	int item[3] = {10, 20, 30};
	items.PushArray(item);
	items.Push(5);
	int read[3];
	items.GetArray(0, read);
	items.Set(1, 6, 2);
	PrintToServer("%d %d %d %d %d", read[0], read[2], items.Get(1), items.Get(1, 2), items.FindValue(10));

	items.Erase(0);
	items.Resize(3);
	PrintToServer("%d %d", items.Length, items.BlockSize);
	items.Clear();
	PrintToServer("%d", items.Length);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"Bravo 2 0 -1 l", "10 30 5 6 0", "3 3", "0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestArrayListNatives_RejectInvalidIndexes(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ArrayList list = new ArrayList();
	list.Push(1);
	list.Get(1);
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "invalid index 1 (count: 1)") {
		t.Errorf("Start() = %v, want an invalid index error", err)
	}
}

func TestArrayListNatives_ReadAndWriteAtBlockOffsets(t *testing.T) {
	s := loadServer(t, `
enum struct Player
{
	int userid;
	char name[8];
	int score;
}

public void OnPluginStart()
{
	ArrayList players = new ArrayList(sizeof(Player));
	Player player;
	player.userid = 2;
	player.score = 30;
	int index = players.PushArray(player);
	players.SetString(index, "Alice", -1, 1);

	char name[8];
	int written = players.GetString(index, name, sizeof(name), 1);
	PrintToServer("%s %d %d %d %d", name, written, players.Get(index, 3), players.Get(index, 0),
		players.FindString("Alice", 1));

	int tail[2];
	PrintToServer("%d %d", players.GetArray(index, tail, -1, 2), tail[1]);
	players.Set(index, 'Z', 4, true);
	players.GetString(index, name, sizeof(name), 1);
	PrintToServer("%s %d", name, players.Get(index, 4, true));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"Alice 5 30 2 0", "2 30", "Zlice 90"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestArrayListNatives_ShiftSwapAndTheDeprecatedFunctions(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	Handle list = CreateArray(ByteCountToCells(8));
	PushArrayString(list, "a");
	PushArrayString(list, "c");
	ShiftArrayUp(list, 1);
	SetArrayString(list, 1, "b");
	SwapArrayItems(list, 0, 2);
	char item[8], all[16];
	for (int i = 0; i < GetArraySize(list); i++)
	{
		GetArrayString(list, i, item, sizeof(item));
		StrCat(all, sizeof(all), item);
	}
	PrintToServer("%s %d %d", all, FindStringInArray(list, "b"), GetArrayBlockSize(list));

	Handle cells = CreateArray();
	PushArrayCell(cells, 7);
	SetArrayCell(cells, 0, 8);
	Handle copy = CloneArray(cells);
	RemoveFromArray(cells, 0);
	ResizeArray(copy, 2);
	PrintToServer("%d %d %d %d", GetArraySize(cells), GetArrayCell(copy, 0), FindValueInArray(copy, 8), GetArraySize(copy));
	ClearArray(copy);
	PrintToServer("%d", GetArraySize(copy));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"cba 1 2", "0 8 0 2", "0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestArrayListNatives_RejectBlocksOutsideTheBlockSize(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ArrayList list = new ArrayList(2);
	list.Push(1);
	list.Get(0, 2);
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "invalid block 2 (blocksize: 2)") {
		t.Errorf("Start() = %v, want an invalid block error", err)
	}
}
