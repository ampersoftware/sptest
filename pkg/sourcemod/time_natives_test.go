package sourcemod

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestTimeNatives_GetTimeReadsTheServerClock(t *testing.T) {
	at := time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)
	s := loadServer(t, `
public void OnPluginStart()
{
	int big[2];
	int now = GetTime(big);
	PrintToServer("%d %d %d", now, big[0] == now, big[1]);
}
`, WithTime(at))

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{strconv.FormatInt(at.Unix(), 10) + " 1 0"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestTimeNatives_FormatTimeFormatsLikeStrftimeInUTC(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char text[128];
	FormatTime(text, sizeof(text), "%Y-%m-%d %H:%M:%S %a %b %j %p %I %y %e|%%", 1700000000);
	PrintToServer("%s", text);
	FormatTime(text, sizeof(text), NULL_STRING);
	PrintToServer("%s", text);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"2023-11-14 22:13:20 Tue Nov 318 PM 10 23 14|%", "01/01/2025 - 00:00:00"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestTimeNatives_FormatTimeRaisesAnErrorWhenTheBufferIsTooSmall(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char text[4];
	FormatTime(text, sizeof(text), "%Y");
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "buffer too small") {
		t.Errorf("Start() = %v, want the buffer error", err)
	}
}

func TestTimeNatives_ParseTimeReadsTheDateInUTC(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	PrintToServer("%d", ParseTime("2023-11-14 22:13:20", "%Y-%m-%d %H:%M:%S"));
	PrintToServer("%d", ParseTime("Nov 14 2023 10:13:20 PM", "%b %d %Y %I:%M:%S %p"));
	PrintToServer("%d", ParseTime("11/14/2023 - 22:13:20", NULL_STRING));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"1700000000", "1700000000", "1700000000"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestTimeNatives_ParseTimeRaisesAnErrorForTextNotInTheFormat(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	ParseTime("yesterday", "%Y-%m-%d");
}
`)

	if err := s.Start(); err == nil || !strings.Contains(err.Error(), "invalid date/time string") {
		t.Errorf("Start() = %v, want the parse error", err)
	}
}

func TestTimeNatives_TickNativesFollowTheFramesRun(t *testing.T) {
	s := loadServer(t, `
public void Report()
{
	PrintToServer("%d %.3f %.2f %d", GetSysTickCount(), GetTickInterval(), GetTickedTime(), IsServerProcessing());
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if err := s.RunFrames(100); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Plugin().InvokeName("Report"); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"1500 0.015 1.50 1"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestTimeNatives_MapTimeLeftCountsDownFromTheTimeLimit(t *testing.T) {
	s := loadServer(t, `
public void OnMapTimeLeftChanged() { PrintToServer("changed"); }

public void Report()
{
	int limit, left;
	GetMapTimeLimit(limit);
	GetMapTimeLeft(left);
	PrintToServer("%d %d", limit, left);
}

public void Extend()
{
	ExtendMapTimeLimit(600);
}
`)
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Plugin().InvokeName("Report"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetConVar("mp_timelimit", "30"); err != nil {
		t.Fatal(err)
	}
	if err := s.StartMap("cp_well"); err != nil {
		t.Fatal(err)
	}

	if err := s.Advance(60); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Report", "Extend", "Report"} {
		if _, err := s.Plugin().InvokeName(name); err != nil {
			t.Fatal(err)
		}
	}

	if got, want := s.Output(), []string{"0 -1", "30 1740", "changed", "40 2340"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
