package sourcemod

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ampersoftware/sptest/pkg/vm"
)

const (
	// firstUserID is the userid of the first client to connect.
	firstUserID int32 = 2
	// defaultSeed seeds the random number generator unless WithSeed changes it.
	defaultSeed uint64 = 1
	// rejectMessageCells is the size of OnClientConnect's rejectmsg buffer (255 bytes).
	rejectMessageCells = 64
	// loadErrorCells is the size of AskPluginLoad2's error buffer (256 bytes).
	loadErrorCells = 64
	// extensionFileOffset and extensionRequiredOffset are the byte offsets of
	// the file and required fields of an Extension public variable, which
	// holds name, file, autoload and required in that order.
	extensionFileOffset     = 4
	extensionRequiredOffset = 12
	// canTestFeatures is the library SourceMod registers so plugins can tell
	// GetFeatureStatus works.
	canTestFeatures = "__CanTestFeatures__"

	// timeLimitConVar is the game convar that ends the map after that many minutes.
	timeLimitConVar = "mp_timelimit"

	// APLRes values.
	aplSuccess int32 = 0

	// SDKHookType values.
	sdkHookOnTakeDamage          int32 = 2
	sdkHookOnTakeDamagePost      int32 = 3
	sdkHookOnTakeDamageAlive     int32 = 41
	sdkHookOnTakeDamageAlivePost int32 = 42

	// pluginChanged is Plugin_Changed: a hook changed its by-reference arguments.
	pluginChanged int32 = 1

	// ReplySource values.
	replyToConsole int32 = 0
	replyToChat    int32 = 1

	// publicChatTrigger and silentChatTrigger start a chat message that runs
	// a command; the silent one hides the message.
	publicChatTrigger = "!"
	silentChatTrigger = "/"

	// HookMode values.
	hookModePre  int32 = 0
	hookModePost int32 = 1

	// m_lifeState values.
	lifeAlive int32 = 0
	lifeDead  int32 = 2
)

// defaultClock is the time the server's clock shows when it starts, unless
// WithTime changes it.
var defaultClock = time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)

func newServer() *server {
	s := &server{
		handles:        newHandleTable(),
		entities:       newEntityList(DefaultMaxClients),
		conVars:        map[string]*conVar{},
		events:         map[string][]*eventHook{},
		commands:       map[string]*command{},
		listeners:      map[string][]vm.FuncID{},
		clients:        map[int]*client{},
		nextUserID:     firstUserID,
		items:          map[int32]*itemDefinition{},
		libraries:      map[string]bool{canTestFeatures: true},
		memory:         newAddressSpace(),
		detours:        map[string]*dynamicHook{},
		dynamicNatives: map[string]vm.FuncID{},
		maxClients:     DefaultMaxClients,
		precached:      map[string]map[string]int32{},
		teamScores:     map[int32]int32{},
		mapName:        "unknown",
		pluginFile:     "plugin.smx",
		clock:          defaultClock,
		game:           games[DefaultGame],
	}
	s.commandLine = s.game.commandLine()
	s.SetSeed(defaultSeed)
	s.urandom = rand.New(rand.NewPCG(defaultSeed, defaultSeed))
	s.formatter = newFormatter(s)
	s.registerConVar(timeLimitConVar, "0", "game time per map in minutes", 0)
	return s
}

