package sptest

import (
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ampersoftware/sptest/pkg/sourcemod"
	"github.com/ampersoftware/sptest/pkg/vm"
)

// Load compiles the plugin at source and starts it on a fake server the way a
// server loads a plugin at startup: OnPluginStart, then OnMapStart and
// OnConfigsExecuted. Any failure, including a script error, fails the test.
//
// The compiler is downloaded on first use and cached (see toolchain.CacheDir).
// Settings come from the nearest ConfigFile, then opts. An include/ directory
// next to the source is on the include path.
func Load(t testing.TB, source string, opts ...Option) Plugin {
	t.Helper()
	c := newConfig()
	if err := c.setup(source, opts); err != nil {
		t.Fatalf("sptest: %v", err)
	}
	image, _, err := c.compile(source)
	if err != nil {
		t.Fatalf("sptest: %v", err)
	}
	server, err := sourcemod.Load(image, c.serverOptions()...)
	if err != nil {
		t.Fatalf("sptest: loading %s: %v", source, err)
	}
	c.bindNatives(server.Plugin())
	for _, conVar := range c.conVars {
		server.AddConVar(conVar[0], conVar[1])
	}

	p := newPlugin(t, server)
	p.check("OnPluginStart", server.Start())
	p.StartMap(server.MapName())
	return p
}

// Compile compiles a SourcePawn test file: one that includes the plugin
// source and sptest.inc and declares public Test_ functions.
func Compile(source string, opts ...Option) (Suite, error) {
	c := newConfig()
	if err := c.setup(source, opts); err != nil {
		return nil, err
	}
	image, includeDirs, err := c.compile(source)
	if err != nil {
		return nil, err
	}
	s := newSuite(c, source, image, includeDirs)
	if len(s.Tests()) == 0 {
		return nil, fmt.Errorf("%w in %s (declare public void Test_Name())", ErrNoTests, source)
	}
	return s, nil
}

// RunFile compiles a SourcePawn test file and runs each of its Test_
// functions as a subtest of t.
func RunFile(t *testing.T, source string, opts ...Option) {
	t.Helper()
	s, err := Compile(source, opts...)
	if err != nil {
		t.Fatalf("sptest: %v", err)
	}
	for _, name := range s.Tests() {
		t.Run(name, func(t *testing.T) {
			if result := s.Run(name); !result.Passed() {
				t.Fatal(result.Err)
			}
		})
	}
}

// MergeCoverage adds up the coverage of several suites, such as test files
// that include the same plugin, into one report in path order.
func MergeCoverage(reports ...[]FileCoverage) []FileCoverage {
	byPath := map[string]FileCoverage{}
	for _, report := range reports {
		for _, file := range report {
			if existing, ok := byPath[file.Path]; ok {
				file = existing.merge(file)
			}
			byPath[file.Path] = file
		}
	}
	files := make([]FileCoverage, 0, len(byPath))
	for _, path := range slices.Sorted(maps.Keys(byPath)) {
		files = append(files, byPath[path])
	}
	return files
}

// WriteLCOV writes files as an LCOV tracefile, which editors (such as VS
// Code's Coverage Gutters) and CI coverage services read.
func WriteLCOV(w io.Writer, files []FileCoverage) error {
	if _, err := io.WriteString(w, "TN:\n"); err != nil {
		return err
	}
	for _, file := range files {
		if err := file.writeLCOV(w); err != nil {
			return err
		}
	}
	return nil
}

// WithVersion compiles the plugin with SourceMod version (such as "1.11" or
// "1.12"), the newest build of that branch.
func WithVersion(version string) Option {
	return func(c *config) {
		c.version = version
	}
}

// WithIncludeURL downloads third-party .inc files (from a release asset or a
// raw repository URL) onto the include path.
func WithIncludeURL(urls ...string) Option {
	return func(c *config) {
		c.includeURLs = append(c.includeURLs, urls...)
	}
}

// WithIncludeDir adds local directories to the include path.
func WithIncludeDir(dirs ...string) Option {
	return func(c *config) {
		c.includeDirs = append(c.includeDirs, dirs...)
	}
}

// WithGameRoot sets the directory that stands in for addons/sourcemod, where
// the plugin's gamedata/ and configs/ are read from.
func WithGameRoot(dir string) Option {
	return func(c *config) {
		c.gameRoot = dir
	}
}

// WithGame makes the server run the game whose game folder is folder, such as
// "tf" (the default), "cstrike" or "csgo"; sourcemod.Games lists them. The
// game decides what GetEngineVersion, GetGameFolderName and
// GetGameDescription report, which gamedata blocks apply, the tick rate, and
// whether TF2 Tools or CS Tools is loaded.
func WithGame(folder string) Option {
	return func(c *config) {
		c.game = folder
	}
}

// WithMap sets the map the server starts on.
func WithMap(name string) Option {
	return func(c *config) {
		c.mapName = name
	}
}

// WithConVar registers a game convar (one the game defines, such as
// tf_bot_quota) before the plugin starts, so FindConVar finds it.
func WithConVar(name, value string) Option {
	return func(c *config) {
		c.conVars = append(c.conVars, [2]string{name, value})
	}
}

// WithServerOption passes options through to the fake server, such as
// sourcemod.WithMaxClients or sourcemod.WithSeed.
func WithServerOption(opts ...sourcemod.Option) Option {
	return func(c *config) {
		c.server = append(c.server, opts...)
	}
}

// WithNative binds fn to the native called name before the plugin starts,
// replacing the fake server's own binding. It stands in for natives of
// extensions and other plugins the server does not model (SteamWorks,
// Connect, a library plugin's API), or overrides one it does. In a SourcePawn
// test file, SPTest_MockNative and SPTest_StubNative do the same from the test.
func WithNative(name string, fn vm.NativeFunc) Option {
	return func(c *config) {
		c.natives[name] = fn
	}
}

// WriteInclude writes sptest.inc and the extension fakes named (such as
// "tf2items", written as sptest/tf2items.inc) into dir, so editors and spcomp
// outside sptest can resolve #include <sptest> and #include <sptest/...>.
// A name Fakes does not list fails with ErrUnknownFake.
func WriteInclude(dir string, fakes ...string) error {
	return newConfig().writeInclude(dir, fakes)
}

// Fakes returns the names of the extension fakes sptest has, such as
// "tf2items", sorted.
func Fakes() []string {
	names, err := newConfig().fakeNames()
	if err != nil {
		panic(err) // the fakes are embedded, so reading them cannot fail
	}
	return names
}

// DetectFakes returns the fakes (see Fakes) whose include a .sp or .inc file
// under root includes, such as "tf2items" for #include <tf2items>, sorted.
// Hidden directories, node_modules and the skip directories are left out;
// skip the directory the fakes are written to, since the fakes include what
// they stand in for.
func DetectFakes(root string, skip ...string) ([]string, error) {
	abs := make([]string, 0, len(skip))
	for _, dir := range skip {
		path, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		abs = append(abs, path)
	}
	return newIncludeScanner(Fakes(), abs).scan(root)
}
