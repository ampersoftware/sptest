package sourcemod

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newServer() *server {
	s := &server{
		handles:    newHandleTable(),
		entities:   newEntityList(DefaultMaxClients),
		conVars:    map[string]*conVar{},
		events:     map[string][]*eventHook{},
		commands:   map[string]*command{},
		listeners:  map[string][]vm.FuncID{},
		maxClients: DefaultMaxClients,
		mapName:    "unknown",
		random:     rand.New(rand.NewPCG(1, 2)),
	}
	s.formatter = newFormatter(s)
	return s
}

// server is the fake SourceMod server.
type server struct {
	plugin    vm.Plugin
	handles   *handleTable
	entities  *entityList
	conVars   map[string]*conVar // by lower-cased name
	events    map[string][]*eventHook
	timers    []*timer
	commands  map[string]*command
	listeners map[string][]vm.FuncID // command listeners by lower-cased command, "" for all
	sdkCall   *sdkCall               // call being prepared between StartPrepSDKCall and EndPrepSDKCall
	variant   string                 // value set by SetVariant* for the next AcceptEntityInput
	formatter *formatter

	gameRoot   string // directory standing in for addons/sourcemod
	maxClients int
	mapName    string
	gameTime   float32
	random     *rand.Rand

	output    []string
	errors    []error
	pending   []error // errors raised during the current host action
	failState string
	failed    bool
}

// natives returns every native the server implements.
func (s *server) natives() map[string]vm.NativeFunc {
	natives := map[string]vm.NativeFunc{}
	for _, group := range []map[string]vm.NativeFunc{
		newCoreNatives(s).bindings(),
		newClientNatives(s).bindings(),
		newEntityNatives(s).bindings(),
		newConVarNatives(s).bindings(),
		newTimerNatives(s).bindings(),
		newEventNatives(s).bindings(),
		newCommandNatives(s).bindings(),
		newGameDataNatives(s).bindings(),
		newKeyValuesNatives(s).bindings(),
		newArrayListNatives(s).bindings(),
	} {
		for name, fn := range group {
			natives[name] = fn
		}
	}
	return natives
}

// attach loads the plugin's runtime state once the VM has loaded it.
func (s *server) attach(plugin vm.Plugin) {
	s.plugin = plugin
	if address, ok := plugin.Pubvar("MaxClients"); ok {
		plugin.WriteCell(address, int32(s.maxClients))
	}
}

func (s *server) Plugin() vm.Plugin { return s.plugin }

func (s *server) Start() error {
	return s.action(func() {
		s.forward("OnPluginStart")
		s.forward("OnAllPluginsLoaded")
	})
}

func (s *server) StartMap(name string) error {
	return s.action(func() {
		s.mapName = name
		s.timers = slices.DeleteFunc(s.timers, func(t *timer) bool {
			if t.flags&timerFlagNoMapChange == 0 {
				return false
			}
			s.handles.free(t.handle)
			return true
		})
		s.forward("OnMapStart")
		s.forward("OnAutoConfigsBuffered")
		s.forward("OnConfigsExecuted")
	})
}

func (s *server) MapName() string { return s.mapName }

func (s *server) RunFrames(n int) error {
	return s.action(func() {
		for range n {
			s.runFrame()
		}
	})
}

func (s *server) Advance(seconds float32) error {
	return s.RunFrames(int(math.Ceil(float64(seconds / TickInterval))))
}

func (s *server) GameTime() float32 { return s.gameTime }

// runFrame advances one frame.
func (s *server) runFrame() {
	s.gameTime += TickInterval
	for _, t := range slices.Clone(s.timers) {
		if !t.killed && t.next <= s.gameTime {
			s.fireTimer(t)
		}
	}
	s.forward("OnGameFrame")
	for _, index := range s.entities.pendingRemoval() {
		s.forward("OnEntityDestroyed", int32(index))
		s.entities.delete(index)
	}
}

func (s *server) CreateEntity(classname string) (int, error) {
	index := -1
	err := s.action(func() {
		index = s.createEntity(classname)
	})
	if index < 0 && err == nil {
		err = ErrNoFreeEdict
	}
	return index, err
}

// createEntity adds an entity and fires OnEntityCreated. It returns -1 when
// the entity table is full.
func (s *server) createEntity(classname string) int {
	ent := s.entities.create(classname)
	if ent == nil {
		return -1
	}
	s.forward("OnEntityCreated", int32(ent.index), classname)
	return ent.index
}

func (s *server) IsValidEntity(index int) bool { return s.entities.get(index) != nil }

func (s *server) EntityClassname(index int) string {
	if ent := s.entities.get(index); ent != nil {
		return ent.classname
	}
	return ""
}

func (s *server) Entities(classname string) []int { return s.entities.byClassname(classname) }

