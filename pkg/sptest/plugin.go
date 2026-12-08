package sptest

import (
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/pkg/sourcemod"
)

func newPlugin(t testing.TB, server sourcemod.Server) *plugin {
	return &plugin{t: t, server: server}
}

// plugin drives a fake server on behalf of a test.
type plugin struct {
	t      testing.TB
	server sourcemod.Server
}

func (p *plugin) T() testing.TB { return p.t }

func (p *plugin) Server() sourcemod.Server { return p.server }

// check fails the test when a server action raised script errors.
func (p *plugin) check(action string, err error) {
	p.t.Helper()
	if err != nil {
		p.t.Fatalf("%s: %v", action, err)
	}
}

func (p *plugin) StartMap(name string) Plugin {
	p.t.Helper()
	p.check("StartMap("+name+")", p.server.StartMap(name))
	return p
}

func (p *plugin) Wait() Plugin {
	p.t.Helper()
	return p.RunFrames(1)
}

func (p *plugin) RunFrames(n int) Plugin {
	p.t.Helper()
	p.check("RunFrames", p.server.RunFrames(n))
	return p
}

func (p *plugin) Advance(seconds float32) Plugin {
	p.t.Helper()
	p.check("Advance", p.server.Advance(seconds))
	return p
}

func (p *plugin) CreateEntity(classname string) int {
	p.t.Helper()
	index, err := p.server.CreateEntity(classname)
	p.check("CreateEntity("+classname+")", err)
	return index
}

func (p *plugin) FireEvent(name string, fields map[string]any) Plugin {
	p.t.Helper()
	p.check("FireEvent("+name+")", p.server.FireEvent(name, fields))
	return p
}

func (p *plugin) SetConVar(name, value string) Plugin {
	p.t.Helper()
	p.check("SetConVar("+name+")", p.server.SetConVar(name, value))
	return p
}

func (p *plugin) AssertEntityExists(classname string) Plugin {
	p.t.Helper()
	if len(p.server.Entities(classname)) == 0 {
		p.t.Errorf("expected an entity %q to exist, found none", classname)
	}
	return p
}

func (p *plugin) AssertEntityDoesntExist(classname string) Plugin {
	p.t.Helper()
	if indexes := p.server.Entities(classname); len(indexes) > 0 {
		p.t.Errorf("expected no entity %q, found %d (indexes %v)", classname, len(indexes), indexes)
	}
	return p
}

func (p *plugin) AssertEntityCount(classname string, n int) Plugin {
	p.t.Helper()
	if count := len(p.server.Entities(classname)); count != n {
		p.t.Errorf("expected %d entities %q, found %d", n, classname, count)
	}
	return p
}

func (p *plugin) AssertConVar(name, value string) Plugin {
	p.t.Helper()
	conVar, ok := p.server.ConVar(name)
	switch {
	case !ok:
		p.t.Errorf("expected convar %q to be %q, but it does not exist", name, value)
	case conVar.String() != value:
		p.t.Errorf("expected convar %q to be %q, got %q", name, value, conVar.String())
	}
	return p
}

func (p *plugin) AssertOutputContains(text string) Plugin {
	p.t.Helper()
	output := p.server.Output()
	for _, line := range output {
		if strings.Contains(line, text) {
			return p
		}
	}
	p.t.Errorf("expected output containing %q, got:\n%s", text, strings.Join(output, "\n"))
	return p
}

func (p *plugin) AssertFailState(text string) Plugin {
	p.t.Helper()
	message, failed := p.server.FailState()
	switch {
	case !failed:
		p.t.Errorf("expected the plugin to fail with %q, but it did not fail", text)
	case !strings.Contains(message, text):
		p.t.Errorf("expected the plugin to fail with %q, got %q", text, message)
	}
	return p
}
