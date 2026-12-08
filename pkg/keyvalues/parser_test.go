package keyvalues

import (
	"errors"
	"testing"
)

func TestParser_ReadsNestedSectionsInFileOrder(t *testing.T) {
	root := parse(t, `
"Bots"
{
	"Names"
	{
		"name" "Alpha"
		"name" "Bravo"
	}
}`)

	names := root.Find("Bots", "Names")

	if names == nil || len(names.Children) != 2 || names.Children[0].Value != "Alpha" || names.Children[1].Value != "Bravo" {
		t.Fatalf("Names = %+v, want Alpha then Bravo", names)
	}
}

func TestParser_ReadsUnquotedTokensEscapesAndComments(t *testing.T) {
	root := parse(t, "\xef\xbb\xbfRoot // comment\n{\n\tkey value // trailing\n\t\"quoted\" \"a\\\"b\\\\c\\nd\"\n}")

	if got := root.Find("Root", "key"); got == nil || got.Value != "value" {
		t.Errorf("key = %+v, want value", got)
	}
	if got := root.Find("Root", "quoted"); got == nil || got.Value != "a\"b\\c\nd" {
		t.Errorf("quoted = %+v, want the unescaped string", got)
	}
}

func TestParser_SkipsConditionalsAndIncludes(t *testing.T) {
	root := parse(t, `#base "other.txt"
"Root"
{
	"linux" "1" [$LINUX]
	"Section" [$WINDOWS]
	{
		"k" "v"
	}
}`)

	if got := root.Find("Root", "linux"); got == nil || got.Value != "1" {
		t.Errorf("linux = %+v, want 1", got)
	}
	if got := root.Find("Root", "Section", "k"); got == nil {
		t.Error("Section/k missing")
	}
}

func TestParser_RejectsAnUnclosedSection(t *testing.T) {
	_, err := Parse(`"Root" { "a" "b"`)

	if !errors.Is(err, ErrSyntax) {
		t.Errorf("Parse() = %v, want ErrSyntax", err)
	}
}
