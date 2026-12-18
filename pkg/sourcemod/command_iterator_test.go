package sourcemod

import "testing"

func TestCommandIterator_WalksTheNamesThenStops(t *testing.T) {
	loadServer(t, ``)
	i := newCommandIterator([]string{"a", "b"})

	if _, ok := i.current(); ok {
		t.Error("current() before next() = ok, want no position")
	}
	for _, want := range []string{"a", "b"} {
		if got, ok := i.next(); !ok || got != want {
			t.Errorf("next() = %q, %t; want %q", got, ok, want)
		}
		if got, ok := i.current(); !ok || got != want {
			t.Errorf("current() = %q, %t; want %q", got, ok, want)
		}
	}
	if _, ok := i.next(); ok {
		t.Error("next() past the end = ok, want false")
	}
	if _, ok := i.current(); ok {
		t.Error("current() past the end = ok, want no position")
	}
}
