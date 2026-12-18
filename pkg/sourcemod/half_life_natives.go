package sourcemod

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

const (
	// engineTF2 is Engine_TF2, the engine the fake server runs.
	engineTF2 int32 = 17
	// sdkEpisode2Valve is SOURCE_SDK_EPISODE2VALVE, TF2's SDK.
	sdkEpisode2Valve int32 = 35
	// gameFolder and gameDescription name the game the fake server runs.
	gameFolder      = "tf"
	gameDescription = "Team Fortress"

	// serverAccountID is the Steam account of the fake game server, and
	// serverSteamID64Base the SteamID64 of game server account 0 in the
	// public universe.
	serverAccountID     = 1
	serverSteamID64Base = 85568392920039424

	// FindMapResult values.
	findMapFound      int32 = 0
	findMapNotFound   int32 = 1
	findMapFuzzyMatch int32 = 2

	// hudMessageBytes is the most text a HUD message carries (255 - 36).
	hudMessageBytes = 219
)

// workshopSuffix matches the ".ugc<id>" a workshop map's name ends with.
var workshopSuffix = regexp.MustCompile(`\.ugc\d+$`)

func newHalfLifeNatives(s *server) *halfLifeNatives {
	return &halfLifeNatives{s: s}
}

// halfLifeNatives implements the halflife.inc natives the core ones leave:
// the engine and game, maps, precaching, HUD text and VGUI panels.
type halfLifeNatives struct {
	s           *server
	hudSet      bool  // SetHudTextParams has been called
	hudMessages int64 // HUD messages drawn, the clock HUD channels are picked by
	hudObjects  int   // synchronizers created
}

func (n *halfLifeNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GetEngineVersion":        n.getEngineVersion,
		"GuessSDKVersion":         n.guessSDKVersion,
		"IsDedicatedServer":       n.isDedicatedServer,
		"GetGameFolderName":       n.getGameFolderName,
		"GetGameDescription":      n.getGameDescription,
		"GetGameTickCount":        n.getGameTickCount,
		"GetGameFrameTime":        n.getGameFrameTime,
		"GetServerAuthId":         n.getServerAuthID,
		"GetServerSteamAccountId": n.getServerSteamAccountID,
		"LogToGame":               n.logToGame,
		"IsMapValid":              n.isMapValid,
		"FindMap":                 n.findMap,
		"GetMapDisplayName":       n.getMapDisplayName,
		"PrecacheModel":           n.precacheIndex("model"),
		"PrecacheDecal":           n.precacheIndex("decal"),
		"PrecacheGeneric":         n.precacheIndex("generic"),
		"PrecacheSentenceFile":    n.precacheIndex("sentence"),
		"PrecacheSound":           n.precacheSound,
		"IsModelPrecached":        n.isPrecached("model"),
		"IsDecalPrecached":        n.isPrecached("decal"),
		"IsGenericPrecached":      n.isPrecached("generic"),
		"IsSoundPrecached":        n.isPrecached("sound"),
		"GetClientsInRange":       n.getClientsInRange,
		"SetHudTextParams":        n.setHudTextParams,
		"SetHudTextParamsEx":      n.setHudTextParams,
		"ShowHudText":             n.showHudText,
		"CreateHudSynchronizer":   n.createHudSynchronizer,
		"ShowSyncHudText":         n.showSyncHudText,
		"ClearSyncHud":            n.clearSyncHud,
		"ShowVGUIPanel":           n.showVGUIPanel,
		"CreateDialog":            n.createDialog,
	}
}

// GetEngineVersion()
func (n *halfLifeNatives) getEngineVersion(c vm.Call) int32 { return engineTF2 }

// GuessSDKVersion()
func (n *halfLifeNatives) guessSDKVersion(c vm.Call) int32 { return sdkEpisode2Valve }

// IsDedicatedServer()
func (n *halfLifeNatives) isDedicatedServer(c vm.Call) int32 { return 1 }

// GetGameFolderName(char[] buffer, int maxlength)
func (n *halfLifeNatives) getGameFolderName(c vm.Call) int32 {
	return c.SetString(1, c.Arg(2), gameFolder)
}

// GetGameDescription(char[] buffer, int maxlength, bool original=false)
func (n *halfLifeNatives) getGameDescription(c vm.Call) int32 {
	return c.SetString(1, c.Arg(2), gameDescription)
}

// GetGameTickCount() counts the frames since the server started.
func (n *halfLifeNatives) getGameTickCount(c vm.Call) int32 { return int32(n.s.frames) }

// GetGameFrameTime()
func (n *halfLifeNatives) getGameFrameTime(c vm.Call) int32 { return vm.Float(TickInterval) }

