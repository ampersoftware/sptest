package sptest

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ampersoftware/sptest/pkg/sourcemod"
)

func TestConfig_ReadsTheNearestConfigFileAboveTheSource(t *testing.T) {
	path := writeSource(t, "", `{
		"version": "1.11",
		"includes": ["https://example.com/a.inc"],
		"includeDirs": ["include"],
		"gameRoot": "..",
		"map": "pl_upward",
		"convars": {"tf_bot_quota": "0"}
	}`)
	dir := filepath.Dir(path)
	nested := filepath.Join(dir, "scripting", "tests")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	c := newConfig()

	if err := c.setup(filepath.Join(nested, "plugin_test.sp"), []Option{WithMap("cp_dustbowl")}); err != nil {
		t.Fatalf("setup() = %v", err)
	}

	if c.version != "1.11" || c.mapName != "cp_dustbowl" {
		t.Errorf("version, map = %q, %q; want 1.11 and the option's map", c.version, c.mapName)
	}
	if want := filepath.Dir(dir); c.gameRoot != want {
		t.Errorf("gameRoot = %q, want %q", c.gameRoot, want)
	}
	if len(c.includeDirs) != 1 || c.includeDirs[0] != filepath.Join(dir, "include") {
		t.Errorf("includeDirs = %q, want include next to the config", c.includeDirs)
	}
	if len(c.includeURLs) != 1 || len(c.conVars) != 1 || c.conVars[0] != [2]string{"tf_bot_quota", "0"} {
		t.Errorf("includeURLs, conVars = %q, %q", c.includeURLs, c.conVars)
	}
}

func TestConfig_TakesTheGameFromTheFileThenTheEnvironmentThenOptions(t *testing.T) {
	path := writeSource(t, "", `{"game": "cstrike"}`)
	cases := []struct {
		env  string
		opts []Option
		want string
	}{
		{"", nil, "cstrike"},
		{"csgo", nil, "csgo"},
		{"csgo", []Option{WithGame("left4dead2")}, "left4dead2"},
	}
	for _, c := range cases {
		t.Setenv(GameEnv, c.env)
		cfg := newConfig()

		if err := cfg.setup(path, c.opts); err != nil {
			t.Fatalf("setup() = %v", err)
		}

		if cfg.game != c.want {
			t.Errorf("%s=%q: game = %q, want %q", GameEnv, c.env, cfg.game, c.want)
		}
	}
}

func TestConfig_RejectsAnUnknownGame(t *testing.T) {
	path := writeSource(t, "", `{"game": "quake"}`)

	err := newConfig().setup(path, nil)

	if !errors.Is(err, sourcemod.ErrUnknownGame) {
		t.Errorf("setup() = %v, want sourcemod.ErrUnknownGame", err)
	}
}

func TestConfig_RejectsAnInvalidConfigFile(t *testing.T) {
	path := writeSource(t, "", `{ not json`)

	err := newConfig().setup(path, nil)

	if !errors.Is(err, ErrBadConfig) {
		t.Errorf("setup() = %v, want ErrBadConfig", err)
	}
}

func TestConfig_CompileFailsForAMissingSource(t *testing.T) {
	path := writeSource(t, "", "")

	_, _, err := newConfig().compile(filepath.Join(filepath.Dir(path), "missing.sp"))

	if !errors.Is(err, ErrNoSource) {
		t.Errorf("compile() = %v, want ErrNoSource", err)
	}
}

func TestConfig_CompilesWithTheLocalIncludeDirectory(t *testing.T) {
	path := writeSource(t, `
#include <local>
public void OnPluginStart() { Local(); }
`, "")
	include := filepath.Join(filepath.Dir(path), "include")
	if err := os.MkdirAll(include, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(include, "local.inc"), []byte("stock void Local() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, includeDirs, err := newConfig().compile(path)
	if err != nil {
		t.Fatalf("compile() = %v, want the local include found", err)
	}
	if !slices.Contains(includeDirs, include) || len(includeDirs) < 3 {
		t.Errorf("compile() include path = %q, want sptest's, %q and SourceMod's", includeDirs, include)
	}
}
