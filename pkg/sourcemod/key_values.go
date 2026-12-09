package sourcemod

import (
	"strings"

	"github.com/ampersoftware/sptest/pkg/keyvalues"
)

func newKeyValues(root *keyvalues.Node) *keyValues {
	return &keyValues{root: root, path: []*keyvalues.Node{root}}
}

// keyValues is a KeyValues handle: a tree with a cursor. The cursor is a stack
// of nodes from the root, so GoBack returns to the parent.
type keyValues struct {
	root *keyvalues.Node
	path []*keyvalues.Node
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
	node := k.current()
	if key != "" {
		node = node.Find(strings.Split(key, "/")...)
	}
	if node == nil || node.Section {
		return "", false
	}
	return node.Value, true
}

// setValue sets the key named key under the cursor, creating it if needed.
func (k *keyValues) setValue(key, value string) {
	node := k.current()
	if key == "" {
		node.Value = value
		node.Section = false
		return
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
	node.Section = true
}