// GetServerAuthId(AuthIdType authType, char[] auth, int maxlen) gives the
// fake server's own Steam ID, a game server account.
func (n *halfLifeNatives) getServerAuthID(c vm.Call) int32 {
	var auth string
	switch c.Arg(1) {
	case authIDEngine, authIDSteam3:
		auth = "[G:1:" + strconv.Itoa(serverAccountID) + "]"
	case authIDSteam2:
		auth = "STEAM_1:" + strconv.Itoa(serverAccountID&1) + ":" + strconv.Itoa(serverAccountID>>1)
	case authIDSteamID64:
		auth = strconv.FormatUint(serverSteamID64Base+serverAccountID, 10)
	default:
		c.Throw("Unknown AuthIdType %d", c.Arg(1))
	}
	c.SetString(2, c.Arg(3), auth)
	return 0
}

// GetServerSteamAccountId()
func (n *halfLifeNatives) getServerSteamAccountID(c vm.Call) int32 { return serverAccountID }

// LogToGame(const char[] format, any ...) writes to the game's log, which
// the fake keeps with the rest of the output.
func (n *halfLifeNatives) logToGame(c vm.Call) int32 {
	n.s.print("L " + n.s.formatter.format(c, 1))
	return 0
}

// maps returns the maps the server has: the map cycle and the map running.
func (n *halfLifeNatives) maps() []string {
	known := n.s.MapCycle()
	if n.s.mapRunning && !slices.Contains(known, n.s.mapName) {
		known = append(known, n.s.mapName)
	}
	return known
}

// find looks a map up like the engine: an exact name (ignoring case), or
// failing that the first map whose name starts with it.
func (n *halfLifeNatives) find(name string) (string, int32) {
	if name == "" {
		return "", findMapNotFound
	}
	known := n.maps()
	for _, candidate := range known {
		if strings.EqualFold(candidate, name) {
			return candidate, findMapFound
		}
	}
	for _, candidate := range known {
		if strings.HasPrefix(strings.ToLower(candidate), strings.ToLower(name)) {
			return candidate, findMapFuzzyMatch
		}
	}
	return "", findMapNotFound
}

// IsMapValid(const char[] map)
func (n *halfLifeNatives) isMapValid(c vm.Call) int32 {
	_, result := n.find(c.String(1))
	return vm.Bool(result != findMapNotFound)
}

// FindMap(const char[] map, char[] foundmap, int maxlen)
func (n *halfLifeNatives) findMap(c vm.Call) int32 {
	found, result := n.find(c.String(1))
	if result != findMapNotFound {
		c.SetString(2, c.Arg(3), found)
	}
	return result
}

// GetMapDisplayName(const char[] map, char[] displayName, int maxlen) gives
// the map's name without its folder and workshop suffix, failing for a map
// the server does not have.
func (n *halfLifeNatives) getMapDisplayName(c vm.Call) int32 {
	name := c.String(1)
	found, result := n.find(name)
	if result != findMapNotFound {
		name = found
	}
	c.SetString(2, c.Arg(3), workshopSuffix.ReplaceAllString(path.Base(name), ""))
	return vm.Bool(result != findMapNotFound)
}

// precache adds name to precache table, returning its index there, from 1.
func (n *halfLifeNatives) precache(table, name string) int32 {
	entries := n.s.precached[table]
	if entries == nil {
		entries = map[string]int32{}
		n.s.precached[table] = entries
	}
	index, ok := entries[name]
	if !ok {
		index = int32(len(entries) + 1)
		entries[name] = index
	}
	return index
}

// precacheIndex returns PrecacheModel, PrecacheDecal, PrecacheGeneric or
// PrecacheSentenceFile(const char[] name, bool preload=false) for table,
// which return the name's index in it.
func (n *halfLifeNatives) precacheIndex(table string) vm.NativeFunc {
	return func(c vm.Call) int32 {
		return n.precache(table, c.String(1))
	}
}

// PrecacheSound(const char[] sound, bool preload=false)
func (n *halfLifeNatives) precacheSound(c vm.Call) int32 {
	n.precache("sound", c.String(1))
	return 1
}

// isPrecached returns IsModelPrecached, IsDecalPrecached,
// IsGenericPrecached or IsSoundPrecached(const char[] name) for table.
func (n *halfLifeNatives) isPrecached(table string) vm.NativeFunc {
	return func(c vm.Call) int32 {
		_, ok := n.s.precached[table][c.String(1)]
		return vm.Bool(ok)
	}
}

// GetClientsInRange(const float origin[3], ClientRangeType rangeType, int[] clients, int size):
// the fake has no visibility, so every client in game is in range.
func (n *halfLifeNatives) getClientsInRange(c vm.Call) int32 {
	var found []int32
	for _, index := range slices.Sorted(maps.Keys(n.s.clients)) {
		if n.s.clients[index].inGame && len(found) < c.Int(4) {
			found = append(found, int32(index))
		}
	}
	if len(found) > 0 {
		c.SetArray(3, found)
	}
	return int32(len(found))
}

// SetHudTextParams and SetHudTextParamsEx set how HUD text looks, which the
// fake does not show; ShowHudText needs them set first.
func (n *halfLifeNatives) setHudTextParams(c vm.Call) int32 {
	n.hudSet = true
	return 0
}

// checkHudSet raises SourceMod's error when native draws HUD text before
// its parameters are set.
func (n *halfLifeNatives) checkHudSet(c vm.Call, native string) {
	if !n.hudSet {
		c.Throw("%s first requires a call to SetHudTextParams or SetHudTextParamsEx", native)
	}
}

