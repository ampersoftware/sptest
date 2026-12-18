package sourcemod

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/internal/keyvalues"
)

// KvDataTypes values: the type a key's value was last set as.
const (
	kvDataNone   int32 = 0
	kvDataString int32 = 1
	kvDataInt    int32 = 2
	kvDataFloat  int32 = 3
	kvDataColor  int32 = 6
	kvDataUInt64 int32 = 7
)

func newKeyValues(root *keyvalues.Node) *keyValues {
	return &keyValues{root: root, path: []*keyvalues.Node{root}, types: map[*keyvalues.Node]int32{}}
}

// keyValues is a KeyValues handle: a tree with a cursor. The cursor is a stack
// of nodes from the root, so GoBack returns to the parent.
//
// Every value is held as text. types records the keys set as another type
// than a string, as Valve's KeyValues keeps it: ints and floats print as
// "%d" and "%f", uint64s as signed decimals and colors as "r g b a", which
// GetString does not read.
type keyValues struct {
	root    *keyvalues.Node
	path    []*keyvalues.Node
	types   map[*keyvalues.Node]int32
	escapes bool // backslashes are escape sequences, so exports escape them
}

// dataType returns the KvDataTypes of node: none for a section.
func (k *keyValues) dataType(node *keyvalues.Node) int32 {
	if node.Section {
		return kvDataNone
	}
	if kind, ok := k.types[node]; ok {
		return kind
	}
	return kvDataString
}

// find returns the node named by a slash-separated path under the cursor, the
// current node itself for "".
func (k *keyValues) find(key string) *keyvalues.Node {
	if key == "" {
		return k.current()
	}
	return k.current().Find(strings.Split(key, "/")...)
}

// current returns the node the cursor is on.
func (k *keyValues) current() *keyvalues.Node {
	return k.path[len(k.path)-1]
}

// parent returns the parent of the current node, or nil at the root.
func (k *keyValues) parent() *keyvalues.Node {
	if len(k.path) < 2 {
		return nil
	}
	return k.path[len(k.path)-2]
}

// rewind moves the cursor to the root.
func (k *keyValues) rewind() {
	k.path = k.path[:1]
}

// goBack moves the cursor to the parent and reports whether it moved.
func (k *keyValues) goBack() bool {
	if len(k.path) < 2 {
		return false
	}
	k.path = k.path[:len(k.path)-1]
	return true
}

// jumpToKey moves the cursor into the subsection named by a slash-separated
// path, creating missing sections when create is set.
func (k *keyValues) jumpToKey(key string, create bool) bool {
	node := k.current()
	var walked []*keyvalues.Node
	for part := range strings.SplitSeq(key, "/") {
		child := node.Child(part)
		if child == nil {
			if !create {
				return false
			}
			child = node.Add(keyvalues.NewSection(part))
		}
		walked = append(walked, child)
		node = child
	}
	k.path = append(k.path, walked...)
	return true
}

// gotoFirstSubKey moves the cursor to the current node's first child, only
// sections when keyOnly is set.
func (k *keyValues) gotoFirstSubKey(keyOnly bool) bool {
	for _, child := range k.current().Children {
		if !keyOnly || child.Section {
			k.path = append(k.path, child)
			return true
		}
	}
	return false
}

// gotoNextKey moves the cursor to the current node's next sibling, only
// sections when keyOnly is set.
func (k *keyValues) gotoNextKey(keyOnly bool) bool {
	parent := k.parent()
	if parent == nil {
		return false
	}
	current := k.current()
	found := false
	for _, sibling := range parent.Children {
		if found && (!keyOnly || sibling.Section) {
			k.path[len(k.path)-1] = sibling
			return true
		}
		if sibling == current {
			found = true
		}
	}
	return false
}

// value returns the value of the key named key under the cursor. An empty key
// means the current node itself. Sections have no value.
func (k *keyValues) value(key string) (string, bool) {
	node := k.find(key)
	if node == nil || node.Section {
		return "", false
	}
	return node.Value, true
}

// setValue sets the key named key under the cursor to a string, creating it
// if needed, and returns it.
func (k *keyValues) setValue(key, value string) *keyvalues.Node {
	node := k.current()
	if key == "" {
		node.Value = value
		node.Section = false
		delete(k.types, node)
		return node
	}
	parts := strings.Split(key, "/")
	for _, part := range parts[:len(parts)-1] {
		child := node.Child(part)
		if child == nil {
			child = node.Add(keyvalues.NewSection(part))
		}
		node = child
	}
	last := parts[len(parts)-1]
	child := node.Child(last)
	if child == nil {
		child = node.Add(keyvalues.NewKey(last, value))
	}
	child.Value = value
	child.Section = false
	child.Children = nil
	delete(k.types, child)
	node.Section = true
	return child
}