// server is the fake SourceMod server.
type server struct {
	plugin     vm.Plugin
	pluginFile string // the plugin's file name, relative to the plugins folder
	self       int32  // the plugin's own Handle
	handles    *handleTable
	entities   *entityList
	conVars    map[string]*conVar // by lower-cased name
	events     map[string][]*eventHook
	timers     []*timer
	commands   map[string]*command
	listeners  map[string][]vm.FuncID // command listeners by lower-cased command, "" for all
	sdkCall    *sdkCall               // call being prepared between StartPrepSDKCall and EndPrepSDKCall
	variant    string                 // value set by SetVariant* for the next AcceptEntityInput
	formatter  *formatter

	clients        map[int]*client // connected clients by slot
	nextUserID     int32
	nextSerial     int32         // connections so far, which make up client serials
	command        []string      // arguments of the command running, [0] being its name
	replySource    int32         // where ReplyToCommand sends replies to a client
	chatTrigger    bool          // a chat message that runs a command is being handled
	queued         []string      // ServerCommand lines waiting for the next frame
	frameActions   []frameAction // RequestFrame callbacks waiting for the next frame
	items          map[int32]*itemDefinition
	libraries      map[string]bool // libraries loaded plugins and extensions registered, by name
	memory         *addressSpace
	detours        map[string]*dynamicHook // DynamicDetours by gamedata function, the latest created
	dynamicNatives map[string]vm.FuncID    // natives the plugin created, by name
	calls          []string
	queries        []*conVarQuery              // QueryClientConVar queries waiting for the next frame
	precached      map[string]map[string]int32 // precache table indexes by table, then name; a new map clears them
	nextCookie     int32
	teamScores     map[int32]int32 // Counter-Strike team scores, by team

	game        *game  // the game the server runs
	unknownGame string // a game folder WithGame was given that is not a known game, which fails Load
	gameRoot    string // directory standing in for addons/sourcemod
	maxClients  int
	mapName     string
	mapRunning  bool    // a map has started, so changing map ends it first
	mapStarted  float32 // game time the current map started at
	mapCycle    []string
	cycleSerial int32 // changes whenever the map cycle does, for ReadMapList
	gameTime    float32
	frames      int64     // frames run since the server started
	clock       time.Time // the time when gameTime was 0
	commandLine string
	random      *rand.Rand
	urandom     *rand.Rand // behind GetURandomInt and GetURandomFloat
	seed        uint64
	forced      []int32   // values the next GetRandomInt calls return
	forcedF     []float32 // values the next GetRandomFloat calls return

	output    []string
	messages  []Message
	errors    []error
	pending   []error // errors raised during the current host action
	failState string
	failed    bool
	started   bool // the plugin agreed to load and OnPluginStart ran
}

// natives returns every native the server implements.
func (s *server) natives() map[string]vm.NativeFunc {
	natives := map[string]vm.NativeFunc{}
	for _, group := range []map[string]vm.NativeFunc{
		newCoreNatives(s).bindings(),
		newStringNatives(s).bindings(),
		newVectorNatives(s).bindings(),
		newClientNatives(s).bindings(),
		newEntityNatives(s).bindings(),
		newEntityDataNatives(s).bindings(),
		newConVarNatives(s).bindings(),
		newTimerNatives(s).bindings(),
		newEventNatives(s).bindings(),
		newCommandNatives(s).bindings(),
		newGameDataNatives(s).bindings(),
		newDynamicHookNatives(s).bindings(),
		newMemoryNatives(s).bindings(),
		newKeyValuesNatives(s).bindings(),
		newArrayListNatives(s).bindings(),
		newArrayStackNatives(s).bindings(),
		newStringMapNatives(s).bindings(),
		newDataPackNatives(s).bindings(),
		newSortingNatives(s).bindings(),
		newFunctionNatives(s).bindings(),
		newDynamicNatives(s).bindings(),
		newTimeNatives(s).bindings(),
		newCommandLineNatives(s).bindings(),
		newHalfLifeNatives(s).bindings(),
		newPluginNatives(s).bindings(),
	} {
		maps.Copy(natives, group)
	}
	switch s.game.extension() {
	case gameExtensionTF2:
		maps.Copy(natives, newTF2Natives(s).bindings())
	case gameExtensionCStrike:
		maps.Copy(natives, newCStrikeNatives(s).bindings())
	}
	return natives
}

// attach loads the plugin's runtime state once the VM has loaded it.
func (s *server) attach(plugin vm.Plugin) {
	s.plugin = plugin
	s.self = s.handles.alloc(newPluginIdentity(s.pluginFile))
	if address, ok := plugin.Pubvar("MaxClients"); ok {
		plugin.WriteCell(address, int32(s.maxClients))
	}
}

func (s *server) Plugin() vm.Plugin { return s.plugin }

// Start loads the plugin the way SourceMod does: AskPluginLoad2 (which can
// refuse to load), OnPluginStart, OnLibraryAdded for every library, then
// OnAllPluginsLoaded.
func (s *server) Start() error {
	return s.action(func() {
		if !s.extensionsLoaded() || !s.askPluginLoad() {
			return
		}
		s.started = true
		s.forward("OnPluginStart")
		for _, name := range slices.Sorted(maps.Keys(s.libraries)) {
			s.forward("OnLibraryAdded", name)
		}
		s.forward("OnAllPluginsLoaded")
	})
}

