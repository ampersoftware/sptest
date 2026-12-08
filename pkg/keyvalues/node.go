package keyvalues

import "strings"

// NewSection returns an empty section named key.
func NewSection(key string) *Node {
	return newNode(key, "", true)
}

// NewKey returns a key node holding value.
func NewKey(key, value string) *Node {
	return newNode(key, value, false)
}

func newNode(key, value string, section bool) *Node {
	return &Node{Key: key, Value: value, Section: section}
}

// Node is a key/value pair or a section of child nodes.
type Node struct {
	Key      string
	Value    string // empty for sections
	Section  bool
	Children []*Node
}

// Child returns the first direct child named key, ignoring case.
func (n *Node) Child(key string) *Node {
	for _, child := range n.Children {
		if strings.EqualFold(child.Key, key) {
			return child
		}
	}
	return nil
}

// Find follows a path of section names (or a final key) from n, ignoring case.
func (n *Node) Find(path ...string) *Node {
	node := n
	for _, key := range path {
		if node = node.Child(key); node == nil {
			return nil
		}
	}
	return node
}

// Add appends child to n's children and returns it.
func (n *Node) Add(child *Node) *Node {
	n.Children = append(n.Children, child)
	return child
}

// Remove deletes child from n's children and reports whether it was there.
func (n *Node) Remove(child *Node) bool {
	for i, c := range n.Children {
		if c == child {
			n.Children = append(n.Children[:i], n.Children[i+1:]...)
			return true
		}
	}
	return false
}