func (s *server) ConVar(name string) (ConVar, bool) {
	cv, ok := s.conVars[strings.ToLower(name)]
	if !ok {
		return nil, false
	}
	return cv, true
}

func (s *server) AddConVar(name, value string) ConVar {
	return s.registerConVar(name, value, "", 0)
}

func (s *server) SetConVar(name, value string) error {
	conVar, ok := s.conVars[strings.ToLower(name)]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNoConVar, name)
	}
	return s.action(func() {
		conVar.SetString(value)
	})
}

// registerConVar returns the convar called name, creating it with value as
// its default if it does not exist.
func (s *server) registerConVar(name, value, description string, flags int32) *conVar {
	key := strings.ToLower(name)
	if cv, ok := s.conVars[key]; ok {
		return cv
	}
	cv := newConVar(s, name, value, description, flags)
	cv.handle = s.handles.alloc(cv)
	s.conVars[key] = cv
	return cv
}

func (s *server) FireEvent(name string, fields map[string]any) error {
	return s.action(func() {
		s.fireEvent(name, fields)
	})
}

// fireEvent fires a new event with the given fields.
func (s *server) fireEvent(name string, fields map[string]any) {
	e := newEvent(name, fields)
	s.dispatchEvent(e, s.handles.alloc(e))
}

// dispatchEvent runs an event's pre hooks, which can block it by returning
// Plugin_Handled or higher, then its post hooks, and closes its handle.
func (s *server) dispatchEvent(e *event, handle int32) {
	defer s.handles.free(handle)
	hooks := slices.Clone(s.events[strings.ToLower(e.name)])
	for _, hook := range hooks {
		if hook.mode == eventHookModePre && s.call(hook.callback, handle, e.name, e.dontBroadcast) >= pluginHandled {
			return
		}
	}
	for _, hook := range hooks {
		switch hook.mode {
		case eventHookModePost:
			s.call(hook.callback, handle, e.name, e.dontBroadcast)
		case eventHookModePostNoCopy:
			s.call(hook.callback, int32(0), e.name, e.dontBroadcast)
		}
	}
}

// fireTimer runs a timer's callback, then reschedules a repeating timer
// unless it returned Plugin_Stop, and kills every other one.
func (s *server) fireTimer(t *timer) {
	result := s.call(t.callback, t.handle, t.data)
	if t.killed {
		return
	}
	if t.flags&timerRepeat != 0 && result != pluginStop {
		t.next += t.interval
		return
	}
	s.killTimer(t)
}

// killTimer stops a timer and closes its handle, and its data handle when the
// timer was created with TIMER_DATA_HNDL_CLOSE.
func (s *server) killTimer(t *timer) {
	if t.killed {
		return
	}
	t.killed = true
	s.handles.free(t.handle)
	if t.flags&timerDataHandleClose != 0 {
		s.closeHandle(t.data)
	}
	s.timers = slices.DeleteFunc(s.timers, func(other *timer) bool { return other == t })
}

// closeHandle closes handle. Closing a timer kills it; closing null or an
// already closed handle does nothing.
func (s *server) closeHandle(handle int32) {
	object, ok := s.handles.lookup(handle)
	if !ok {
		return
	}
	switch closing := object.(type) {
	case *timer:
		s.killTimer(closing)
		return
	case *conVar:
		return // convars live as long as the server
	}
	s.handles.free(handle)
}

func (s *server) Output() []string { return slices.Clone(s.output) }

func (s *server) Errors() []error { return slices.Clone(s.errors) }

func (s *server) FailState() (string, bool) { return s.failState, s.failed }

// action runs host-driven work and returns the script errors it raised.
func (s *server) action(work func()) error {
	s.pending = nil
	if s.failed {
		return fmt.Errorf("%w: %s", ErrPluginFailed, s.failState)
	}
	work()
	return errors.Join(s.pending...)
}

// report records a script error raised by a callback. Like SourceMod, the
// server logs it and carries on.
func (s *server) report(err error) {
	s.errors = append(s.errors, err)
	s.pending = append(s.pending, err)
}

// forward calls the public function name if the plugin defines it.
func (s *server) forward(name string, args ...any) int32 {
	fn, ok := s.plugin.Public(name)
	if !ok {
		return 0
	}
	return s.call(fn, args...)
}

// call invokes a plugin callback, reporting a script error instead of returning it.
func (s *server) call(fn vm.FuncID, args ...any) int32 {
	if s.failed {
		return 0
	}
	result, err := s.plugin.Invoke(fn, args...)
	if err != nil {
		s.report(fmt.Errorf("%s: %w", s.plugin.FuncName(fn), err))
	}
	return result
}

// print records a line of server output.
func (s *server) print(line string) {
	s.output = append(s.output, line)
}