// hudClient returns the in-game client argument 1 names, raising SourceMod's errors.
func (n *halfLifeNatives) hudClient(c vm.Call) *client {
	index := c.Int(1)
	if index < 1 || index > n.s.maxClients {
		c.Throw("Invalid client index %d", index)
	}
	cl := n.s.clients[index]
	if cl == nil || !cl.inGame {
		c.Throw("Client %d is not in-game", index)
	}
	return cl
}

// leastRecentChannel returns the HUD channel cl drew on least recently.
func (n *halfLifeNatives) leastRecentChannel(cl *client) int {
	channel := 0
	for i := 1; i < hudChannels; i++ {
		if cl.hudUsed[i] < cl.hudUsed[channel] {
			channel = i
		}
	}
	return channel
}

// draw shows text on a client's HUD channel for owner.
func (n *halfLifeNatives) draw(cl *client, channel int, owner *hudSynchronizer, text string) {
	if len(text) >= hudMessageBytes {
		text = text[:hudMessageBytes-1]
	}
	n.hudMessages++
	cl.hudUsed[channel], cl.hudOwner[channel] = n.hudMessages, owner
	n.s.message(cl.index, "hud", text)
}

// ShowHudText(int client, int channel, const char[] message, any ...) draws
// on the channel given (modulo 6), or on the least recently used for -1,
// and returns the channel.
func (n *halfLifeNatives) showHudText(c vm.Call) int32 {
	n.checkHudSet(c, "ShowHudText")
	cl := n.hudClient(c)
	channel := c.Int(2)
	if channel == -1 {
		channel = n.leastRecentChannel(cl)
	} else {
		channel %= hudChannels
	}
	if channel < 0 {
		c.Throw("Invalid HUD channel %d", c.Int(2))
	}
	n.draw(cl, channel, nil, n.s.formatter.format(c, 3))
	return int32(channel)
}

// CreateHudSynchronizer()
func (n *halfLifeNatives) createHudSynchronizer(c vm.Call) int32 {
	n.hudObjects++
	return n.s.handles.alloc(newHudSynchronizer(n.hudObjects))
}

// synchronizer returns the synchronizer behind handle argument 2.
func (n *halfLifeNatives) synchronizer(c vm.Call) *hudSynchronizer {
	sync, ok := n.s.handles.get(c, 2).(*hudSynchronizer)
	if !ok {
		c.Throw("Invalid Handle %x (error %d)", c.Arg(2), 1)
	}
	return sync
}

// channelOf returns the channel sync last drew on for cl and still holds, or -1.
func (n *halfLifeNatives) channelOf(cl *client, sync *hudSynchronizer) int {
	for channel, owner := range cl.hudOwner {
		if owner == sync {
			return channel
		}
	}
	return -1
}

// ShowSyncHudText(int client, Handle sync, const char[] message, any ...)
// draws over the synchronizer's last text on the client, or on the least
// recently used channel.
func (n *halfLifeNatives) showSyncHudText(c vm.Call) int32 {
	n.checkHudSet(c, "ShowSyncHudText")
	sync := n.synchronizer(c)
	cl := n.hudClient(c)
	channel := n.channelOf(cl, sync)
	if channel < 0 {
		channel = n.leastRecentChannel(cl)
	}
	n.draw(cl, channel, sync, n.s.formatter.format(c, 3))
	return 1
}

// ClearSyncHud(int client, Handle sync) blanks the synchronizer's text on the client.
func (n *halfLifeNatives) clearSyncHud(c vm.Call) int32 {
	sync := n.synchronizer(c)
	cl := n.hudClient(c)
	if channel := n.channelOf(cl, sync); channel >= 0 {
		n.draw(cl, channel, sync, "")
	}
	return 0
}

// ShowVGUIPanel(int client, const char[] name, Handle Kv=INVALID_HANDLE, bool show=true)
func (n *halfLifeNatives) showVGUIPanel(c vm.Call) int32 {
	cl := newClientNatives(n.s).inGame(c, 1)
	if c.Count() >= 3 && c.Arg(3) != 0 {
		if _, ok := n.s.handles.get(c, 3).(*keyValues); !ok {
			c.Throw("Invalid key value handle %x (error %d)", c.Arg(3), 1)
		}
	}
	show := c.Count() < 4 || c.Bool(4)
	n.s.record("ShowVGUIPanel", cl.index, c.String(2), show)
	return 0
}

// CreateDialog(int client, Handle kv, DialogType type) records the dialog
// with its title, which the client's game would show.
func (n *halfLifeNatives) createDialog(c vm.Call) int32 {
	cl := newClientNatives(n.s).inGame(c, 1)
	kv, ok := n.s.handles.get(c, 2).(*keyValues)
	if !ok {
		c.Throw("Invalid key value handle %x (error %d)", c.Arg(2), 1)
	}
	title, _ := kv.value("title")
	n.s.record("CreateDialog", cl.index, c.Arg(3), title)
	return 0
}
