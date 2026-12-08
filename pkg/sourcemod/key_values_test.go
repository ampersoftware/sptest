package sourcemod

import (
	"testing"

	"github.com/ampersoftware/sptest/pkg/keyvalues"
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