// extensionsLoaded reports whether the game extensions the plugin requires
// are loaded on this game, failing the plugin as SourceMod does when one is
// not: a plugin that requires TF2 Tools does not load on Counter-Strike.
// Extensions other than the game extensions are left to the natives they bind.
func (s *server) extensionsLoaded() bool {
	for _, pubvar := range s.plugin.Image().Pubvars() {
		if !strings.HasPrefix(pubvar.Name, "__ext_") {
			continue
		}
		address, _ := s.plugin.Pubvar(pubvar.Name)
		name := s.plugin.ReadString(s.plugin.ReadCell(address))
		file := s.plugin.ReadString(s.plugin.ReadCell(address + extensionFileOffset))
		if s.plugin.ReadCell(address+extensionRequiredOffset) != 0 && s.game.lacksExtension(file) {
			s.failState, s.failed = fmt.Sprintf("Required extension \"%s\" file(\"%s\") not running", name, file), true
			s.report(fmt.Errorf("%w: %s", ErrPluginFailed, s.failState))
			return false
		}
	}
	return true
}

// askPluginLoad runs AskPluginLoad2 (or the older AskPluginLoad) and reports
// whether the plugin agreed to load; when it refused, the plugin fails with
// the error it gave.
func (s *server) askPluginLoad() bool {
	message := make([]int32, loadErrorCells)
	loaded := true
	if fn, ok := s.plugin.Public("AskPluginLoad2"); ok {
		loaded = s.call(fn, s.self, false, message, int32(loadErrorCells*4)) == aplSuccess
	} else if fn, ok = s.plugin.Public("AskPluginLoad"); ok {
		loaded = s.call(fn, s.self, false, message, int32(loadErrorCells*4)) != 0
	}
	if !loaded {
		s.failState, s.failed = s.cellString(message), true
		s.report(fmt.Errorf("%w: the plugin refused to load: %s", ErrPluginFailed, s.failState))
	}
	return loaded
}

// pluginArg checks Handle argument i names the plugin: INVALID_HANDLE for the
// calling plugin, or a handle to it, raising an error for anything else.
func (s *server) pluginArg(c vm.Call, i int) {
	if handle := c.Arg(i); handle != 0 {
		if _, ok := s.handles.get(c, i).(*pluginIdentity); !ok {
			c.Throw("handle %x is not a plugin", handle)
		}
	}
}

func (s *server) StartMap(name string) error {
	return s.action(func() {
		if s.mapRunning {
			s.forward("OnMapEnd")
		}
		s.mapName = name
		s.mapRunning, s.mapStarted = true, s.gameTime
		s.precached = map[string]map[string]int32{}
		s.timers = slices.DeleteFunc(s.timers, func(t *timer) bool {
			if t.flags&timerFlagNoMapChange == 0 {
				return false
			}
			s.handles.free(t.handle)
			return true
		})
		s.forward("OnMapInit", name)
		s.forward("OnMapStart")
		s.forward("OnAutoConfigsBuffered")
		s.forward("OnConfigsExecuted")
	})
}

func (s *server) MapName() string { return s.mapName }

func (s *server) GameDataAddress(name string) int32 {
	return int32(s.memory.symbol(gameDataAddressPrefix + name))
}

func (s *server) GameDataSignature(name string) int32 {
	return int32(s.memory.symbol(gameDataSignaturePrefix + name))
}

func (s *server) SetMapCycle(maps []string) {
	s.mapCycle = slices.Clone(maps)
	s.cycleSerial++
}

func (s *server) MapCycle() []string { return slices.Clone(s.mapCycle) }

func (s *server) SetTime(t time.Time) { s.clock = t.Add(-s.elapsed()) }

func (s *server) Time() time.Time { return s.clock.Add(s.elapsed()).UTC().Truncate(time.Second) }

// elapsed returns the time the frames run so far took, counted exactly
// rather than from the float game time.
func (s *server) elapsed() time.Duration {
	return time.Duration(s.frames) * time.Duration(math.Round(float64(s.game.tickInterval)*float64(time.Second)))
}

