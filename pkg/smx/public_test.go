package smx

import "testing"

func TestPublic_FunctionNameStripsTheCompilersAddressPrefix(t *testing.T) {
	for name, want := range map[string]string{
		"OnPluginStart": "OnPluginStart",
		".3676.Add":     "Add",
	} {
		if got := newPublic(name, 0).FunctionName(); got != want {
			t.Errorf("FunctionName(%q) = %q, want %q", name, got, want)
		}
	}
}
