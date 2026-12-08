package sourcemod

import "testing"

func TestTimer_StartsAliveAndDueAtNext(t *testing.T) {
	loadServer(t, ``)

	tm := newTimer(0.5, 3, 42, timerRepeat, 1.5)

	if tm.interval != 0.5 || tm.callback != 3 || tm.data != 42 || tm.flags != timerRepeat || tm.next != 1.5 || tm.killed {
		t.Errorf("newTimer() = %+v", tm)
	}
}
