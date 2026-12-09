package sourcemod

import (
	"math/rand/v2"
	"path/filepath"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

const pathSM int32 = 0

func newCoreNatives(s *server) *coreNatives {
	return &coreNatives{s: s}
}

// coreNatives implements the core SourceMod natives: strings, formatting,
// handles, logging, paths and plugin state.
type coreNatives struct {
	s *server
}

func (n *coreNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"MarkNativeAsOptional": n.noop,
		"VerifyCoreVersion":    n.verifyCoreVersion,
		"SetGlobalTransTarget": n.noop,
		"strcmp":               n.strcmp,
		"strncmp":              n.strncmp,
		"strcopy":              n.strcopy,
		"strlen":               n.strlen,
		"StrContains":          n.strContains,
		"StringToInt":          n.stringToInt,
		"StringToFloat":        n.stringToFloat,
		"IntToString":          n.intToString,
		"Format":               n.format,
		"FormatEx":             n.format,
		"VFormat":              n.vformat,
		"BuildPath":            n.buildPath,
		"SetFailState":         n.setFailState,
		"ThrowError":           n.throwError,
		"LibraryExists":        n.libraryExists,
		"Handle.~Handle":       n.closeHandle,
		"CloseHandle":          n.closeHandle,
		"Handle.Close":         n.closeHandle,
		"GetGameTime":          n.getGameTime,
		"GetEngineTime":        n.getGameTime,
		"GetRandomInt":         n.getRandomInt,
		"GetRandomFloat":       n.getRandomFloat,
		"SetRandomSeed":        n.setRandomSeed,
		"GetCurrentMap":        n.getCurrentMap,
		"PrintToServer":        n.printToServer,
		"LogMessage":           n.logMessage,
		"LogError":             n.logError,
		"IsNullString":         n.isNullString,
		"IsNullVector":         n.isNullVector,
		"GetURandomInt":        n.getURandomInt,
		"GetURandomFloat":      n.getURandomFloat,
		"SetURandomSeed":       n.setURandomSeed,
		"CloneHandle":          n.cloneHandle,
		"Handle.Clone":         n.cloneHandle,
		"IsValidHandle":        n.isValidHandle,
	}
}

func (n *coreNatives) noop(vm.Call) int32 { return 0 }

// VerifyCoreVersion() returns the plugin API version spcomp expects.
func (n *coreNatives) verifyCoreVersion(vm.Call) int32 { return 4 }

// strcmp(const char[] str1, const char[] str2, bool caseSensitive=true)
func (n *coreNatives) strcmp(c vm.Call) int32 {
	first, second := c.String(1), c.String(2)
	if c.Count() >= 3 && !c.Bool(3) {
		first, second = strings.ToLower(first), strings.ToLower(second)
	}
	return int32(strings.Compare(first, second))
}

// strncmp(const char[] str1, const char[] str2, int num, bool caseSensitive=true)
func (n *coreNatives) strncmp(c vm.Call) int32 {
	first, second := c.String(1), c.String(2)
	if length := c.Int(3); length >= 0 {
		first, second = first[:min(length, len(first))], second[:min(length, len(second))]
	}
	if c.Count() >= 4 && !c.Bool(4) {
		first, second = strings.ToLower(first), strings.ToLower(second)
	}
	return int32(strings.Compare(first, second))
}

// strcopy(char[] dest, int destLen, const char[] source)
func (n *coreNatives) strcopy(c vm.Call) int32 {
	return c.SetString(1, c.Arg(2), c.String(3))
}

// strlen(const char[] str)
func (n *coreNatives) strlen(c vm.Call) int32 {
	return int32(len(c.String(1)))
}

// StrContains(const char[] str, const char[] substr, bool caseSensitive=true)
func (n *coreNatives) strContains(c vm.Call) int32 {
	text, sub := c.String(1), c.String(2)
	if c.Count() >= 3 && !c.Bool(3) {
		text, sub = strings.ToLower(text), strings.ToLower(sub)
	}
	return int32(strings.Index(text, sub))
}

// StringToInt(const char[] str, int nBase=10)
func (n *coreNatives) stringToInt(c vm.Call) int32 {
	base := 10
	if c.Count() >= 2 {
		base = c.Int(2)
	}
	value, _ := n.s.formatter.strtol(c.String(1), base)
	return int32(value)
}

// StringToFloat(const char[] str)
func (n *coreNatives) stringToFloat(c vm.Call) int32 {
	return vm.Float(n.s.formatter.atof(c.String(1)))
}

// IntToString(int num, char[] str, int maxlength)
func (n *coreNatives) intToString(c vm.Call) int32 {
	return c.SetString(2, c.Arg(3), n.s.formatter.itoa(c.Arg(1)))
}

// Format(char[] buffer, int maxlength, const char[] format, any ...)
func (n *coreNatives) format(c vm.Call) int32 {
	return c.SetString(1, c.Arg(2), n.s.formatter.format(c, 3))
}

// VFormat(char[] buffer, int maxlength, const char[] format, int varpos)
func (n *coreNatives) vformat(c vm.Call) int32 {
	return c.SetString(1, c.Arg(2), n.s.formatter.vformat(c, c.String(3), c.Int(4)))
}

// BuildPath(PathType type, char[] buffer, int maxlength, const char[] fmt, any ...)
// resolves Path_SM paths against the game root.
func (n *coreNatives) buildPath(c vm.Call) int32 {
	if c.Arg(1) != pathSM {
		c.Throw("unsupported path type %d", c.Arg(1))
	}
	path := filepath.Join(n.s.gameRoot, filepath.FromSlash(n.s.formatter.format(c, 4)))
	return c.SetString(2, c.Arg(3), filepath.ToSlash(path))
}

