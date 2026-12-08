package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newTimerNatives(s *server) *timerNatives {
	return &timerNatives{s: s}
}

// timerNatives implements CreateTimer and friends. Timers run on game time,
// which only moves when the test runs frames.
type timerNatives struct {
	s *server
}

func (n *timerNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"CreateTimer":  n.createTimer,
		"KillTimer":    n.killTimer,
		"TriggerTimer": n.triggerTimer,
	}
}

// timer returns the timer behind handle argument 1.
func (n *timerNatives) timer(c vm.Call) *timer {
	t, ok := n.s.handles.get(c, 1).(*timer)
	if !ok {
		c.Throw("handle %x is not a Timer", c.Arg(1))
	}
	return t
}

// CreateTimer(float interval, Timer func, any data=INVALID_HANDLE, int flags=0)
func (n *timerNatives) createTimer(c vm.Call) int32 {
	var data, flags int32
	if c.Count() >= 3 {
		data = c.Arg(3)
	}
	if c.Count() >= 4 {
		flags = c.Arg(4)
	}
	interval := c.Float(1)
	t := newTimer(interval, c.Func(2), data, flags, n.s.gameTime+interval)
	t.handle = n.s.handles.alloc(t)
	n.s.timers = append(n.s.timers, t)
	return t.handle
}

// KillTimer(Handle timer, bool autoClose=false)
func (n *timerNatives) killTimer(c vm.Call) int32 {
	n.s.killTimer(n.timer(c))
	return 0
}

// TriggerTimer(Handle timer, bool reset=false)
func (n *timerNatives) triggerTimer(c vm.Call) int32 {
	n.s.fireTimer(n.timer(c))
	return 0
}
