package sourcemod

import (
	"errors"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newDynamicNatives(s *server) *dynamicNatives {
	return &dynamicNatives{s: s}
}

// dynamicNatives implements the natives a plugin provides with CreateNative,
// and the GetNative and SetNative natives their implementations read their
// parameters with. On the fake server the plugin providing a native is also
// the one calling it (a test file declares the native, as a plugin using it
// would), so both share one memory and a parameter is read where it lies.
type dynamicNatives struct {
	s      *server
	calls  []vm.Call // the calls of natives being implemented, innermost last
	thrown string    // the message ThrowNativeError raised, until the native fails with it
}

func (n *dynamicNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"CreateNative":            n.createNative,
		"ThrowNativeError":        n.throwNativeError,
		"GetNativeStringLength":   n.getNativeStringLength,
		"GetNativeString":         n.getNativeString,
		"SetNativeString":         n.setNativeString,
		"GetNativeCell":           n.getNativeCell,
		"GetNativeFunction":       n.getNativeCell,
		"GetNativeCellRef":        n.getNativeCellRef,
		"SetNativeCellRef":        n.setNativeCellRef,
		"GetNativeArray":          n.getNativeArray,
		"SetNativeArray":          n.setNativeArray,
		"IsNativeParamNullVector": n.isNativeParamNullVector,
		"IsNativeParamNullString": n.isNativeParamNullString,
		"FormatNativeString":      n.formatNativeString,
	}
}

// CreateNative(const char[] name, NativeCall func) binds the native to the
// plugin function, which receives the plugin's handle and the argument count.
func (n *dynamicNatives) createNative(c vm.Call) int32 {
	name, fn := c.String(1), c.Func(2)
	if !c.Plugin().IsValidFunc(fn) {
		c.Throw("invalid function id %x", c.Arg(2))
	}
	n.s.dynamicNatives[name] = fn
	c.Plugin().Bind(name, func(call vm.Call) int32 {
		return n.run(call, fn)
	})
	return 0
}

// run calls the function implementing a dynamic native. When it fails, the
// native fails with its error, as ThrowNativeError makes it.
func (n *dynamicNatives) run(call vm.Call, fn vm.FuncID) int32 {
	n.calls = append(n.calls, call)
	defer func() { n.calls = n.calls[:len(n.calls)-1] }()
	result, err := call.Plugin().Invoke(fn, n.s.self, int32(call.Count()))
	if err == nil {
		return result
	}
	if thrown := n.thrown; thrown != "" {
		n.thrown = ""
		call.Throw("%s", thrown)
	}
	if runtimeErr, ok := errors.AsType[*vm.RuntimeError](err); ok {
		call.Throw("%s", runtimeErr.Message)
	}
	call.Throw("%v", err)
	return 0
}

// current returns the call of the native being implemented.
func (n *dynamicNatives) current(c vm.Call) vm.Call {
	if len(n.calls) == 0 {
		c.Throw("not called from inside a native function")
	}
	return n.calls[len(n.calls)-1]
}

// param returns the native being implemented and checks argument i of the
// call (a parameter number) is one of its parameters.
func (n *dynamicNatives) param(c vm.Call, i int) (vm.Call, int) {
	native, param := n.current(c), c.Int(i)
	if param < 1 || param > native.Count() {
		c.Throw("invalid parameter number: %d", param)
	}
	return native, param
}

// ThrowNativeError(int error, const char[] fmt, any ...) fails the native
// being implemented with the message, blaming the plugin that called it.
func (n *dynamicNatives) throwNativeError(c vm.Call) int32 {
	n.current(c)
	n.thrown = n.s.formatter.format(c, 2)
	c.Throw("%s", n.thrown)
	return 0
}

// GetNativeStringLength(int param, int &length)
func (n *dynamicNatives) getNativeStringLength(c vm.Call) int32 {
	native, param := n.param(c, 1)
	c.SetRef(2, int32(len(native.String(param))))
	return spErrorNone
}

