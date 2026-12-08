package keyvalues

import "testing"

// parse parses text, failing the test on a syntax error.
func parse(t *testing.T, text string) *Node {
	t.Helper()
	root, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	return root
}
