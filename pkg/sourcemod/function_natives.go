package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

// Call_PushArrayEx and Call_PushStringEx flags, and the error Call_Finish
// returns when a function it ran raised one.
const (
	paramCopyBack int32 = 1 << 0
	spErrorNone   int32 = 0
	spErrorNative int32 = 23
)

func newFunctionNatives(s *server) *functionNatives {
	return &functionNatives{s: s}
}

// functionNatives implements functions.inc's forwards and calls (natives a
// plugin provides are in dynamicNatives) and RequestFrame.
type functionNatives struct {
	s    *server
	call *forwardCall // the call being built, between Call_Start* and Call_Finish
}

func (n *functionNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GetFunctionByName":                 n.getFunctionByName,
		"CreateGlobalForward":               n.createGlobalForward,
		"GlobalForward.GlobalForward":       n.createGlobalForward,
		"CreateForward":                     n.createForward,
		"PrivateForward.PrivateForward":     n.createForward,
		"GetForwardFunctionCount":           n.functionCount,
		"GlobalForward.FunctionCount.get":   n.functionCount,
		"AddToForward":                      n.addToForward,
		"PrivateForward.AddFunction":        n.addToForward,
		"RemoveFromForward":                 n.removeFromForward,
		"PrivateForward.RemoveFunction":     n.removeFromForward,
		"RemoveAllFromForward":              n.removeAllFromForward,
		"PrivateForward.RemoveAllFunctions": n.removeAllFromForward,
		"Call_StartForward":                 n.startForward,
		"Call_StartFunction":                n.startFunction,
		"Call_PushCell":                     n.pushValue,
		"Call_PushFloat":                    n.pushValue,
		"Call_PushCellRef":                  n.pushValue,
		"Call_PushFloatRef":                 n.pushValue,
		"Call_PushArray":                    n.pushArray,
		"Call_PushArrayEx":                  n.pushArrayEx,
		"Call_PushString":                   n.pushString,
		"Call_PushStringEx":                 n.pushStringEx,
		"Call_PushNullString":               n.pushNullString,
		"Call_PushNullVector":               n.pushNullVector,
		"Call_Finish":                       n.finish,
		"Call_Cancel":                       n.cancel,
		"RequestFrame":                      n.requestFrame,
	}
}

// forward returns the forward behind handle argument i.
func (n *functionNatives) forward(c vm.Call, i int) *forward {
	f, ok := n.s.handles.get(c, i).(*forward)
	if !ok {
		c.Throw("handle %x is not a forward", c.Arg(i))
	}
	return f
}

// privateForward returns the private forward behind handle argument 1.
func (n *functionNatives) privateForward(c vm.Call) *forward {
	f := n.forward(c, 1)
	if !f.private() {
		c.Throw("handle %x is a global forward, which takes no functions", c.Arg(1))
	}
	return f
}

// function returns the function argument i, raising an error for an invalid one.
func (n *functionNatives) function(c vm.Call, i int) vm.FuncID {
	fn := c.Func(i)
	if !c.Plugin().IsValidFunc(fn) {
		c.Throw("invalid function id %x", c.Arg(i))
	}
	return fn
}

// paramTypes reads the variadic ParamType arguments from argument first on.
func (n *functionNatives) paramTypes(c vm.Call, first int) []int32 {
	var types []int32
	for i := first; i <= c.Count(); i++ {
		types = append(types, c.Plugin().ReadCell(c.Arg(i)))
	}
	if len(types) > maxForwardParams {
		c.Throw("cannot create a forward with more than %d parameters", maxForwardParams)
	}
	return types
}

// GetFunctionByName(Handle plugin, const char[] name)
func (n *functionNatives) getFunctionByName(c vm.Call) int32 {
	n.s.pluginArg(c, 1)
	if fn, ok := c.Plugin().Public(c.String(2)); ok {
		return int32(fn)
	}
	return int32(c.Plugin().NullFunc())
}

// CreateGlobalForward(const char[] name, ExecType type, ParamType ...)
func (n *functionNatives) createGlobalForward(c vm.Call) int32 {
	return n.s.handles.alloc(newForward(c.String(1), c.Arg(2), n.paramTypes(c, 3)))
}

// CreateForward(ExecType type, ParamType ...)
func (n *functionNatives) createForward(c vm.Call) int32 {
	return n.s.handles.alloc(newForward("", c.Arg(1), n.paramTypes(c, 2)))
}

// GetForwardFunctionCount(Handle fwd)
func (n *functionNatives) functionCount(c vm.Call) int32 {
	return int32(len(n.forward(c, 1).targets(c.Plugin())))
}

// AddToForward(Handle fwd, Handle plugin, Function func)
func (n *functionNatives) addToForward(c vm.Call) int32 {
	f := n.privateForward(c)
	n.s.pluginArg(c, 2)
	f.functions = append(f.functions, n.function(c, 3))
	return 1
}