// GetNativeString(int param, char[] buffer, int maxlength, int &bytes=0)
func (n *dynamicNatives) getNativeString(c vm.Call) int32 {
	native, param := n.param(c, 1)
	written := c.SetString(2, c.Arg(3), native.String(param))
	if c.Count() >= 4 {
		c.SetRef(4, written)
	}
	return spErrorNone
}

// SetNativeString(int param, const char[] source, int maxlength, bool utf8=true, int &bytes=0)
func (n *dynamicNatives) setNativeString(c vm.Call) int32 {
	native, param := n.param(c, 1)
	written := native.SetString(param, c.Arg(3), c.String(2))
	if c.Count() >= 5 {
		c.SetRef(5, written)
	}
	return spErrorNone
}

// GetNativeCell(int param) and GetNativeFunction(int param)
func (n *dynamicNatives) getNativeCell(c vm.Call) int32 {
	native, param := n.param(c, 1)
	return native.Arg(param)
}

// GetNativeCellRef(int param)
func (n *dynamicNatives) getNativeCellRef(c vm.Call) int32 {
	native, param := n.param(c, 1)
	return native.Ref(param)
}

// SetNativeCellRef(int param, any value)
func (n *dynamicNatives) setNativeCellRef(c vm.Call) int32 {
	native, param := n.param(c, 1)
	native.SetRef(param, c.Arg(2))
	return 0
}

// GetNativeArray(int param, any[] local, int size)
func (n *dynamicNatives) getNativeArray(c vm.Call) int32 {
	native, param := n.param(c, 1)
	c.SetArray(2, native.Array(param, max(c.Int(3), 0)))
	return spErrorNone
}

// SetNativeArray(int param, const any[] local, int size)
func (n *dynamicNatives) setNativeArray(c vm.Call) int32 {
	native, param := n.param(c, 1)
	native.SetArray(param, c.Array(2, max(c.Int(3), 0)))
	return spErrorNone
}

// IsNativeParamNullVector(int param)
func (n *dynamicNatives) isNativeParamNullVector(c vm.Call) int32 {
	native, param := n.param(c, 1)
	return vm.Bool(c.Plugin().IsNullVector(native.Arg(param)))
}

// IsNativeParamNullString(int param)
func (n *dynamicNatives) isNativeParamNullString(c vm.Call) int32 {
	native, param := n.param(c, 1)
	return vm.Bool(c.Plugin().IsNullString(native.Arg(param)))
}

// FormatNativeString(int out_param, int fmt_param, int vararg_param, int out_len,
// int &written=0, char[] out_string=NULL_STRING, const char[] fmt_string=NULL_STRING)
// formats the native's own parameters: the format is parameter fmt_param
// (or fmt_string when it is 0), the values start at parameter vararg_param,
// and the result goes to parameter out_param (or out_string when it is 0).
func (n *dynamicNatives) formatNativeString(c vm.Call) int32 {
	native := n.current(c)
	outParam, fmtParam, varParam, outLen := c.Int(1), c.Int(2), c.Int(3), c.Arg(4)
	for _, param := range []int{outParam, fmtParam} {
		if param < 0 || param > native.Count() {
			c.Throw("invalid parameter number: %d", param)
		}
	}
	var format string
	switch {
	case fmtParam != 0:
		format = native.String(fmtParam)
	case c.Count() >= 7:
		format = c.String(7)
	default:
		c.Throw("no format string was given")
	}
	var args []int32
	if varParam > 0 {
		for i := varParam; i <= native.Count(); i++ {
			args = append(args, native.Arg(i))
		}
	}
	text := n.s.formatter.render(c, format, args)
	var written int32
	switch {
	case outParam != 0:
		written = native.SetString(outParam, outLen, text)
	case c.Count() >= 6:
		written = c.SetString(6, outLen, text)
	default:
		c.Throw("no output buffer was given")
	}
	if c.Count() >= 5 {
		c.SetRef(5, written)
	}
	return spErrorNone
}
