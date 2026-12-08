package sptest

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ampersoftware/sptest/pkg/smx"
	"github.com/ampersoftware/sptest/pkg/sourcemod"
	"github.com/ampersoftware/sptest/pkg/toolchain"
)

//go:embed include/sptest.inc
var includeFiles embed.FS

func newConfig() *config {
	return &config{version: DefaultVersion, mapName: DefaultMap}
}

// config collects the settings from sptest.json and the Options passed in.
type config struct {
	version     string
	includeURLs []string
	includeDirs []string
	gameRoot    string
	mapName     string
	conVars     [][2]string // game convars, in the order given
	server      []sourcemod.Option
}

// setup applies the config file for source, then opts.
func (c *config) setup(source string, opts []Option) error {
	if err := c.discover(filepath.Dir(source)); err != nil {
		return err
	}
	for _, opt := range opts {
		opt(c)
	}
	return nil
}

// discover applies the nearest ConfigFile at or above dir, if there is one.
func (c *config) discover(dir string) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	for {
		path := filepath.Join(dir, ConfigFile)
		if _, statErr := os.Stat(path); statErr == nil {
			return c.load(path)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

// load applies the config file at path. Relative paths in it are relative to
// the file's directory.
func (c *config) load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var file struct {
		Version     string            `json:"version"`
		Includes    []string          `json:"includes"`
		IncludeDirs []string          `json:"includeDirs"`
		GameRoot    string            `json:"gameRoot"`
		Map         string            `json:"map"`
		ConVars     map[string]string `json:"convars"`
	}
	if err = json.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrBadConfig, path, err)
	}
	base := filepath.Dir(path)
	if file.Version != "" {
		c.version = file.Version
	}
	c.includeURLs = append(c.includeURLs, file.Includes...)
	for _, dir := range file.IncludeDirs {
		c.includeDirs = append(c.includeDirs, c.resolve(base, dir))
	}
	if file.GameRoot != "" {
		c.gameRoot = c.resolve(base, file.GameRoot)
	}
	if file.Map != "" {
		c.mapName = file.Map
	}
	for name, value := range file.ConVars {
		c.conVars = append(c.conVars, [2]string{name, value})
	}
	return nil
}

// resolve returns path relative to base unless it is absolute.
func (c *config) resolve(base, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(base, path)
}

// serverOptions returns the options the fake server is built with.
func (c *config) serverOptions() []sourcemod.Option {
	opts := []sourcemod.Option{sourcemod.WithMapName(c.mapName)}
	if c.gameRoot != "" {
		opts = append(opts, sourcemod.WithGameRoot(c.gameRoot))
	}
	return append(opts, c.server...)
}

// compile builds source in a temporary directory and parses the result.
// sptest.inc is on the include path.
func (c *config) compile(source string) (smx.Image, error) {
	if _, err := os.Stat(source); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNoSource, source)
	}
	dir, err := os.MkdirTemp("", "sptest-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	includeDir := filepath.Join(dir, "include")
	if err = c.writeInclude(includeDir); err != nil {
		return nil, err
	}
	includeDirs := append([]string{includeDir}, c.includeDirs...)
	if local := filepath.Join(filepath.Dir(source), "include"); c.isDir(local) {
		includeDirs = append(includeDirs, local)
	}

	tc, err := toolchain.Fetch(c.version)
	if err != nil {
		return nil, err
	}
	for _, url := range c.includeURLs {
		fetched, fetchErr := toolchain.FetchInclude(url)
		if fetchErr != nil {
			return nil, fetchErr
		}
		includeDirs = append(includeDirs, fetched)
	}
	out := filepath.Join(dir, strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))+".smx")
	if err = tc.Compile(source, out, includeDirs...); err != nil {
		return nil, err
	}
	return smx.ParseFile(out)
}

// writeInclude writes sptest.inc into dir.
func (c *config) writeInclude(dir string) error {
	data, err := includeFiles.ReadFile("include/sptest.inc")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "sptest.inc"), data, 0o644)
}

// isDir reports whether path is a directory.
func (c *config) isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
