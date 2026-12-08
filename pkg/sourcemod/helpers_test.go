package sourcemod

import (
	"path/filepath"
	"testing"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func TestLoad_AppliesTheOptions(t *testing.T) {
	s := loadServer(t, ``, WithGameRoot("relative"), WithMaxClients(10), WithMapName("pl_upward"))

	if !filepath.IsAbs(s.gameRoot) || filepath.Base(s.gameRoot) != "relative" {
		t.Errorf("gameRoot = %q, want it made absolute", s.gameRoot)
	}
	if s.maxClients != 10 || s.entities.firstFree != 11 {
		t.Errorf("maxClients = %d, firstFree = %d; want 10, 11", s.maxClients, s.entities.firstFree)
	}
	if s.MapName() != "pl_upward" {
		t.Errorf("MapName() = %q, want pl_upward", s.MapName())
	}
}

func TestFormat_FormatsANativesArguments(t *testing.T) {
	s := loadServer(t, `
native void Show(const char[] format, any ...);
public void OnPluginStart() { Show("%s has %d", "sentry", 3); }
`)
	var got string
	s.plugin.Bind("Show", func(c vm.Call) int32 {
		got = Format(c, 1)
		return 0
	})

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got != "sentry has 3" {
		t.Errorf("Format() = %q, want %q", got, "sentry has 3")
	}
}