// SetFailState(const char[] string, any ...) stops the plugin.
// ThrowError(const char[] fmt, any ...) raises a script error in the plugin.
func (n *coreNatives) throwError(c vm.Call) int32 {
	c.Throw("%s", n.s.formatter.format(c, 1))
	return 0
}

// LibraryExists(const char[] name)
func (n *coreNatives) libraryExists(c vm.Call) int32 {
	return vm.Bool(n.s.LibraryExists(c.String(1)))
}

func (n *coreNatives) setFailState(c vm.Call) int32 {
	message := c.String(1)
	if c.Count() > 1 {
		message = n.s.formatter.format(c, 1)
	}
	n.s.failState = message
	n.s.failed = true
	c.Throw("plugin failed: %s", message)
	return 0
}

// CloseHandle / delete
func (n *coreNatives) closeHandle(c vm.Call) int32 {
	handle := c.Arg(1)
	if handle != 0 {
		if _, ok := n.s.handles.lookup(handle); !ok {
			c.Throw("invalid handle %x", handle)
		}
	}
	n.s.closeHandle(handle)
	return 0
}

// GetGameTime()
func (n *coreNatives) getGameTime(vm.Call) int32 {
	return vm.Float(n.s.gameTime)
}

// GetRandomInt(int lowerBound, int upperBound)
func (n *coreNatives) getRandomInt(c vm.Call) int32 {
	low, high := c.Arg(1), c.Arg(2)
	if low > high {
		low, high = high, low
	}
	if len(n.s.forced) > 0 {
		value := n.s.forced[0]
		n.s.forced = n.s.forced[1:]
		if value < low || value > high {
			c.Throw("the test forced GetRandomInt to return %d, outside the bounds %d..%d of this call", value, low, high)
		}
		return value
	}
	return low + n.s.random.Int32N(high-low+1)
}

// GetRandomFloat(float fMin=0.0, float fMax=1.0)
func (n *coreNatives) getRandomFloat(c vm.Call) int32 {
	low, high := float32(0), float32(1)
	if c.Count() >= 2 {
		low, high = c.Float(1), c.Float(2)
	}
	if len(n.s.forcedF) > 0 {
		value := n.s.forcedF[0]
		n.s.forcedF = n.s.forcedF[1:]
		if value < min(low, high) || value > max(low, high) {
			c.Throw("the test forced GetRandomFloat to return %g, outside the bounds %g..%g of this call", value, low, high)
		}
		return vm.Float(value)
	}
	return vm.Float(low + n.s.random.Float32()*(high-low))
}

// SetRandomSeed(int seed)
func (n *coreNatives) setRandomSeed(c vm.Call) int32 {
	n.s.SetSeed(uint64(uint32(c.Arg(1))))
	return 0
}

// GetCurrentMap(char[] buffer, int maxlength)
func (n *coreNatives) getCurrentMap(c vm.Call) int32 {
	return c.SetString(1, c.Arg(2), n.s.mapName)
}

// PrintToServer(const char[] format, any ...)
func (n *coreNatives) printToServer(c vm.Call) int32 {
	n.s.print(n.s.formatter.format(c, 1))
	return 0
}

// LogMessage(const char[] format, any ...)
func (n *coreNatives) logMessage(c vm.Call) int32 {
	n.s.print("L " + n.s.formatter.format(c, 1))
	return 0
}

// LogError(const char[] format, any ...)
func (n *coreNatives) logError(c vm.Call) int32 {
	n.s.print("L [ERROR] " + n.s.formatter.format(c, 1))
	return 0
}

// IsNullString(const char[] str)
func (n *coreNatives) isNullString(c vm.Call) int32 {
	return vm.Bool(c.Plugin().IsNullString(c.Arg(1)))
}

// IsNullVector(const float vec[3])
func (n *coreNatives) isNullVector(c vm.Call) int32 {
	return vm.Bool(c.Plugin().IsNullVector(c.Arg(1)))
}

// GetURandomInt() returns a random non-negative integer.
func (n *coreNatives) getURandomInt(vm.Call) int32 {
	return n.s.urandom.Int32()
}

// GetURandomFloat() returns a random float in [0, 1).
func (n *coreNatives) getURandomFloat(vm.Call) int32 {
	return vm.Float(n.s.urandom.Float32())
}

// SetURandomSeed(const int[] seeds, int numSeeds) reseeds the generator
// behind GetURandomInt and GetURandomFloat.
func (n *coreNatives) setURandomSeed(c vm.Call) int32 {
	var seed uint64
	for _, cell := range c.Array(1, c.Int(2)) {
		seed = seed*31 + uint64(uint32(cell))
	}
	n.s.urandom = rand.New(rand.NewPCG(seed, seed))
	return 0
}

// CloneHandle(Handle hndl, Handle plugin=INVALID_HANDLE) returns a second
// handle to the same object, which stays open until every handle to it is closed.
func (n *coreNatives) cloneHandle(c vm.Call) int32 {
	return n.s.handles.alloc(n.s.handles.get(c, 1))
}

// IsValidHandle(Handle hndl)
func (n *coreNatives) isValidHandle(c vm.Call) int32 {
	_, ok := n.s.handles.lookup(c.Arg(1))
	return vm.Bool(ok)
}
