package sourcemod

import "testing"

func TestPluginIterator_FindsExactlyOnePlugin(t *testing.T) {
	it := newPluginIterator()

	if !it.more() || !it.next() || it.more() || it.next() || it.next() {
		t.Error("the iterator did not find exactly one plugin")
	}
}