func (s *server) SetCommandLine(line string) { s.commandLine = line }

func (s *server) CommandLine() string { return s.commandLine }

// timeLimit returns mp_timelimit.
func (s *server) timeLimit() *conVar {
	return s.conVars[timeLimitConVar]
}

func (s *server) RunFrames(n int) error {
	return s.action(func() {
		for range n {
			s.runFrame()
		}
	})
}

func (s *server) Advance(seconds float32) error {
	return s.RunFrames(int(math.Ceil(float64(seconds / s.game.tickInterval))))
}

func (s *server) GameTime() float32 { return s.gameTime }

func (s *server) Game() string { return s.game.folder }

func (s *server) TickInterval() float32 { return s.game.tickInterval }

// runFrame advances one frame: queued server commands run, then RequestFrame
// callbacks, then due timers, then clients answer convar queries, then OnGameFrame; kicked clients disconnect and removed entities are
// deleted at the end.
func (s *server) runFrame() {
	s.gameTime += s.game.tickInterval
	s.frames++
	s.executeQueued()
	actions := s.frameActions
	s.frameActions = nil
	for _, action := range actions {
		s.call(action.callback, action.data)
	}
	for _, t := range slices.Clone(s.timers) {
		if !t.killed && t.next <= s.gameTime {
			s.fireTimer(t)
		}
	}
	queries := s.queries
	s.queries = nil
	for _, query := range queries {
		if cl := s.clients[query.client]; cl != nil {
			query.answer(s, cl)
		}
	}
	s.forward("OnGameFrame")
	for _, index := range slices.Sorted(maps.Keys(s.clients)) {
		if s.clients[index].kicking {
			s.disconnectClient(index)
		}
	}
	for _, index := range s.entities.pendingRemoval() {
		s.deleteEntity(index)
	}
}

