package sourcemod

import "testing"

func TestArrayStack_PopsFromTheTopAndClonesIndependently(t *testing.T) {
	loadServer(t, ``)
	s := newArrayStack(1)
	s.list.push([]int32{1})
	s.list.push([]int32{2})

	copied := s.clone()
	top, _ := s.top(false)
	popped, _ := s.top(true)
	next, _ := s.top(true)
	_, ok := s.top(true)

	if top[0] != 2 || popped[0] != 2 || next[0] != 1 {
		t.Errorf("top, pop, pop = %v, %v, %v; want 2, 2, 1", top, popped, next)
	}
	if ok {
		t.Error("top() of an empty stack = ok, want false")
	}
	if len(copied.list.blocks) != 2 {
		t.Errorf("clone has %d blocks, want 2 left after popping the original", len(copied.list.blocks))
	}
}
