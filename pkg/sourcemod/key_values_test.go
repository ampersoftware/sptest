package sourcemod

import (
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/internal/keyvalues"
)

func TestKeyValues_WalksSubKeysAndGoesBack(t *testing.T) {
	loadServer(t, ``)
	root, err := keyvalues.Parse(`"Root" { "a" "1" "First" { "x" "1" } "b" "2" "Second" { } }`)
	if err != nil {
		t.Fatal(err)
	}
	k := newKeyValues(root.Children[0])

	if !k.gotoFirstSubKey(true) || k.current().Key != "First" {
		t.Fatalf("gotoFirstSubKey(true) at %q, want First", k.current().Key)
	}
	if !k.gotoNextKey(true) || k.current().Key != "Second" {
		t.Fatalf("gotoNextKey(true) at %q, want Second", k.current().Key)
	}
	if k.gotoNextKey(true) {
		t.Error("gotoNextKey() past the last section = true")
	}
	if !k.goBack() || k.current().Key != "Root" || k.goBack() {
		t.Errorf("goBack() at %q, want Root and no further", k.current().Key)
	}
	if !k.gotoFirstSubKey(false) || k.current().Key != "a" {
		t.Errorf("gotoFirstSubKey(false) at %q, want a", k.current().Key)
	}
}

func TestKeyValues_JumpsToPathsAndCreatesThem(t *testing.T) {
	loadServer(t, ``)
	k := newKeyValues(keyvalues.NewSection("Root"))

	if k.jumpToKey("Bots/Engineer", false) {
		t.Fatal("jumpToKey() without create = true for a missing key")
	}
	if !k.jumpToKey("Bots/Engineer", true) || k.current().Key != "Engineer" {
		t.Fatalf("jumpToKey() with create at %q, want Engineer", k.current().Key)
	}
	k.rewind()
	if !k.jumpToKey("bots", false) {
		t.Error("jumpToKey() is case-sensitive, want it to ignore case")
	}
}

func TestKeyValues_ReadsAndWritesValues(t *testing.T) {
	loadServer(t, ``)
	k := newKeyValues(keyvalues.NewSection("Root"))

	k.setValue("Count", "16")
	k.setValue("Bot/Class", "engineer")

	if value, ok := k.value("count"); !ok || value != "16" {
		t.Errorf("value(count) = %q, %t; want 16", value, ok)
	}
	if value, ok := k.value("Bot/Class"); !ok || value != "engineer" {
		t.Errorf("value(Bot/Class) = %q, %t; want engineer", value, ok)
	}
	if _, ok := k.value("Bot"); ok {
		t.Error("value() of a section = ok, want no value")
	}
	k.jumpToKey("Bot/Class", false)
	if value, ok := k.value(""); !ok || value != "engineer" {
		t.Errorf("value(\"\") = %q, %t; want the current key's value", value, ok)
	}
}

func TestKeyValues_DeleteThisMovesToTheNextSiblingOrBackToTheParent(t *testing.T) {
	loadServer(t, ``)
	root, err := keyvalues.Parse(`"Root" { "a" "1" "b" "2" }`)
	if err != nil {
		t.Fatal(err)
	}
	k := newKeyValues(root.Children[0])

	if got := k.deleteThis(); got != 0 {
		t.Errorf("deleteThis() at the root = %d, want 0", got)
	}
	k.gotoFirstSubKey(false)
	if got := k.deleteThis(); got != 1 || k.current().Key != "b" {
		t.Errorf("deleteThis() = %d at %q, want 1 at b", got, k.current().Key)
	}
	if got := k.deleteThis(); got != -1 || k.current().Key != "Root" {
		t.Errorf("deleteThis() = %d at %q, want -1 at Root", got, k.current().Key)
	}
	if len(k.root.Children) != 0 {
		t.Errorf("children = %d, want 0", len(k.root.Children))
	}
}

func TestKeyValues_DeleteKeyAndSavePositionFailAtTheRoot(t *testing.T) {
	loadServer(t, ``)
	root, err := keyvalues.Parse(`"Root" { "Section" { "a" "1" "Inner" { "b" "2" } } }`)
	if err != nil {
		t.Fatal(err)
	}
	k := newKeyValues(root.Children[0])

	if k.deleteKey("Section") || k.savePosition() {
		t.Fatal("deleteKey() or savePosition() at the root = true, want false")
	}
	k.jumpToKey("Section", false)
	if !k.deleteKey("Inner/b") || k.current().Find("Inner", "b") != nil {
		t.Error("deleteKey(Inner/b) did not delete the nested key")
	}
	if !k.savePosition() || len(k.path) != 3 || !k.goBack() || k.current().Key != "Section" {
		t.Errorf("savePosition() then goBack() at %q, want Section", k.current().Key)
	}
}

func TestKeyValues_TextTurnsNumbersIntoStringsAndHidesColors(t *testing.T) {
	loadServer(t, ``)
	k := newKeyValues(keyvalues.NewSection("Root"))
	k.setTyped("num", "3", kvDataInt)
	k.setTyped("color", "1 2 3 4", kvDataColor)

	if value, ok := k.text("num"); !ok || value != "3" || k.dataType(k.find("num")) != kvDataString {
		t.Errorf("text(num) = %q, %t; want 3 and the key to become a string", value, ok)
	}
	if _, ok := k.text("color"); ok {
		t.Error("text(color) = ok, want no text for a color")
	}
}

func TestKeyValues_CopySubKeysReplacesTheChildrenWithDeepCopies(t *testing.T) {
	loadServer(t, ``)
	from := newKeyValues(keyvalues.NewSection("From"))
	from.setTyped("Inner/num", "5", kvDataInt)
	to := newKeyValues(keyvalues.NewSection("To"))
	to.setValue("old", "x")

	to.copySubKeys(from, to.current())
	from.setValue("Inner/num", "6")

	if to.find("old") != nil {
		t.Error("copySubKeys() kept the old children")
	}
	node := to.find("Inner/num")
	if node == nil || node.Value != "5" || to.dataType(node) != kvDataInt {
		t.Errorf("copied Inner/num = %+v, want an int 5 that is not the source's node", node)
	}
}

func TestKeyValues_ExportsLikeValveSkippingEmptyValuesAndColors(t *testing.T) {
	loadServer(t, ``)
	k := newKeyValues(keyvalues.NewSection("Root"))
	k.setValue("name", `say "hi"`)
	k.setValue("empty", "")
	k.setTyped("num", "3", kvDataInt)
	k.setTyped("big", "-1", kvDataUInt64)
	k.setTyped("color", "1 2 3 4", kvDataColor)
	k.jumpToKey("Empty", true)
	k.rewind()
	k.setValue("Sub/key", `a\b`)

	var b strings.Builder
	k.export(&b, k.current(), 0)

	want := "\"Root\"\n{\n\t\"name\"\t\t\"say \\\"hi\\\"\"\n\t\"num\"\t\t\"3\"\n\t\"big\"\t\t\"0xFFFFFFFFFFFFFFFF\"\n" +
		"\t\"Sub\"\n\t{\n\t\t\"key\"\t\t\"a\\b\"\n\t}\n}\n"
	if got := b.String(); got != want {
		t.Errorf("export() = %q, want %q", got, want)
	}
	k.escapes = true
	if got := k.escape(`a\b`); got != `a\\b` {
		t.Errorf("escape() with escape sequences = %q, want %q", got, `a\\b`)
	}
}