// deleteEntity deletes an entity, firing OnEntityDestroyed, and unequips it
// from the client holding it.
func (s *server) deleteEntity(index int) {
	s.forward("OnEntityDestroyed", int32(index))
	s.entities.delete(index)
	s.memory.clearEntity(index)
	for _, cl := range s.clients {
		if slot := cl.slotOf(index); slot >= 0 {
			delete(cl.weapons, slot)
		}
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

func (s *server) AddLibrary(name string) {
	if s.libraries[name] {
		return
	}
	s.libraries[name] = true
	if s.started {
		s.forward("OnLibraryAdded", name)
	}
}

func (s *server) RemoveLibrary(name string) {
	if !s.libraries[name] {
		return
	}
	if s.started {
		s.forward("OnLibraryRemoved", name)
	}
	delete(s.libraries, name)
}

func (s *server) LibraryExists(name string) bool { return s.libraries[name] }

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

func (s *server) ConnectClient(name string, kind ClientKind, accountID int) (int, error) {
	index := -1
	var rejected error
	err := s.action(func() {
		index, rejected = s.connectClient(name, kind, int32(accountID))
	})
	if rejected != nil {
		return -1, rejected
	}
	return index, err
}

// connectClient takes the lowest free slot for a new client and runs the
// connection forwards. Fake clients cannot be rejected; SourceMod connects
// them when they are put in the server, so OnClientConnect runs then too.
func (s *server) connectClient(name string, kind ClientKind, accountID int32) (int, error) {
	index := 1
	for ; index <= s.maxClients && s.clients[index] != nil; index++ {
	}
	if index > s.maxClients {
		return -1, ErrNoFreeSlot
	}
	if kind != ClientHuman {
		accountID = 0
	} else if accountID == 0 {
		accountID = 100000 + s.nextUserID
	}
	cl := newClient(index, s.nextUserID, name, kind, accountID, s.nextSerial<<8|int32(index), s.gameTime)
	s.nextUserID++
	s.nextSerial++

	rejectMessage := make([]int32, rejectMessageCells)
	if s.forwardOr("OnClientConnect", 1, int32(index), rejectMessage, int32(rejectMessageCells*4)) == 0 && kind == ClientHuman {
		return -1, fmt.Errorf("%w: %s", ErrClientRejected, s.cellString(rejectMessage))
	}
	s.clients[index] = cl
	s.forward("OnClientConnected", int32(index))
	auth, _ := cl.authID(authIDEngine)
	if kind == ClientHuman {
		s.forward("OnClientAuthorized", int32(index), auth)
	}

	ent := s.entities.createAt(index, "player")
	ent.props[teamProp] = int32(0)
	ent.props[lifeStateProp] = lifeDead
	cl.inGame = true
	s.forward("OnEntityCreated", int32(index), "player")
	s.forward("OnClientPutInServer", int32(index))
	if kind != ClientHuman && s.clients[index] == cl {
		s.forward("OnClientAuthorized", int32(index), auth)
	}
	if s.clients[index] == cl { // not kicked straight away
		s.forward("OnClientPostAdminCheck", int32(index))
	}
	return index, nil
}

// cellString decodes a NUL-terminated string from the bytes of cells.
func (s *server) cellString(cells []int32) string {
	var text []byte
	for _, cell := range cells {
		for shift := 0; shift < 32; shift += 8 {
			b := byte(uint32(cell) >> shift)
			if b == 0 {
				return string(text)
			}
			text = append(text, b)
		}
	}
	return string(text)
}

func (s *server) DisconnectClient(client int) error {
	if s.clients[client] == nil {
		return fmt.Errorf("%w: %d", ErrNoClient, client)
	}
	return s.action(func() {
		s.disconnectClient(client)
	})
}

// disconnectClient runs the disconnect forwards, then frees the slot and
// deletes the player entity.
func (s *server) disconnectClient(client int) {
	s.queries = slices.DeleteFunc(s.queries, func(query *conVarQuery) bool {
		if query.client != client {
			return false
		}
		query.cancel(s)
		return true
	})
	s.forward("OnClientDisconnect", int32(client))
	delete(s.clients, client)
	if s.entities.get(client) != nil {
		s.deleteEntity(client)
	}
	s.forward("OnClientDisconnect_Post", int32(client))
}

func (s *server) SetClientConVar(client int, name, value string) error {
	cl := s.clients[client]
	if cl == nil {
		return fmt.Errorf("%w: %d", ErrNoClient, client)
	}
	cl.conVars[name] = value
	return nil
}

func (s *server) ClientConVar(client int, name string) (string, bool) {
	cl := s.clients[client]
	if cl == nil {
		return "", false
	}
	value, ok := cl.conVars[name]
	return value, ok
}

func (s *server) SetClientIP(client int, ip string) error {
	cl := s.clients[client]
	if cl == nil {
		return fmt.Errorf("%w: %d", ErrNoClient, client)
	}
	cl.ip = ip
	return nil
}

func (s *server) SetClientFlags(client int, flags int) error {
	cl := s.clients[client]
	if cl == nil {
		return fmt.Errorf("%w: %d", ErrNoClient, client)
	}
	cl.flags = int32(flags)
	return nil
}

func (s *server) ClientFlags(client int) int {
	if cl := s.clients[client]; cl != nil {
		return int(cl.flags)
	}
	return 0
}

// hasAccess reports whether client (0 for the console, which has every
// flag) has the admin flags something needs.
func (s *server) hasAccess(client int, flags int32) bool {
	if client == 0 {
		return true
	}
	cl := s.clients[client]
	return cl != nil && cl.hasAccess(flags)
}

func (s *server) ClientIP(client int) string {
	if cl := s.clients[client]; cl != nil {
		return cl.ip
	}
	return ""
}

func (s *server) IsClientInGame(client int) bool {
	cl := s.clients[client]
	return cl != nil && cl.inGame
}

func (s *server) ClientUserID(client int) int {
	if cl := s.clients[client]; cl != nil {
		return int(cl.userID)
	}
	return 0
}

func (s *server) ClientName(client int) string {
	if cl := s.clients[client]; cl != nil {
		return cl.name
	}
	return ""
}

// alive reports whether the player entity index is alive.
func (s *server) alive(index int) bool {
	ent := s.entities.get(index)
	if ent == nil {
		return false
	}
	state, _ := ent.props[lifeStateProp].(int32)
	return state == lifeAlive
}

// clientByUserID returns the slot of the client with userid, or 0.
func (s *server) clientByUserID(userID int32) int {
	for index, cl := range s.clients {
		if cl.userID == userID {
			return index
		}
	}
	return 0
}

func (s *server) RunCommand(client int, line string) error {
	if client != 0 && !s.IsClientInGame(client) {
		return fmt.Errorf("%w: %d", ErrNoClient, client)
	}
	return s.action(func() {
		s.runCommand(client, line)
	})
}

// runCommand runs a console command line as client: OnClientCommand (for a
// client), then the command's listeners, then the command the plugin
// registered. Plugin_Handled or higher from any of them stops the rest.
// Admin commands are refused to clients without the flags they need.
func (s *server) runCommand(client int, line string) {
	s.runCommandFrom(client, line, replyToConsole)
}

// runCommandFrom runs a command line as client, replying to source. A
// client's say and say_team run the chat flow after the listeners.
func (s *server) runCommandFrom(client int, line string, source int32) {
	args := s.splitCommand(line)
	if len(args) == 0 {
		return
	}
	previous, previousSource := s.command, s.replySource
	s.command, s.replySource = args, source
	defer func() { s.command, s.replySource = previous, previousSource }()

	name := strings.ToLower(args[0])
	argc := int32(len(args) - 1)
	if client != 0 && s.forward("OnClientCommand", int32(client), argc) >= pluginHandled {
		return
	}
	for _, listener := range slices.Concat(s.listeners[name], s.listeners[""]) {
		if s.call(listener, int32(client), args[0], argc) >= pluginHandled {
			return
		}
	}
	if client != 0 && (name == "say" || name == "say_team") {
		s.say(client, args)
	}
	cmd, ok := s.commands[name]
	switch {
	case !ok && client == 0 && len(s.listeners[name]) == 0:
		s.print("Unknown command \"" + args[0] + "\"")
	case !ok:
	case !s.hasAccess(client, cmd.adminFlags):
		s.reply(client, "[SM] You do not have access to this command.")
	default:
		s.call(cmd.callback, int32(client), argc)
	}
}

// say handles a chat message the way SourceMod does: OnClientSayCommand,
// which can block it, then a message starting with a chat trigger runs the
// command it names (sm_ added if needed) with replies going to chat, and a
// silent trigger hides the message, so OnClientSayCommand_Post does not run.
func (s *server) say(client int, args []string) {
	message := strings.Join(args[1:], " ")
	trigger, silent := s.chatCommand(message)
	s.chatTrigger = trigger != ""
	defer func() { s.chatTrigger = false }()
	if s.forward("OnClientSayCommand", int32(client), args[0], message) >= pluginHandled {
		return
	}
	if trigger != "" {
		s.runCommandFrom(client, trigger, replyToChat)
	}
	if silent && trigger != "" {
		return
	}
	s.chatTrigger = false
	s.forward("OnClientSayCommand_Post", int32(client), args[0], message)
}

// chatCommand returns the command line a chat message runs, "" when it does
// not start with a trigger and a command the plugin registered, and whether
// the trigger is the silent one.
func (s *server) chatCommand(message string) (string, bool) {
	silent := strings.HasPrefix(message, silentChatTrigger)
	if !silent && !strings.HasPrefix(message, publicChatTrigger) {
		return "", false
	}
	word, rest, _ := strings.Cut(message[1:], " ")
	name := strings.ToLower(word)
	if _, ok := s.commands[name]; !ok {
		name = "sm_" + name
		if _, ok = s.commands[name]; !ok || word == "" {
			return "", silent
		}
	}
	return strings.TrimSpace(name + " " + rest), silent
}

// splitCommand splits a command line into arguments the way the engine
// tokenizes it: on spaces, with double quotes grouping.
func (s *server) splitCommand(line string) []string {
	var args []string
	var current strings.Builder
	quoted, started := false, false
	for _, r := range line {
		switch {
		case r == '"':
			quoted, started = !quoted, true
		case !quoted && (r == ' ' || r == '\t' || r == '\n'):
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(r)
			started = true
		}
	}
	if started {
		args = append(args, current.String())
	}
	return args
}

// executeQueued runs the commands ServerCommand queued.
func (s *server) executeQueued() {
	queued := s.queued
	s.queued = nil
	for _, line := range queued {
		for statement := range strings.SplitSeq(line, ";") {
			s.runCommand(0, statement)
		}
	}
}

// reply sends a command's reply to client: the server console for 0, else
// the client's console or chat, as the command was run from.
func (s *server) reply(client int, text string) {
	switch {
	case client == 0:
		s.print(text)
	case s.replySource == replyToChat:
		s.message(client, MessageChat, text)
	default:
		s.message(client, MessageConsole, text)
	}
}

// message records text sent to client on dest.
func (s *server) message(client int, dest MessageDest, text string) {
	s.messages = append(s.messages, newMessage(client, dest, text))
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
	case *conVar, *pluginIdentity:
		return // convars and plugins live as long as the server
	}
	s.handles.free(handle)
}

func (s *server) SetEntityNetClass(index int, netClass string) error {
	ent := s.entities.get(index)
	if ent == nil {
		return fmt.Errorf("%w: %d", ErrNoEntity, index)
	}
	ent.netClass = netClass
	return nil
}

func (s *server) EntityNetClass(index int) string {
	if ent := s.entities.get(index); ent != nil {
		return ent.netClass
	}
	return ""
}

func (s *server) EntityInputs(index int) []EntityInput {
	if ent := s.entities.get(index); ent != nil {
		return slices.Clone(ent.inputs)
	}
	return nil
}

func (s *server) EntityAddress(index int) int32 {
	return int32(s.memory.entityAddress(index))
}

func (s *server) DamageEntity(victim, attacker int, damage float32, damageType int) (float32, error) {
	if s.entities.get(victim) == nil {
		return 0, fmt.Errorf("%w: %d", ErrNoEntity, victim)
	}
	dealt := float32(0)
	err := s.action(func() {
		dealt = s.takeDamage(victim, int32(attacker), int32(attacker), damage, int32(damageType), -1)
	})
	return dealt, err
}

// takeDamage runs victim's OnTakeDamage hooks, then (for a living player)
// its OnTakeDamageAlive hooks, and the post hooks of both with the damage
// that went through. A pre hook returning Plugin_Changed changes the damage
// for the hooks after it; Plugin_Handled or higher blocks it. It returns the
// damage dealt.
func (s *server) takeDamage(victim int, attacker, inflictor int32, damage float32, damageType, weapon int32) float32 {
	kinds := [][2]int32{{sdkHookOnTakeDamage, sdkHookOnTakeDamagePost}}
	if cl := s.clients[victim]; cl != nil && cl.inGame && s.alive(victim) {
		kinds = append(kinds, [2]int32{sdkHookOnTakeDamageAlive, sdkHookOnTakeDamageAlivePost})
	}
	for _, kind := range kinds {
		for _, hook := range s.entityHooks(victim, kind[0]) {
			hookAttacker, hookInflictor, hookDamage, hookType, hookWeapon := attacker, inflictor, damage, damageType, weapon
			result := s.call(hook.callback, int32(victim), &hookAttacker, &hookInflictor, &hookDamage, &hookType,
				&hookWeapon, make([]int32, 3), make([]int32, 3), int32(0))
			if result >= pluginHandled {
				return 0
			}
			if result == pluginChanged {
				attacker, inflictor, damage, damageType, weapon = hookAttacker, hookInflictor, hookDamage, hookType, hookWeapon
			}
		}
	}
	for _, kind := range kinds {
		for _, hook := range s.entityHooks(victim, kind[1]) {
			s.call(hook.callback, int32(victim), attacker, inflictor, damage, damageType, weapon,
				make([]int32, 3), make([]int32, 3), int32(0))
		}
	}
	return damage
}

// entityHooks returns entity index's SDKHooks of kind.
func (s *server) entityHooks(index int, kind int32) []entityHook {
	ent := s.entities.get(index)
	if ent == nil {
		return nil
	}
	var hooks []entityHook
	for _, hook := range ent.hooks {
		if hook.kind == kind {
			hooks = append(hooks, hook)
		}
	}
	return hooks
}

func (s *server) CallDetour(name string, this int32, params ...any) (int32, int32, error) {
	hook, ok := s.detours[name]
	if !ok {
		return 0, 0, fmt.Errorf("%w: %s", ErrNoDetour, name)
	}
	if len(params) != len(hook.argTypes) {
		return 0, 0, fmt.Errorf("sourcemod: %s takes %d arguments, got %d", name, len(hook.argTypes), len(params))
	}
	var result, value int32
	err := s.action(func() {
		result, value = s.callDetour(hook, this, params)
	})
	return result, value, err
}

func (s *server) DetourArgTypes(name string) ([]string, bool) {
	hook, ok := s.detours[name]
	if !ok {
		return nil, false
	}
	return slices.Clone(hook.argTypes), true
}

// callDetour runs a detour's pre callback, then its post callback, passing
// the this pointer, the DHookReturn and the DHookParam each as the gamedata
// signature calls for. It returns the pre callback's MRESReturn and the
// return value the callbacks left.
func (s *server) callDetour(hook *dynamicHook, this int32, params []any) (int32, int32) {
	ret := newDynamicHookReturn(hook.returnType)
	retHandle := s.handles.alloc(ret)
	paramsHandle := s.handles.alloc(newDynamicHookParams(hook.argTypes, params))
	defer s.handles.free(retHandle)
	defer s.handles.free(paramsHandle)

	var args []any
	if hook.thisType != "ignore" {
		args = append(args, this)
	}
	if hook.returnType != "void" {
		args = append(args, retHandle)
	}
	if len(hook.argTypes) > 0 {
		args = append(args, paramsHandle)
	}
	var result int32
	if callback, ok := hook.callbacks[hookModePre]; ok {
		result = s.call(callback, args...)
	}
	if callback, ok := hook.callbacks[hookModePost]; ok {
		s.call(callback, args...)
	}
	return result, ret.value
}

func (s *server) DefineItem(itemDefIndex int, slot int) {
	s.items[int32(itemDefIndex)] = newItemDefinition(slot)
}

func (s *server) StoreMemory(address int32, value int32, size int) {
	if size != 1 && size != 2 && size != 4 {
		panic(fmt.Sprintf("sourcemod: StoreMemory size %d is not 1, 2 or 4", size))
	}
	s.memory.store(uint32(address), value, size)
}

func (s *server) LoadMemory(address int32, size int) int32 {
	if size != 1 && size != 2 && size != 4 {
		panic(fmt.Sprintf("sourcemod: LoadMemory size %d is not 1, 2 or 4", size))
	}
	return s.memory.load(uint32(address), size)
}

func (s *server) SetGameRoot(dir string) {
	if absolute, err := filepath.Abs(dir); err == nil {
		dir = absolute
	}
	s.gameRoot = dir
}

func (s *server) GameRoot() string { return s.gameRoot }

// path resolves a path a plugin passed: absolute paths as they are, others
// against the game root, which stands in for the game folder too.
func (s *server) path(name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(s.gameRoot, filepath.FromSlash(name))
}

func (s *server) SetSeed(seed uint64) {
	s.seed = seed
	s.random = rand.New(rand.NewPCG(seed, seed))
}

func (s *server) Seed() uint64 { return s.seed }

func (s *server) ForceRandomInt(value int) { s.forced = append(s.forced, int32(value)) }

func (s *server) ForceRandomFloat(value float32) { s.forcedF = append(s.forcedF, value) }

func (s *server) Output() []string { return slices.Clone(s.output) }

func (s *server) Messages() []Message { return slices.Clone(s.messages) }

func (s *server) Calls() []string { return slices.Clone(s.calls) }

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
	return s.forwardOr(name, 0, args...)
}

// forwardOr calls the public function name, returning fallback when the
// plugin does not define it.
func (s *server) forwardOr(name string, fallback int32, args ...any) int32 {
	fn, ok := s.plugin.Public(name)
	if !ok {
		return fallback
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

// record logs a call to a native whose effect lives outside the fake server,
// rendering its arguments: strings quoted, float32 with %g, the rest with %v.
func (s *server) record(name string, args ...any) {
	rendered := make([]string, len(args))
	for i, arg := range args {
		switch value := arg.(type) {
		case string:
			rendered[i] = strconv.Quote(value)
		case float32:
			rendered[i] = strconv.FormatFloat(float64(value), 'g', -1, 32)
		case [3]float32:
			rendered[i] = fmt.Sprintf("{%g, %g, %g}", value[0], value[1], value[2])
		default:
			rendered[i] = fmt.Sprint(value)
		}
	}
	s.calls = append(s.calls, name+"("+strings.Join(rendered, ", ")+")")
}
