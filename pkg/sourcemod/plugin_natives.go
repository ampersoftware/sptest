package sourcemod

import (
	"fmt"
	"slices"

	"github.com/ampersoftware/sptest/pkg/vm"
)

const (
	// PluginStatus values.
	pluginRunning int32 = 0
	pluginFailed  int32 = 4

	// FeatureType and FeatureStatus values.
	featureNative      int32 = 0
	featureCapability  int32 = 1
	featureAvailable   int32 = 0
	featureUnavailable int32 = 1
	featureUnknown     int32 = 2

	// GetExtensionFileStatus results.
	extensionRunning  int32 = 1
	extensionNotFound int32 = -2

	// ReadMapList flags, and the block size of the arrays it creates
	// (PLATFORM_MAX_PATH bytes).
	mapListClearArray int32 = 1 << 1
	mapListBlockCells       = 64

	// myinfoFields is how many strings the Plugin struct of myinfo holds.
	myinfoFields = 5
)

// PluginInfo values index the strings of myinfo, which are laid out as name,
// description, author, version, url.
var pluginInfoFields = []int{0, 2, 1, 3, 4}

// bundledExtensions are the extensions SourceMod ships with, which the fake
// server stands in for, other than the game extensions, which only run on
// their own games.
var bundledExtensions = []string{
	"bintools.ext", "clientprefs.ext", "dbi.mysql.ext", "dbi.sqlite.ext", "dhooks.ext",
	"geoip.ext", "regex.ext", "sdkhooks.ext", "sdktools.ext", "topmenus.ext", "updater.ext",
}

// capabilities are the FeatureType_Capability names the fake server reports as available.
var capabilities = []string{"SDKHook_DmgCustomInOTD", "SDKHook_LogicalEntSupport"}

func newPluginNatives(s *server) *pluginNatives {
	return &pluginNatives{s: s}
}

// pluginNatives implements sourcemod.inc's plugin, library, feature, stack
// trace and map list natives. The fake server runs one plugin, so plugin
// iterators find only it.
type pluginNatives struct {
	s *server
}

func (n *pluginNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GetMyHandle":                   n.getMyHandle,
		"PluginIterator.PluginIterator": n.createPluginIterator,
		"GetPluginIterator":             n.createPluginIterator,
		"PluginIterator.Next":           n.pluginIteratorNext,
		"PluginIterator.Plugin.get":     n.pluginIteratorPlugin,
		"MorePlugins":                   n.morePlugins,
		"ReadPlugin":                    n.readPlugin,
		"GetPluginStatus":               n.getPluginStatus,
		"GetPluginFilename":             n.getPluginFilename,
		"IsPluginDebugging":             n.isPluginDebugging,
		"GetPluginInfo":                 n.getPluginInfo,
		"FindPluginByNumber":            n.findPluginByNumber,
		"RegPluginLibrary":              n.regPluginLibrary,
		"GetExtensionFileStatus":        n.getExtensionFileStatus,
		"GetFeatureStatus":              n.getFeatureStatus,
		"RequireFeature":                n.requireFeature,
		"LogStackTrace":                 n.logStackTrace,
		"FrameIterator.FrameIterator":   n.createFrameIterator,
		"FrameIterator.Next":            n.frameIteratorNext,
		"FrameIterator.Reset":           n.frameIteratorReset,
		"FrameIterator.LineNumber.get":  n.frameIteratorLine,
		"FrameIterator.GetFunctionName": n.frameIteratorFunction,
		"FrameIterator.GetFilePath":     n.frameIteratorFile,
		"ReadMapList":                   n.readMapList,
		"SetMapListCompatBind":          n.setMapListCompatBind,
	}
}

// GetMyHandle()
func (n *pluginNatives) getMyHandle(vm.Call) int32 {
	return n.s.self
}

// PluginIterator() / GetPluginIterator()
func (n *pluginNatives) createPluginIterator(vm.Call) int32 {
	return n.s.handles.alloc(newPluginIterator())
}

// pluginIterator returns the PluginIterator behind handle argument 1.
func (n *pluginNatives) pluginIterator(c vm.Call) *pluginIterator {
	it, ok := n.s.handles.get(c, 1).(*pluginIterator)
	if !ok {
		c.Throw("handle %x is not a PluginIterator", c.Arg(1))
	}
	return it
}

// PluginIterator.Next()
func (n *pluginNatives) pluginIteratorNext(c vm.Call) int32 {
	return vm.Bool(n.pluginIterator(c).next())
}

