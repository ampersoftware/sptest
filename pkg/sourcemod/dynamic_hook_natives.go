package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newDynamicHookNatives(s *server) *dynamicHookNatives {
	return &dynamicHookNatives{s: s}
}

// dynamicHookNatives implements what a DHooks callback uses: reading its
// parameters and reading or setting the return value.
type dynamicHookNatives struct {
	s *server
}

func (n *dynamicHookNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"DHookGetParam":         n.getParam,
		"DHookParam.Get":        n.getParam,
		"DHookGetParamVector":   n.getParamVector,
		"DHookParam.GetVector":  n.getParamVector,
		"DHookGetParamString":   n.getParamString,
		"DHookParam.GetString":  n.getParamString,
		"DHookGetReturn":        n.getReturn,
		"DHookReturn.Value.get": n.getReturn,
		"DHookSetReturn":        n.setReturn,
		"DHookReturn.Value.set": n.setReturn,
		"DHookGetReturnVector":  n.getReturnVector,
		"DHookReturn.GetVector": n.getReturnVector,
		"DHookSetReturnVector":  n.setReturnVector,
		"DHookReturn.SetVector": n.setReturnVector,
	}
}

// params returns the DHookParam behind handle argument 1.
func (n *dynamicHookNatives) params(c vm.Call) *dynamicHookParams {
	params, ok := n.s.handles.get(c, 1).(*dynamicHookParams)
	if !ok {
		c.Throw("handle %x is not a DHookParam", c.Arg(1))
	}
	return params
}

// ret returns the DHookReturn behind handle argument 1.
func (n *dynamicHookNatives) ret(c vm.Call) *dynamicHookReturn {
	ret, ok := n.s.handles.get(c, 1).(*dynamicHookReturn)
	if !ok {
		c.Throw("handle %x is not a DHookReturn", c.Arg(1))
	}
	return ret
}

// param returns parameter argument 2 (1-based) of the DHookParam.
func (n *dynamicHookNatives) param(c vm.Call) any {
	params := n.params(c)
	num := c.Int(2)
	if num < 1 || num > len(params.values) {
		c.Throw("invalid param number %d max params is %d", num, len(params.values))
	}
	return params.values[num-1]
}

// DHookGetParam(Handle hParams, int num): num 0 returns the parameter count.
func (n *dynamicHookNatives) getParam(c vm.Call) int32 {
	if c.Int(2) == 0 {
		return int32(len(n.params(c).values))
	}
	switch value := n.param(c).(type) {
	case int32:
		return value
	case int:
		return int32(value)
	case bool:
		return vm.Bool(value)
	case float32:
		return vm.Float(value)
	}
	c.Throw("param %d is not an int, entity, bool or float", c.Int(2))
	return 0
}

// DHookGetParamVector(Handle hParams, int num, float vec[3])
func (n *dynamicHookNatives) getParamVector(c vm.Call) int32 {
	value, ok := n.param(c).([3]float32)
	if !ok {
		c.Throw("param %d is not a vector", c.Int(2))
	}
	c.SetArray(3, []int32{vm.Float(value[0]), vm.Float(value[1]), vm.Float(value[2])})
	return 0
}

// DHookGetParamString(Handle hParams, int num, char[] buffer, int size)
func (n *dynamicHookNatives) getParamString(c vm.Call) int32 {
	value, ok := n.param(c).(string)
	if !ok {
		c.Throw("param %d is not a string", c.Int(2))
	}
	c.SetString(3, c.Arg(4), value)
	return 0
}

// DHookGetReturn(Handle hReturn)
func (n *dynamicHookNatives) getReturn(c vm.Call) int32 {
	return n.ret(c).value
}

// DHookSetReturn(Handle hReturn, any value)
func (n *dynamicHookNatives) setReturn(c vm.Call) int32 {
	n.ret(c).value = c.Arg(2)
	return 0
}

// DHookGetReturnVector(Handle hReturn, float vec[3])
func (n *dynamicHookNatives) getReturnVector(c vm.Call) int32 {
	c.SetArray(2, n.ret(c).vector[:])
	return 0
}

// DHookSetReturnVector(Handle hReturn, float vec[3])
func (n *dynamicHookNatives) setReturnVector(c vm.Call) int32 {
	copy(n.ret(c).vector[:], c.Array(2, 3))
	return 0
}
