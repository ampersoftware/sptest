package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

// firstHandle is the value of the first handle. Handles start well above zero
// so a plugin that confuses a handle with an index or a bool is more likely
// to misbehave in a test than by accident pass.
const firstHandle int32 = 0x100

func newHandleTable() *handleTable {
	return &handleTable{next: firstHandle, objects: map[int32]any{}}
}

// handleTable maps the handles a plugin holds to the objects behind them.
type handleTable struct {
	next    int32
	objects map[int32]any
}

// alloc returns a new handle for object.
func (h *handleTable) alloc(object any) int32 {
	handle := h.next
	h.next++
	h.objects[handle] = object
	return handle
}

// get returns the object behind handle argument arg, raising a script error
// for a null or closed handle.
func (h *handleTable) get(c vm.Call, arg int) any {
	handle := c.Arg(arg)
	object, ok := h.objects[handle]
	if !ok {
		c.Throw("invalid handle %x", handle)
	}
	return object
}

// lookup returns the object behind handle, if it is open.
func (h *handleTable) lookup(handle int32) (any, bool) {
	object, ok := h.objects[handle]
	return object, ok
}

// free closes handle.
func (h *handleTable) free(handle int32) {
	delete(h.objects, handle)
}

// count returns the number of open handles.
func (h *handleTable) count() int {
	return len(h.objects)
}
