package sourcemod

import (
	"slices"
	"testing"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func TestForward_GlobalForwardTargetsThePublicOfItsName(t *testing.T) {
	s := loadServer(t, `public void Named() {}`)
	named, _ := s.Plugin().Public("Named")

	global := newForward("Named", execIgnore, nil)
	missing := newForward("Missing", execIgnore, nil)

	if got := global.targets(s.Plugin()); !slices.Equal(got, []vm.FuncID{named}) {
		t.Errorf("targets() = %v, want the Named public", got)
	}
	if got := missing.targets(s.Plugin()); len(got) != 0 {
		t.Errorf("targets() = %v for a missing public, want none", got)
	}
	if global.private() {
		t.Error("a named forward is private, want global")
	}
}

func TestForward_RemoveTakesOutOneInstance(t *testing.T) {
	f := newForward("", execIgnore, []int32{2})
	f.functions = []vm.FuncID{1, 3, 1}

	if !f.remove(1) || f.remove(5) {
		t.Error("remove() = false for a function in the forward, or true for one that is not")
	}
	if !slices.Equal(f.functions, []vm.FuncID{3, 1}) {
		t.Errorf("functions = %v, want [3 1]", f.functions)
	}
}

func TestForward_CombineFoldsResultsByExecType(t *testing.T) {
	for _, tc := range []struct {
		execType     int32
		result, next int32
		want         int32
		goOn         bool
	}{
		{execIgnore, 3, 4, 0, true},
		{execSingle, 3, 1, 1, true},
		{execEvent, 1, pluginStop, pluginStop, true},
		{execHook, 1, 3, 3, true},
		{execHook, 1, pluginStop, pluginStop, false},
	} {
		got, goOn := newForward("", tc.execType, nil).combine(tc.result, tc.next)
		if got != tc.want || goOn != tc.goOn {
			t.Errorf("combine(%d, %d) for ExecType %d = %d, %v; want %d, %v", tc.result, tc.next, tc.execType, got, goOn, tc.want, tc.goOn)
		}
	}
}
