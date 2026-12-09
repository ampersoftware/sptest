// Package vm is a SourcePawn bytecode interpreter.
//
// It loads a compiled plugin and runs its functions. The VM implements only
// the natives that are part of the language itself (float arithmetic); every
// other native is bound by the host, and calling one that was never bound is a
// runtime error naming it.
package vm

import "github.com/ampersoftware/sptest/pkg/smx"

// FuncID identifies a plugin function the way SourcePawn passes function
// references: (public index << 1) | 1.
type FuncID int32

// NativeFunc implements a native. Its return value is the native's return value.
type NativeFunc func(c Call) int32

// Plugin is a loaded plugin with its own memory.
type Plugin interface {
	// Image returns the parsed plugin the instance was loaded from.
	Image() smx.Image
	// Public returns the function exported under name.
	Public(name string) (FuncID, bool)
	// FuncName returns the declared name of the function fn refers to.
	FuncName(fn FuncID) string
	// IsValidFunc reports whether fn refers to a function of this plugin.
	IsValidFunc(fn FuncID) bool
	// NullFunc returns the value the plugin uses for INVALID_FUNCTION.
	NullFunc() FuncID
	// Pubvar returns the address of the public variable named name, such as
	// MaxClients, which the host writes.
	Pubvar(name string) (int32, bool)

	// Invoke calls a plugin function and returns its return value. Arguments
	// may be int, int32, bool, float32, float64 or FuncID (by value), string
	// (copied in), []int32 (copied in and back out), or *int32, *float32 and
	// *bool (by reference). A script error, including one a native raises, is
	// returned as a *RuntimeError. Invoke may be called from inside a native.
	Invoke(fn FuncID, args ...any) (int32, error)
	// InvokeName calls the function exported under name.
	InvokeName(name string, args ...any) (int32, error)

	// Bind binds fn to the native called name, replacing any earlier binding.
	Bind(name string, fn NativeFunc)
	// Native returns the binding of the native called name, and false when the
	// plugin does not import it or it has no binding.
	Native(name string) (NativeFunc, bool)
	// Natives returns the names of every native the plugin imports.
	Natives() []string
	// UnboundNatives returns the imported natives that have no binding.
	UnboundNatives() []string

	// SetMaxLoopIterations bounds the backward jumps one top-level Invoke may
	// make before failing, to stop infinite loops. 0 means no limit.
	SetMaxLoopIterations(n int)
	// MaxLoopIterations returns the bound SetMaxLoopIterations set.
	MaxLoopIterations() int

	// SetCoverage makes every instruction the plugin runs count up in c,
	// which must come from NewCoverage for this plugin's image. nil stops
	// recording.
	SetCoverage(c Coverage)
	// Coverage returns the coverage SetCoverage set, or nil.
	Coverage() Coverage

	// ReadCell reads a cell of plugin memory.
	ReadCell(address int32) int32
	// WriteCell writes a cell of plugin memory.
	WriteCell(address, value int32)
	// ReadString reads a NUL-terminated string from plugin memory.
	ReadString(address int32) string
	// WriteString copies s into a buffer of maxBytes bytes, terminator
	// included, truncating on a UTF-8 boundary. It returns the bytes written,
	// not counting the terminator.
	WriteString(address, maxBytes int32, s string) int32
	// IsNullString reports whether address is the plugin's NULL_STRING.
	IsNullString(address int32) bool
	// IsNullVector reports whether address is the plugin's NULL_VECTOR.
	IsNullVector(address int32) bool
	// SubArray returns the address of element index of the array of arrays at
	// address (such as row index of a char[][]), following its indirection
	// vector the way the plugin's code version lays it out.
	SubArray(address int32, index int) int32
}

// Call gives a native its arguments. Argument indexes are 1-based, matching
// params[i] in SourceMod's C++ natives. Every accessor raises a script error
// (aborting the native) when the argument or the memory it points to is invalid.
type Call interface {
	// Plugin returns the plugin making the call.
	Plugin() Plugin
	// Name returns the native's name.
	Name() string
	// Count returns how many arguments were passed.
	Count() int
	// Arg returns raw argument i.
	Arg(i int) int32
	// Int returns argument i as an int.
	Int(i int) int
	// Bool returns argument i as a bool.
	Bool(i int) bool
	// Float returns argument i as a float.
	Float(i int) float32
	// Func returns argument i as a function reference.
	Func(i int) FuncID
	// String returns the string argument i points to.
	String(i int) string
	// SetString writes s into the buffer argument i points to, like WriteString.
	SetString(i int, maxBytes int32, s string) int32
	// Ref returns the by-reference cell argument i points to.
	Ref(i int) int32
	// SetRef writes the by-reference cell argument i points to.
	SetRef(i int, value int32)
	// SetRefFloat writes a float to the by-reference cell argument i points to.
	SetRefFloat(i int, value float32)
	// Array returns n cells of the array argument i points to.
	Array(i int, n int) []int32
	// SetArray writes cells into the array argument i points to.
	SetArray(i int, values []int32)
	// LocalCount returns how many arguments the plugin function that called
	// the native was passed, as SourceMod's GetLocalParams sees them.
	LocalCount() int
	// LocalArg returns raw argument i (1-based) of the plugin function that
	// called the native, for natives such as VFormat that format its
	// variadic arguments.
	LocalArg(i int) int32
	// Stack returns the SourcePawn call stack that called the native,
	// innermost function first, as a RuntimeError would report it.
	Stack() []StackFrame
	// Throw aborts the native with a script error, like ThrowNativeError.
	Throw(format string, args ...any)
}

// Coverage counts how often each instruction of a plugin image ran. Attaching
// one Coverage to several plugins loaded from the same image (with
// Plugin.SetCoverage) adds up their runs, such as one fresh plugin per test.
// It is not safe for plugins running concurrently.
type Coverage interface {
	// Image returns the image the coverage counts instructions of.
	Image() smx.Image
	// Count returns how many times the instruction at byte address ran.
	Count(address uint32) uint64
	// Lines returns every source line the image's debug info maps code to,
	// with how often it ran, ordered by file and then line.
	Lines() []LineCoverage
}
