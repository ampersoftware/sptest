package sourcemod

import (
	"maps"
	"slices"
)

func newStringMap() *stringMap {
	return &stringMap{entries: map[string]*stringMapEntry{}}
}

// stringMap is a StringMap: values by case-sensitive key. Keys remember the
// order they were added in, so snapshots list them in a stable order.
type stringMap struct {
	keys    []string
	entries map[string]*stringMapEntry
}

// set stores entry under key and returns true, unless key is taken and
// replace is false.
func (m *stringMap) set(key string, entry *stringMapEntry, replace bool) bool {
	if _, taken := m.entries[key]; taken {
		if !replace {
			return false
		}
	} else {
		m.keys = append(m.keys, key)
	}
	m.entries[key] = entry
	return true
}

// remove deletes key and reports whether it was there.
func (m *stringMap) remove(key string) bool {
	if _, ok := m.entries[key]; !ok {
		return false
	}
	delete(m.entries, key)
	m.keys = slices.DeleteFunc(m.keys, func(other string) bool { return other == key })
	return true
}

// clear removes every key.
func (m *stringMap) clear() {
	m.keys = nil
	m.entries = map[string]*stringMapEntry{}
}

// clone returns a copy with its own entries.
func (m *stringMap) clone() *stringMap {
	copied := newStringMap()
	copied.keys = slices.Clone(m.keys)
	for key, entry := range maps.All(m.entries) {
		copied.entries[key] = newStringMapEntry(entry.kind, entry.cells, entry.text)
	}
	return copied
}
