package sourcemod

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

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

func TestLoad_AppliesThePluginClockCommandLineAndMapCycleOptions(t *testing.T) {
	at := time.Date(2030, time.June, 1, 12, 0, 0, 0, time.UTC)
	s := loadServer(t, ``, WithPluginFile("custom/tool.smx"), WithTime(at),
		WithCommandLine("srcds -game tf"), WithMapCycle("cp_badlands", "pl_upward"))

	if s.pluginFile != "custom/tool.smx" {
		t.Errorf("pluginFile = %q, want custom/tool.smx", s.pluginFile)
	}
	if !s.Time().Equal(at) {
		t.Errorf("Time() = %v, want %v", s.Time(), at)
	}
	if s.CommandLine() != "srcds -game tf" {
		t.Errorf("CommandLine() = %q, want srcds -game tf", s.CommandLine())
	}
	if got := s.MapCycle(); !slices.Equal(got, []string{"cp_badlands", "pl_upward"}) {
		t.Errorf("MapCycle() = %q, want cp_badlands, pl_upward", got)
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