// PluginIterator.Plugin.get
func (n *pluginNatives) pluginIteratorPlugin(c vm.Call) int32 {
	if n.pluginIterator(c).position != 0 {
		return 0
	}
	return n.s.self
}

// MorePlugins(Handle iter)
func (n *pluginNatives) morePlugins(c vm.Call) int32 {
	return vm.Bool(n.pluginIterator(c).more())
}

// ReadPlugin(Handle iter) returns the plugin the iterator is at, then advances it.
func (n *pluginNatives) readPlugin(c vm.Call) int32 {
	it := n.pluginIterator(c)
	if !it.more() {
		return 0
	}
	it.position++
	return n.s.self
}

// GetPluginStatus(Handle plugin)
func (n *pluginNatives) getPluginStatus(c vm.Call) int32 {
	n.s.pluginArg(c, 1)
	if n.s.failed {
		return pluginFailed
	}
	return pluginRunning
}

// GetPluginFilename(Handle plugin, char[] buffer, int maxlength)
func (n *pluginNatives) getPluginFilename(c vm.Call) int32 {
	n.s.pluginArg(c, 1)
	c.SetString(2, c.Arg(3), n.s.pluginFile)
	return 0
}

// IsPluginDebugging(Handle plugin)
func (n *pluginNatives) isPluginDebugging(c vm.Call) int32 {
	n.s.pluginArg(c, 1)
	return 0
}

// GetPluginInfo(Handle plugin, PluginInfo info, char[] buffer, int maxlength)
// reads the plugin's myinfo, returning false when the plugin has none or
// left the property empty.
func (n *pluginNatives) getPluginInfo(c vm.Call) int32 {
	n.s.pluginArg(c, 1)
	info := c.Int(2)
	if info < 0 || info >= len(pluginInfoFields) {
		c.Throw("invalid plugin info property %d", info)
	}
	text := n.pluginInfo(c.Plugin())[pluginInfoFields[info]]
	if text == "" {
		return 0
	}
	c.SetString(3, c.Arg(4), text)
	return 1
}

// FindPluginByNumber(int order_num)
func (n *pluginNatives) findPluginByNumber(c vm.Call) int32 {
	if c.Int(1) == 1 {
		return n.s.self
	}
	return 0
}

// RegPluginLibrary(const char[] name)
func (n *pluginNatives) regPluginLibrary(c vm.Call) int32 {
	n.s.libraries[c.String(1)] = true
	return 0
}

// GetExtensionFileStatus(const char[] name, char[] error="", int maxlength=0)
func (n *pluginNatives) getExtensionFileStatus(c vm.Call) int32 {
	name := c.String(1)
	if slices.Contains(bundledExtensions, name) || (name != "" && name == n.s.game.extension()) {
		return extensionRunning
	}
	if c.Count() >= 3 {
		c.SetString(2, c.Arg(3), "extension not found")
	}
	return extensionNotFound
}

// featureStatus reports whether a native the server implements, or one the
// test bound, or a capability is available.
func (n *pluginNatives) featureStatus(plugin vm.Plugin, kind int32, name string) int32 {
	if kind == featureCapability {
		if slices.Contains(capabilities, name) {
			return featureAvailable
		}
		return featureUnknown
	}
	if _, ok := plugin.Native(name); ok {
		return featureAvailable
	}
	if _, ok := n.s.natives()[name]; ok {
		return featureAvailable
	}
	if _, ok := n.s.dynamicNatives[name]; ok {
		return featureAvailable
	}
	if slices.Contains(plugin.Natives(), name) {
		return featureUnavailable
	}
	return featureUnknown
}

// GetFeatureStatus(FeatureType type, const char[] name)
func (n *pluginNatives) getFeatureStatus(c vm.Call) int32 {
	return n.featureStatus(c.Plugin(), c.Arg(1), c.String(2))
}

// RequireFeature(FeatureType type, const char[] name, const char[] fmt="", any ...)
// fails the plugin when the feature is not available.
func (n *pluginNatives) requireFeature(c vm.Call) int32 {
	name := c.String(2)
	if n.featureStatus(c.Plugin(), c.Arg(1), name) == featureAvailable {
		return 0
	}
	message := fmt.Sprintf("Feature \"%s\" not available", name)
	if c.Count() >= 3 && c.String(3) != "" {
		message = n.s.formatter.format(c, 3)
	}
	n.s.failState, n.s.failed = message, true
	c.Throw("plugin failed: %s", message)
	return 0
}