// setTyped sets the key named key under the cursor to value, held as kind.
func (k *keyValues) setTyped(key, value string, kind int32) {
	k.types[k.setValue(key, value)] = kind
}

// text returns the value of the key named key as GetString reads it: a color
// has none, and reading an int, float or uint64 turns it into a string.
func (k *keyValues) text(key string) (string, bool) {
	node := k.find(key)
	if node == nil || node.Section || k.dataType(node) == kvDataColor {
		return "", false
	}
	delete(k.types, node)
	return node.Value, true
}

// savePosition pushes the current node again, so GoBack returns to it. It
// fails at the root, like SourceMod.
func (k *keyValues) savePosition() bool {
	if len(k.path) < 2 {
		return false
	}
	k.path = append(k.path, k.current())
	return true
}

// deleteThis deletes the current node and moves to its next sibling,
// returning 1, or to its parent when it was the last, returning -1. It
// returns 0 at the root.
func (k *keyValues) deleteThis() int32 {
	parent := k.parent()
	if parent == nil {
		return 0
	}
	current := k.current()
	k.path = k.path[:len(k.path)-1]
	i := slices.Index(parent.Children, current)
	if i < 0 {
		k.path = append(k.path, current)
		return 0
	}
	parent.Remove(current)
	if i < len(parent.Children) {
		k.path = append(k.path, parent.Children[i])
		return 1
	}
	return -1
}

// deleteKey deletes the node named by a slash-separated path under the
// cursor. It fails at the root, like SourceMod.
func (k *keyValues) deleteKey(key string) bool {
	if len(k.path) < 2 {
		return false
	}
	parts := strings.Split(key, "/")
	parent := k.current().Find(parts[:len(parts)-1]...)
	if parent == nil {
		return false
	}
	child := parent.Child(parts[len(parts)-1])
	return child != nil && parent.Remove(child)
}

// copySubKeys replaces the children of node with deep copies of the children
// of the current node, which from's types describe. Like Valve's
// CopySubkeys, it leaves node as it is when there is nothing to copy.
func (k *keyValues) copySubKeys(from *keyValues, node *keyvalues.Node) {
	source := from.current()
	if len(source.Children) == 0 {
		return
	}
	node.Children = nil
	for _, child := range source.Children {
		node.Add(k.copyNode(from, child))
	}
	node.Section = true
}

// copyNode returns a deep copy of node, taking its types from from.
func (k *keyValues) copyNode(from *keyValues, node *keyvalues.Node) *keyvalues.Node {
	copied := &keyvalues.Node{Key: node.Key, Value: node.Value, Section: node.Section}
	if kind, ok := from.types[node]; ok {
		k.types[copied] = kind
	}
	for _, child := range node.Children {
		copied.Add(k.copyNode(from, child))
	}
	return copied
}

// export writes node as KeyValues text the way Valve's RecursiveSaveToFile
// does: tab-indented, key and value two tabs apart. Empty strings, colors
// and empty sections are left out.
func (k *keyValues) export(b *strings.Builder, node *keyvalues.Node, indent int) {
	tabs := strings.Repeat("\t", indent)
	b.WriteString(tabs + "\"" + k.escape(node.Key) + "\"\n" + tabs + "{\n")
	for _, child := range node.Children {
		if len(child.Children) > 0 {
			k.export(b, child, indent+1)
			continue
		}
		var value string
		switch k.dataType(child) {
		case kvDataString:
			if child.Value == "" {
				continue
			}
			value = k.escape(child.Value)
		case kvDataInt, kvDataFloat:
			value = child.Value
		case kvDataUInt64:
			number, _ := strconv.ParseInt(child.Value, 10, 64)
			value = fmt.Sprintf("0x%016X", uint64(number))
		default:
			continue
		}
		b.WriteString(tabs + "\t\"" + k.escape(child.Key) + "\"\t\t\"" + value + "\"\n")
	}
	b.WriteString(tabs + "}\n")
}

// escape escapes quotes, and backslashes when escape sequences are on, as
// Valve's WriteConvertedString does.
func (k *keyValues) escape(text string) string {
	if k.escapes {
		text = strings.ReplaceAll(text, "\\", "\\\\")
	}
	return strings.ReplaceAll(text, "\"", "\\\"")
}
