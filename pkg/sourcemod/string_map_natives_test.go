package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestStringMapNatives_StoreValuesArraysAndStrings(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	StringMap map = new StringMap();
	map.SetValue("kills", 3);
	int pair[2] = {4, 5};
	map.SetArray("pair", pair, 2);
	map.SetString("name", "Alice");
	PrintToServer("%d %d %d", map.Size, map.SetValue("kills", 9, false), map.ContainsKey("name"));

	int value, read[2], size;
	char name[8];
	bool gotValue = map.GetValue("kills", value);
	bool gotArray = map.GetArray("pair", read, sizeof(read), size);
	bool gotString = map.GetString("name", name, sizeof(name), size);
	PrintToServer("%d %d %d %d %d %d %s %d", gotValue, value, gotArray, read[0], read[1], gotString, name, size);

	int first;
	map.GetValue("pair", first);
	PrintToServer("%d %d %d %d", first, map.GetValue("name", value), map.GetString("kills", name, sizeof(name)),
		map.GetValue("missing", value));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"3 0 1", "1 3 1 4 5 1 Alice 5", "4 0 0 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestStringMapNatives_SnapshotsListTheKeys(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	Handle map = CreateTrie();
	SetTrieValue(map, "b", 1);
	SetTrieString(map, "a", "x");
	SetTrieValue(map, "c", 3);
	RemoveFromTrie(map, "c");
	Handle snapshot = CreateTrieSnapshot(map);
	ClearTrie(map);
	char key[8];
	for (int i = 0; i < TrieSnapshotLength(snapshot); i++)
	{
		GetTrieSnapshotKey(snapshot, i, key, sizeof(key));
		PrintToServer("%s %d", key, TrieSnapshotKeyBufferSize(snapshot, i));
	}
	PrintToServer("%d", GetTrieSize(map));

	StringMap copy = new StringMap();
	copy.SetValue("x", 1);
	StringMap other = copy.Clone();
	copy.Remove("x");
	PrintToServer("%d %d", copy.Size, other.Size);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"b 2", "a 2", "0", "0 1"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestStringMapNatives_RejectASnapshotIndexOutOfRange(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	StringMap map = new StringMap();
	StringMapSnapshot snapshot = map.Snapshot();
	char key[8];
	snapshot.GetKey(0, key, sizeof(key));
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "invalid index 0") {
		t.Errorf("Start() = %v, want an invalid index error", err)
	}
}