// RemoveFromForward(Handle fwd, Handle plugin, Function func)
func (n *functionNatives) removeFromForward(c vm.Call) int32 {
	f := n.privateForward(c)
	n.s.pluginArg(c, 2)
	return vm.Bool(f.remove(c.Func(3)))
}

// RemoveAllFromForward(Handle fwd, Handle plugin) returns the functions removed.
func (n *functionNatives) removeAllFromForward(c vm.Call) int32 {
	f := n.privateForward(c)
	n.s.pluginArg(c, 2)
	count := len(f.functions)
	f.functions = nil
	return int32(count)
}

// start begins a call, raising an error when another is being built.
func (n *functionNatives) start(c vm.Call, call *forwardCall) {
	if n.call != nil {
		c.Throw("cannot start a call while another is in progress")
	}
	n.call = call
}

// Call_StartForward(Handle fwd)
func (n *functionNatives) startForward(c vm.Call) int32 {
	n.start(c, newForwardCall(n.forward(c, 1), 0))
	return 0
}

// Call_StartFunction(Handle plugin, Function func)
func (n *functionNatives) startFunction(c vm.Call) int32 {
	n.s.pluginArg(c, 1)
	n.start(c, newForwardCall(nil, n.function(c, 2)))
	return 0
}

// push adds an argument to the call being built.
func (n *functionNatives) push(c vm.Call, arg any) int32 {
	if n.call == nil {
		c.Throw("cannot push parameters when there is no call in progress")
	}
	if len(n.call.args) >= maxForwardParams {
		c.Throw("cannot push more than %d parameters", maxForwardParams)
	}
	n.call.args = append(n.call.args, arg)
	return 0
}

// Call_PushCell(any value), Call_PushFloat(float value), and
// Call_PushCellRef(any &value) and Call_PushFloatRef(float &value), which
// pass the variable's address on.
func (n *functionNatives) pushValue(c vm.Call) int32 {
	return n.push(c, c.Arg(1))
}

// Call_PushArray(const any[] value, int size) pushes a copy.
func (n *functionNatives) pushArray(c vm.Call) int32 {
	return n.push(c, c.Array(1, max(c.Int(2), 0)))
}

// Call_PushArrayEx(any[] value, int size, int cpflags) pushes the array
// itself when changes copy back, else a copy.
func (n *functionNatives) pushArrayEx(c vm.Call) int32 {
	if c.Arg(3)&paramCopyBack != 0 {
		return n.push(c, c.Arg(1))
	}
	return n.push(c, c.Array(1, max(c.Int(2), 0)))
}

// Call_PushString(const char[] value) pushes a copy.
func (n *functionNatives) pushString(c vm.Call) int32 {
	return n.push(c, c.String(1))
}

// Call_PushStringEx(char[] value, int length, int szflags, int cpflags)
// pushes the buffer itself when changes copy back, else a copy of it.
func (n *functionNatives) pushStringEx(c vm.Call) int32 {
	if c.Arg(4)&paramCopyBack != 0 {
		return n.push(c, c.Arg(1))
	}
	return n.push(c, c.Array(1, max((c.Int(2)+3)/4, 1)))
}

// Call_PushNullString()
func (n *functionNatives) pushNullString(c vm.Call) int32 {
	address, _ := c.Plugin().Pubvar("NULL_STRING")
	return n.push(c, address)
}

// Call_PushNullVector()
func (n *functionNatives) pushNullVector(c vm.Call) int32 {
	address, _ := c.Plugin().Pubvar("NULL_VECTOR")
	return n.push(c, address)
}

// Call_Finish(any &result=0) runs the call: every function of a forward,
// combining their results the way its ExecType says. It returns
// SP_ERROR_NATIVE when a function raised an error, which is reported like
// any other.
func (n *functionNatives) finish(c vm.Call) int32 {
	call := n.call
	if call == nil {
		c.Throw("cannot finish a call when there is no call in progress")
	}
	n.call = nil
	errorsBefore := len(n.s.errors)
	var result int32
	if call.fwd == nil {
		result = n.s.call(call.fn, call.args...)
	} else {
		for _, fn := range call.fwd.targets(c.Plugin()) {
			var next bool
			result, next = call.fwd.combine(result, n.s.call(fn, call.args...))
			if !next {
				break
			}
		}
	}
	if c.Count() >= 1 {
		c.SetRef(1, result)
	}
	if len(n.s.errors) > errorsBefore {
		return spErrorNative
	}
	return spErrorNone
}

// Call_Cancel()
func (n *functionNatives) cancel(c vm.Call) int32 {
	if n.call == nil {
		c.Throw("cannot cancel a call when there is no call in progress")
	}
	n.call = nil
	return 0
}

// RequestFrame(RequestFrameCallback func, any data=0) runs func on the next frame.
func (n *functionNatives) requestFrame(c vm.Call) int32 {
	var data int32
	if c.Count() >= 2 {
		data = c.Arg(2)
	}
	n.s.frameActions = append(n.s.frameActions, newFrameAction(n.function(c, 1), data))
	return 0
}
