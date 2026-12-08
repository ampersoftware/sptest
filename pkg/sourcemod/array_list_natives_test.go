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
