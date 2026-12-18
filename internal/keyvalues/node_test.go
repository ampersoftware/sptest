package keyvalues

import "testing"

func TestNode_ChildIgnoresCase(t *testing.T) {
	root := parse(t, `"Root" { "Count" "16" }`)

	child := root.Find("root", "COUNT")

	if child == nil || child.Value != "16" {
		t.Fatalf("Find(root, COUNT) = %+v, want the Count key", child)
	}
}

func TestNode_FindReturnsNilForAMissingPath(t *testing.T) {
	root := parse(t, `"Root" { "Count" "16" }`)

	if got := root.Find("Root", "Missing"); got != nil {
		t.Errorf("Find() = %+v, want nil", got)
	}
}

func TestNode_AddAppendsAndRemoveDeletes(t *testing.T) {
	root := NewSection("Root")
	key := root.Add(NewKey("a", "1"))
	root.Add(NewKey("b", "2"))

	if !root.Remove(key) {
		t.Fatal("Remove() = false, want true")
	}

	if len(root.Children) != 1 || root.Children[0].Key != "b" {
		t.Errorf("Children = %+v, want only b", root.Children)
	}
	if root.Remove(key) {
		t.Error("Remove() of a removed node = true, want false")
	}
}

func TestNode_NewSectionAndNewKeySetTheKind(t *testing.T) {
	if section := NewSection("s"); !section.Section || section.Key != "s" {
		t.Errorf("NewSection() = %+v", section)
	}
	if key := NewKey("k", "v"); key.Section || key.Value != "v" {
		t.Errorf("NewKey() = %+v", key)
	}
}
