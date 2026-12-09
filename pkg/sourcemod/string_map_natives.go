package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newStringMapNatives(s *server) *stringMapNatives {
	return &stringMapNatives{s: s}
}

// stringMapNatives implements the StringMap and StringMapSnapshot methodmaps
// and the adt_trie.inc functions they replaced.
type stringMapNatives struct {
	s *server
}

func (n *stringMapNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"StringMap.StringMap":             n.create,
		"CreateTrie":                      n.create,
		"StringMap.Clone":                 n.clone,
		"StringMap.SetValue":              n.setValue,
		"SetTrieValue":                    n.setValue,
		"StringMap.SetArray":              n.setArray,
		"SetTrieArray":                    n.setArray,
		"StringMap.SetString":             n.setString,
		"SetTrieString":                   n.setString,
		"StringMap.GetValue":              n.getValue,
		"GetTrieValue":                    n.getValue,
		"StringMap.GetArray":              n.getArray,
		"GetTrieArray":                    n.getArray,
		"StringMap.GetString":             n.getString,
		"GetTrieString":                   n.getString,
		"StringMap.ContainsKey":           n.containsKey,
		"StringMap.Remove":                n.remove,
		"RemoveFromTrie":                  n.remove,
		"StringMap.Clear":                 n.clear,
		"ClearTrie":                       n.clear,
		"StringMap.Size.get":              n.size,
		"GetTrieSize":                     n.size,
		"StringMap.Snapshot":              n.snapshot,
		"CreateTrieSnapshot":              n.snapshot,
		"StringMapSnapshot.Length.get":    n.snapshotLength,
		"TrieSnapshotLength":              n.snapshotLength,
		"StringMapSnapshot.KeyBufferSize": n.keyBufferSize,
		"TrieSnapshotKeyBufferSize":       n.keyBufferSize,
		"StringMapSnapshot.GetKey":        n.getKey,
		"GetTrieSnapshotKey":              n.getKey,
	}
}

// stringMap returns the StringMap behind handle argument 1.
func (n *stringMapNatives) stringMap(c vm.Call) *stringMap {
	m, ok := n.s.handles.get(c, 1).(*stringMap)
	if !ok {
		c.Throw("handle %x is not a StringMap", c.Arg(1))
	}
	return m
}

// entry returns the entry under key argument 2, if there is one.
func (n *stringMapNatives) entry(c vm.Call) (*stringMapEntry, bool) {
	entry, ok := n.stringMap(c).entries[c.String(2)]
	return entry, ok
}

// replace returns the optional replace argument i, true when it is missing.
func (n *stringMapNatives) replace(c vm.Call, i int) bool {
	return c.Count() < i || c.Bool(i)
}

// StringMap()
func (n *stringMapNatives) create(vm.Call) int32 {
	return n.s.handles.alloc(newStringMap())
}

// Clone()
func (n *stringMapNatives) clone(c vm.Call) int32 {
	return n.s.handles.alloc(n.stringMap(c).clone())
}

// SetValue(const char[] key, any value, bool replace=true)
func (n *stringMapNatives) setValue(c vm.Call) int32 {
	entry := newStringMapEntry(stringMapCell, []int32{c.Arg(3)}, "")
	return vm.Bool(n.stringMap(c).set(c.String(2), entry, n.replace(c, 4)))
}

// SetArray(const char[] key, const any[] array, int num_items, bool replace=true)
func (n *stringMapNatives) setArray(c vm.Call) int32 {
	if c.Int(4) < 0 {
		c.Throw("invalid array size %d", c.Int(4))
	}
	entry := newStringMapEntry(stringMapArray, c.Array(3, c.Int(4)), "")
	return vm.Bool(n.stringMap(c).set(c.String(2), entry, n.replace(c, 5)))
}

// SetString(const char[] key, const char[] value, bool replace=true)
func (n *stringMapNatives) setString(c vm.Call) int32 {
	entry := newStringMapEntry(stringMapString, nil, c.String(3))
	return vm.Bool(n.stringMap(c).set(c.String(2), entry, n.replace(c, 4)))
}

// GetValue(const char[] key, any &value)
func (n *stringMapNatives) getValue(c vm.Call) int32 {
	entry, ok := n.entry(c)
	if !ok {
		return 0
	}
	value, ok := entry.value()
	if !ok {
		return 0
	}
	c.SetRef(3, value)
	return 1
}

// GetArray(const char[] key, any[] array, int max_size, int &size=0)
func (n *stringMapNatives) getArray(c vm.Call) int32 {
	entry, ok := n.entry(c)
	if !ok {
		return 0
	}
	cells, ok := entry.array()
	if !ok {
		return 0
	}
	cells = cells[:min(len(cells), max(c.Int(4), 0))]
	c.SetArray(3, cells)
	if c.Count() >= 5 {
		c.SetRef(5, int32(len(cells)))
	}
	return 1
}

// GetString(const char[] key, char[] value, int max_size, int &size=0)
func (n *stringMapNatives) getString(c vm.Call) int32 {
	entry, ok := n.entry(c)
	if !ok || entry.kind != stringMapString {
		return 0
	}
	written := c.SetString(3, c.Arg(4), entry.text)
	if c.Count() >= 5 {
		c.SetRef(5, written)
	}
	return 1
}

// ContainsKey(const char[] key)
func (n *stringMapNatives) containsKey(c vm.Call) int32 {
	_, ok := n.entry(c)
	return vm.Bool(ok)
}

// Remove(const char[] key)
func (n *stringMapNatives) remove(c vm.Call) int32 {
	return vm.Bool(n.stringMap(c).remove(c.String(2)))
}

// Clear()
func (n *stringMapNatives) clear(c vm.Call) int32 {
	n.stringMap(c).clear()
	return 0
}

// Size.get
func (n *stringMapNatives) size(c vm.Call) int32 {
	return int32(len(n.stringMap(c).keys))
}

// Snapshot()
func (n *stringMapNatives) snapshot(c vm.Call) int32 {
	return n.s.handles.alloc(newStringMapSnapshot(n.stringMap(c).keys))
}

// snapshotOf returns the StringMapSnapshot behind handle argument 1.
func (n *stringMapNatives) snapshotOf(c vm.Call) *stringMapSnapshot {
	snapshot, ok := n.s.handles.get(c, 1).(*stringMapSnapshot)
	if !ok {
		c.Throw("handle %x is not a StringMapSnapshot", c.Arg(1))
	}
	return snapshot
}

// key returns the snapshot key at index argument 2.
func (n *stringMapNatives) key(c vm.Call) string {
	snapshot := n.snapshotOf(c)
	index := c.Int(2)
	if index < 0 || index >= len(snapshot.keys) {
		c.Throw("invalid index %d", index)
	}
	return snapshot.keys[index]
}

// StringMapSnapshot.Length.get
func (n *stringMapNatives) snapshotLength(c vm.Call) int32 {
	return int32(len(n.snapshotOf(c).keys))
}

// KeyBufferSize(int index) returns the bytes the key needs with its terminator.
func (n *stringMapNatives) keyBufferSize(c vm.Call) int32 {
	return int32(len(n.key(c)) + 1)
}

// GetKey(int index, char[] buffer, int maxlength) returns the bytes written.
func (n *stringMapNatives) getKey(c vm.Call) int32 {
	return c.SetString(3, c.Arg(4), n.key(c))
}
