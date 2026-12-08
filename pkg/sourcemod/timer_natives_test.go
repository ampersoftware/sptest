package sourcemod

import (
	"slices"
	"testing"
)

func TestTimerNatives_FireOneShotTimersOnceWhenDue(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart() { CreateTimer(0.5, OnTimer, 42); }
Action OnTimer(Handle timer, any data) { PrintToServer("fired %d", data); return Plugin_Continue; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.Advance(0.4); err != nil {
		t.Fatal(err)
	}
	if len(s.Output()) != 0 {
		t.Fatalf("timer fired early: %q", s.Output())
	}
	if err := s.Advance(2); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"fired 42"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
	if len(s.timers) != 0 {
		t.Errorf("%d timers left, want none", len(s.timers))
	}
}

func TestTimerNatives_RepeatTimersUntilPluginStop(t *testing.T) {
	s := loadServer(t, `
int g_Count;
public void OnPluginStart() { CreateTimer(1.0, OnTimer, _, TIMER_REPEAT); }
Action OnTimer(Handle timer)
{
	g_Count++;
	PrintToServer("%d", g_Count);
	return g_Count == 3 ? Plugin_Stop : Plugin_Continue;
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.Advance(10); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1", "2", "3"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestTimerNatives_KillTimerAndTriggerTimer(t *testing.T) {
	s := loadServer(t, `
Handle g_Killed;
public void OnPluginStart()
{
	g_Killed = CreateTimer(1.0, OnTimer, 1);
	Handle triggered = CreateTimer(60.0, OnTimer, 2);
	KillTimer(g_Killed);
	TriggerTimer(triggered);
}
Action OnTimer(Handle timer, any data) { PrintToServer("%d", data); return Plugin_Continue; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.Advance(2); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"2"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestTimerNatives_CloseTheDataHandleWithTheTimer(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ArrayList data = new ArrayList();
	CreateTimer(0.1, OnTimer, data, TIMER_DATA_HNDL_CLOSE);
}
Action OnTimer(Handle timer, ArrayList data) { return Plugin_Continue; }
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	open := s.handles.count()

	if err := s.Advance(1); err != nil {
		t.Fatal(err)
	}

	if got := s.handles.count(); got != open-2 {
		t.Errorf("open handles = %d, want %d (timer and data closed)", got, open-2)
	}
}
