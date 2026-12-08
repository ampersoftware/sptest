package sptest

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ampersoftware/sptest/pkg/smx"
	"github.com/ampersoftware/sptest/pkg/sourcemod"
)

const (
	testPrefix        = "Test_"
	beforePluginStart = "BeforePluginStart"
)

func newSuite(c *config, source string, image smx.Image) *suite {
	return &suite{c: c, source: source, image: image}
}

// suite is a compiled test file.
type suite struct {
	c      *config
	source string
	image  smx.Image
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

func (s *suite) Run(name string) Result {
	start := time.Now()
	err := s.run(name)
	return Result{Name: name, Err: err, Duration: time.Since(start)}
}

// run runs one test on a fresh server.
func (s *suite) run(name string) error {
	server, err := sourcemod.Load(s.image, s.c.serverOptions()...)
	if err != nil {
		return err
	}
	plugin := server.Plugin()
	natives := newTestNatives(server)
	for native, fn := range natives.bindings() {
		plugin.Bind(native, fn)
	}
	for _, conVar := range s.c.conVars {
		server.AddConVar(conVar[0], conVar[1])
	}

	if _, ok := plugin.Public(beforePluginStart); ok {
		if _, err = plugin.InvokeName(beforePluginStart); err != nil {
			return fmt.Errorf("%s: %w", beforePluginStart, err)
		}
	}
	startErr := server.Start()
	if startErr == nil {
		startErr = server.StartMap(server.MapName())
	}
	_, failed := server.FailState()
	if startErr != nil && !failed {
		return startErr
	}

	errorsBefore := len(server.Errors())
	if _, err = plugin.InvokeName(name); err != nil {
		return err
	}
	if raised := server.Errors()[errorsBefore:]; len(raised) > 0 {
		return errors.Join(raised...) // from hooks the test triggered, such as an event it fired
	}
	if failed && !natives.checkedFailState {
		return errors.Join(fmt.Errorf("the plugin failed while starting"), startErr)
	}
	if message, failedLater := server.FailState(); failedLater && !natives.checkedFailState {
		return fmt.Errorf("the plugin called SetFailState(%q)", message)
	}
	return nil
}
