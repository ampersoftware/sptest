package sourcemod

import (
	"slices"

	"github.com/ampersoftware/sptest/pkg/vm"
)

// ExecType values: how a forward combines the results of its functions.
const (
	execIgnore int32 = 0
	execSingle int32 = 1
	execEvent  int32 = 2
	execHook   int32 = 3
)

func newForward(name string, execType int32, paramTypes []int32) *forward {
	return &forward{name: name, execType: execType, paramTypes: slices.Clone(paramTypes)}
}

// forward is a GlobalForward, which calls the public function of its name in
// every plugin, or a PrivateForward (no name), which calls the functions
// added to it. The fake server runs one plugin, so a global forward has at
// most one function.
type forward struct {
	name       string
	execType   int32
	paramTypes []int32
	functions  []vm.FuncID
}

// private reports whether functions are added to the forward by hand.
func (f *forward) private() bool {
	return f.name == ""
}

// targets returns the functions a call of the forward runs, in order.
func (f *forward) targets(plugin vm.Plugin) []vm.FuncID {
	if f.private() {
		return slices.Clone(f.functions)
	}
	if fn, ok := plugin.Public(f.name); ok {
		return []vm.FuncID{fn}
	}
	return nil
}

// remove takes out the first instance of fn and reports whether there was one.
func (f *forward) remove(fn vm.FuncID) bool {
	index := slices.Index(f.functions, fn)
	if index < 0 {
		return false
	}
	f.functions = slices.Delete(f.functions, index, index+1)
	return true
}

// combine folds a function's result into the forward's result so far, and
// reports whether the call goes on to the next function.
func (f *forward) combine(result, next int32) (int32, bool) {
	switch f.execType {
	case execIgnore:
		return 0, true
	case execSingle:
		return next, true
	case execHook:
		return max(result, next), next != pluginStop
	}
	return max(result, next), true
}
