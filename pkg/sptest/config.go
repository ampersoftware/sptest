package sptest

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ampersoftware/sptest/internal/toolchain"
	"github.com/ampersoftware/sptest/pkg/smx"
	"github.com/ampersoftware/sptest/pkg/sourcemod"
	"github.com/ampersoftware/sptest/pkg/vm"
)

//go:embed include
var includeFiles embed.FS

func newConfig() *config {
	return &config{version: DefaultVersion, mapName: DefaultMap, game: sourcemod.DefaultGame,
		natives: map[string]vm.NativeFunc{}}
}

// config collects the settings from sptest.json and the Options passed in.
type config struct {
	version     string
	includeURLs []string
	includeDirs []string
	gameRoot    string
	mapName     string
	game        string      // game folder of the game the server runs
	conVars     [][2]string // game convars, in the order given
	server      []sourcemod.Option
	natives     map[string]vm.NativeFunc // fakes from WithNative, by native name
}

// setup applies the config file for source, then the GameEnv variable, then
// opts, and checks the game is one the server can run.
func (c *config) setup(source string, opts []Option) error {
	if err := c.discover(filepath.Dir(source)); err != nil {
		return err
	}
	if game := os.Getenv(GameEnv); game != "" {
		c.game = game
	}
	for _, opt := range opts {
		opt(c)
	}
	if !slices.Contains(sourcemod.Games(), strings.ToLower(c.game)) {
		return fmt.Errorf("%w: %q (supported: %s)", sourcemod.ErrUnknownGame, c.game, strings.Join(sourcemod.Games(), ", "))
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
		Game        string            `json:"game"`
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
	if file.Game != "" {
		c.game = file.Game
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
	opts := []sourcemod.Option{sourcemod.WithGame(c.game), sourcemod.WithMapName(c.mapName)}
	if c.gameRoot != "" {
		opts = append(opts, sourcemod.WithGameRoot(c.gameRoot))
	}
	return append(opts, c.server...)
}

// bindNatives binds the fakes WithNative gave to plugin, over the server's own natives.
func (c *config) bindNatives(plugin vm.Plugin) {
	for name, fn := range c.natives {
		plugin.Bind(name, fn)
	}
}

// compile builds source in a temporary directory and parses the result,
// returning it with every directory that was on the include path. sptest.inc
// is on the include path.
func (c *config) compile(source string) (smx.Image, []string, error) {
	if _, err := os.Stat(source); err != nil {
		return nil, nil, fmt.Errorf("%w: %s", ErrNoSource, source)
	}
	dir, err := os.MkdirTemp("", "sptest-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)

	includeDir := filepath.Join(dir, "include")
	fakes, err := c.fakeNames()
	if err != nil {
		return nil, nil, err
	}
	if err = c.writeInclude(includeDir, fakes); err != nil {
		return nil, nil, err
	}
	includeDirs := append([]string{includeDir}, c.includeDirs...)
	if local := filepath.Join(filepath.Dir(source), "include"); c.isDir(local) {
		includeDirs = append(includeDirs, local)
	}

	tc, err := toolchain.Fetch(c.version)
	if err != nil {
		return nil, nil, err
	}
	for _, url := range c.includeURLs {
		fetched, fetchErr := toolchain.FetchInclude(url)
		if fetchErr != nil {
			return nil, nil, fetchErr
		}
		includeDirs = append(includeDirs, fetched)
	}
	out := filepath.Join(dir, strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))+".smx")
	if err = tc.Compile(source, out, includeDirs...); err != nil {
		return nil, nil, err
	}
	image, err := smx.ParseFile(out)
	if err != nil {
		return nil, nil, err
	}
	return image, append(includeDirs, tc.IncludeDir()), nil
}

// writeInclude writes sptest.inc and the fakes named (under sptest/) into dir.
func (c *config) writeInclude(dir string, fakes []string) error {
	known, err := c.fakeNames()
	if err != nil {
		return err
	}
	files := []string{"sptest.inc"}
	for _, fake := range fakes {
		if !slices.Contains(known, fake) {
			return fmt.Errorf("%w: %s (there are %s)", ErrUnknownFake, fake, strings.Join(known, ", "))
		}
		files = append(files, "sptest/"+fake+".inc")
	}
	for _, file := range files {
		data, readErr := includeFiles.ReadFile("include/" + file)
		if readErr != nil {
			return readErr
		}
		target := filepath.Join(dir, filepath.FromSlash(file))
		if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err = os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// fakeNames returns the names of the fakes under include/sptest, such as "tf2items", sorted.
func (c *config) fakeNames() ([]string, error) {
	entries, err := fs.ReadDir(includeFiles, "include/sptest")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), ".inc"); ok && !entry.IsDir() {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names, nil
}

// isDir reports whether path is a directory.
func (c *config) isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