// LogStackTrace(const char[] fmt, any ...) logs the message and the call
// stack to the error log, as SourceMod does.
func (n *pluginNatives) logStackTrace(c vm.Call) int32 {
	n.s.print("L [ERROR] [SM] Stack trace requested: " + n.s.formatter.format(c, 1))
	n.s.print("L [ERROR] [SM] Called from: " + n.s.pluginFile)
	n.s.print("L [ERROR] [SM] Call stack trace:")
	n.s.print("L [ERROR] [SM]   [0] LogStackTrace")
	for i, frame := range c.Stack() {
		n.s.print(fmt.Sprintf("L [ERROR] [SM]   [%d] Line %d, %s::%s", i+1, frame.Line, frame.File, frame.Function))
	}
	return 0
}

// FrameIterator()
func (n *pluginNatives) createFrameIterator(c vm.Call) int32 {
	return n.s.handles.alloc(newFrameIterator(c.Stack()))
}

// frameIterator returns the FrameIterator behind handle argument 1.
func (n *pluginNatives) frameIterator(c vm.Call) *frameIterator {
	it, ok := n.s.handles.get(c, 1).(*frameIterator)
	if !ok {
		c.Throw("handle %x is not a FrameIterator", c.Arg(1))
	}
	return it
}

// FrameIterator.Next()
func (n *pluginNatives) frameIteratorNext(c vm.Call) int32 {
	return vm.Bool(n.frameIterator(c).next())
}

// FrameIterator.Reset()
func (n *pluginNatives) frameIteratorReset(c vm.Call) int32 {
	n.frameIterator(c).current = 0
	return 0
}

// FrameIterator.LineNumber.get
func (n *pluginNatives) frameIteratorLine(c vm.Call) int32 {
	return int32(n.frameIterator(c).frame().Line)
}

// FrameIterator.GetFunctionName(char[] buffer, int maxlen)
func (n *pluginNatives) frameIteratorFunction(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.frameIterator(c).frame().Function)
	return 0
}

// FrameIterator.GetFilePath(char[] buffer, int maxlen)
func (n *pluginNatives) frameIteratorFile(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.frameIterator(c).frame().File)
	return 0
}

// ReadMapList(Handle array=INVALID_HANDLE, int &serial=-1, const char[] str="default", int flags=MAPLIST_FLAG_CLEARARRAY)
// returns the server's map cycle for every list name.
func (n *pluginNatives) readMapList(c vm.Call) int32 {
	serial, flags := int32(-1), mapListClearArray
	if c.Count() >= 2 {
		serial = c.Plugin().ReadCell(c.Arg(2))
	}
	if c.Count() >= 4 {
		flags = c.Arg(4)
	}
	writeSerial := func(value int32) {
		if c.Count() >= 2 {
			c.SetRef(2, value)
		}
	}
	if len(n.s.mapCycle) == 0 {
		writeSerial(-1)
		return 0
	}
	if serial != -1 && serial == n.s.cycleSerial {
		return 0
	}
	handle := int32(0)
	if c.Count() >= 1 {
		handle = c.Arg(1)
	}
	var list *arrayList
	if handle == 0 {
		list = newArrayList(mapListBlockCells)
		handle = n.s.handles.alloc(list)
	} else {
		var ok bool
		if list, ok = n.s.handles.get(c, 1).(*arrayList); !ok {
			c.Throw("handle %x is not an ArrayList", handle)
		}
		if flags&mapListClearArray != 0 {
			list.blocks = nil
		}
	}
	for _, name := range n.s.mapCycle {
		block := make([]int32, list.blockSize)
		list.putString(block, name, list.blockSize*4)
		list.push(block)
	}
	writeSerial(n.s.cycleSerial)
	return handle
}

// SetMapListCompatBind(const char[] name, const char[] file) does nothing:
// every map list is the server's map cycle.
func (n *pluginNatives) setMapListCompatBind(vm.Call) int32 {
	return 0
}

// pluginInfo returns the strings of the plugin's myinfo (name,
// description, author, version, url), empty when it has none.
func (n *pluginNatives) pluginInfo(plugin vm.Plugin) []string {
	info := make([]string, myinfoFields)
	address, ok := plugin.Pubvar("myinfo")
	if !ok {
		return info
	}
	for i := range info {
		info[i] = plugin.ReadString(plugin.ReadCell(address + int32(i)*4))
	}
	return info
}
