package sourcemod

import (
	"errors"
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

func TestWithGame_RunsTheGame(t *testing.T) {
	s := loadServer(t, ``, WithGame("CSGO"))

	if s.Game() != "csgo" || s.TickInterval() != 0.015625 {
		t.Errorf("Game() = %q, TickInterval() = %v; want csgo, 0.015625", s.Game(), s.TickInterval())
	}
	if want := "./srcds_linux -game csgo -console +maxplayers 24 +map unknown"; s.CommandLine() != want {
		t.Errorf("CommandLine() = %q, want %q", s.CommandLine(), want)
	}
}

func TestWithGame_KeepsACommandLineSetBeforeIt(t *testing.T) {
	s := loadServer(t, ``, WithCommandLine("srcds -tickrate 128"), WithGame("cstrike"))

	if s.CommandLine() != "srcds -tickrate 128" {
		t.Errorf("CommandLine() = %q, want the one WithCommandLine set", s.CommandLine())
	}
}

func TestLoad_FailsForAnUnknownGame(t *testing.T) {
	image := loadServer(t, ``).plugin.Image()

	if _, err := Load(image, WithGame("quake")); !errors.Is(err, ErrUnknownGame) {
		t.Errorf("Load() = %v, want ErrUnknownGame", err)
	}
	if _, err := Load(image, WithGame("quake"), WithGame("tf")); err != nil {
		t.Errorf("Load() with a later known game = %v, want nil", err)
	}
}

func TestGames_ListsEveryGameSorted(t *testing.T) {
	got := Games()

	if !slices.IsSorted(got) || len(got) != len(games) {
		t.Errorf("Games() = %q, want every game folder, sorted", got)
	}
	for _, folder := range []string{"tf", "cstrike", "csgo", "dod", "hl2mp", "left4dead", "left4dead2"} {
		if !slices.Contains(got, folder) {
			t.Errorf("Games() = %q, missing %s", got, folder)
		}
	}
}

func TestNewMessage_BuildsAMessageLikeTheServerRecords(t *testing.T) {
	m := NewMessage(2, MessageChat, "hi")

	if m.Client != 2 || m.Dest != MessageChat || m.Text != "hi" {
		t.Errorf("NewMessage() = %+v, want chat #2: hi", m)
	}
}
