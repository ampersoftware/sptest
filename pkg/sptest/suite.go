package sptest

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ampersoftware/sptest/pkg/smx"
	"github.com/ampersoftware/sptest/pkg/sourcemod"
	"github.com/ampersoftware/sptest/pkg/vm"
)

const (
	testPrefix        = "Test_"
	beforePluginStart = "BeforePluginStart"
	// setupPrefix starts the publics the runner calls before BeforePluginStart,
	// in name order: an include such as sptest/tf2attributes.inc declares one
	// to put its fakes in place without the test calling anything.
	setupPrefix = "__sptest_setup_"
	// riskyWarning is the warning a test that passed without asserting anything gets.
	riskyWarning = "risky: the test performed no assertions"
)

func newSuite(c *config, source string, image smx.Image, includeDirs []string) *suite {
	return &suite{c: c, source: source, image: image, includeDirs: includeDirs, coverage: vm.NewCoverage(image)}
}

// suite is a compiled test file.
type suite struct {
	c           *config
	source      string
	image       smx.Image
	includeDirs []string    // the include path the file was compiled with
	coverage    vm.Coverage // every test's run adds up here
}

func (s *suite) Source() string { return s.source }

func (s *suite) Tests() []string {
	var tests []string
	for _, public := range s.image.Publics() {
		if strings.HasPrefix(public.Name, testPrefix) {
			tests = append(tests, public.Name)
		}
	}
	slices.Sort(tests)
	return tests
}

// setups returns the names of the file's setup publics (see setupPrefix), sorted.
func (s *suite) setups() []string {
	var setups []string
	for _, public := range s.image.Publics() {
		if strings.HasPrefix(public.Name, setupPrefix) {
			setups = append(setups, public.Name)
		}
	}
	slices.Sort(setups)
	return setups
}

func (s *suite) Coverage() []FileCoverage {
	byPath := map[string][]vm.LineCoverage{}
	for _, line := range s.coverage.Lines() {
		if path, ok := s.pluginFile(line.File); ok {
			byPath[path] = append(byPath[path], line)
		}
	}
	files := make([]FileCoverage, 0, len(byPath))
	for _, path := range slices.Sorted(maps.Keys(byPath)) {
		files = append(files, newFileCoverage(path, byPath[path]))
	}
	return files
}

// pluginFile returns the absolute path of file, a source file named in the
// debug info, and whether it is the plugin's own: neither the test file nor a
// file found on the include path.
func (s *suite) pluginFile(file string) (string, bool) {
	if file == "" {
		return "", false
	}
	path, err := filepath.Abs(file)
	if err != nil {
		return "", false
	}
	if source, sourceErr := filepath.Abs(s.source); sourceErr == nil && s.within(source, path) {
		return "", false
	}
	for _, dir := range s.includeDirs {
		if s.within(dir, path) {
			return "", false
		}
	}
	return path, true
}

// within reports whether path is base or lies under it.
func (s *suite) within(base, path string) bool {
	rel, err := filepath.Rel(base, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (s *suite) Run(name string) Result {
	start := time.Now()
	natives, err := s.run(name)
	result := Result{Name: name, Err: err, Duration: time.Since(start)}
	if natives != nil && natives.skipped {
		result.Err, result.Skipped, result.SkipReason = nil, true, natives.skipReason
		return result
	}
	if natives != nil {
		result.Warnings = natives.warnings
		if err == nil && natives.assertions == 0 {
			result.Warnings = append(result.Warnings, riskyWarning)
		}
	}
	return result
}

// run runs one test on a fresh server and returns the natives it ran with,
// which hold its assertions and warnings, or nil when the server did not load.
func (s *suite) run(name string) (*testNatives, error) {
	server, err := sourcemod.Load(s.image, s.c.serverOptions()...)
	if err != nil {
		return nil, err
	}
	plugin := server.Plugin()
	plugin.SetCoverage(s.coverage)
	natives := newTestNatives(server)
	for native, fn := range natives.bindings() {
		plugin.Bind(native, fn)
	}
	s.c.bindNatives(plugin)
	for _, conVar := range s.c.conVars {
		server.AddConVar(conVar[0], conVar[1])
	}

	for _, setup := range s.setups() {
		if _, err = plugin.InvokeName(setup); err != nil {
			return natives, fmt.Errorf("%s: %w", setup, err)
		}
	}
	if _, ok := plugin.Public(beforePluginStart); ok {
		if _, err = plugin.InvokeName(beforePluginStart); err != nil {
			return natives, fmt.Errorf("%s: %w", beforePluginStart, err)
		}
	}
	startErr := server.Start()
	if startErr == nil {
		startErr = server.StartMap(server.MapName())
	}
	_, failed := server.FailState()
	if startErr != nil && !failed {
		return natives, startErr
	}

	errorsBefore := len(server.Errors())
	if _, err = plugin.InvokeName(name); err != nil {
		return natives, err
	}
	if raised := server.Errors()[errorsBefore:]; len(raised) > 0 {
		return natives, errors.Join(raised...) // from hooks the test triggered, such as an event it fired
	}
	if failed && !natives.checkedFailState {
		return natives, errors.Join(fmt.Errorf("the plugin failed while starting"), startErr)
	}
	if message, failedLater := server.FailState(); failedLater && !natives.checkedFailState {
		return natives, fmt.Errorf("the plugin called SetFailState(%q)", message)
	}
	return natives, nil
}
