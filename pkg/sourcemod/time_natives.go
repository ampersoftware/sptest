package sourcemod

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ampersoftware/sptest/pkg/vm"
)

// defaultDateTimeFormat is sm_datetime_format's default, which FormatTime
// and ParseTime use when passed NULL_STRING.
const defaultDateTimeFormat = "%m/%d/%Y - %H:%M:%S"

func newTimeNatives(s *server) *timeNatives {
	return &timeNatives{s: s}
}

// timeNatives implements the clock natives of sourcemod.inc and the map
// time natives of timers.inc. The server's clock starts at a fixed time and
// moves with game time, and dates are in UTC, so tests are deterministic.
type timeNatives struct {
	s *server
}

func (n *timeNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GetTime":            n.getTime,
		"FormatTime":         n.formatTime,
		"ParseTime":          n.parseTime,
		"GetSysTickCount":    n.getSysTickCount,
		"GetTickInterval":    n.getTickInterval,
		"GetTickedTime":      n.getTickedTime,
		"IsServerProcessing": n.isServerProcessing,
		"GetMapTimeLimit":    n.getMapTimeLimit,
		"GetMapTimeLeft":     n.getMapTimeLeft,
		"ExtendMapTimeLimit": n.extendMapTimeLimit,
	}
}

// GetTime(int bigStamp[2]={0,0})
func (n *timeNatives) getTime(c vm.Call) int32 {
	stamp := n.s.Time().Unix()
	if c.Count() >= 1 {
		c.SetArray(1, []int32{int32(stamp), int32(stamp >> 32)})
	}
	return int32(stamp)
}

// format returns format argument i, or sm_datetime_format for NULL_STRING.
func (n *timeNatives) format(c vm.Call, i int) string {
	if c.Plugin().IsNullString(c.Arg(i)) {
		return defaultDateTimeFormat
	}
	return c.String(i)
}

// FormatTime(char[] buffer, int maxlength, const char[] format, int stamp=-1)
func (n *timeNatives) formatTime(c vm.Call) int32 {
	at := n.s.Time()
	if c.Count() >= 4 && c.Int(4) != -1 {
		at = time.Unix(int64(c.Int(4)), 0).UTC()
	}
	text, err := n.strftime(n.format(c, 3), at)
	if err != nil {
		c.Throw("%v", err)
	}
	if len(text)+1 > c.Int(2) {
		c.Throw("format string too long or buffer too small")
	}
	c.SetString(1, c.Arg(2), text)
	return 0
}

// strftime formats at the way C's strftime does in the "C" locale.
func (n *timeNatives) strftime(format string, at time.Time) (string, error) {
	var out strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			out.WriteByte(format[i])
			continue
		}
		i++
		if i >= len(format) {
			return "", fmt.Errorf("invalid time format %q", format)
		}
		_, week := at.ISOWeek()
		switch format[i] {
		case 'a':
			out.WriteString(at.Format("Mon"))
		case 'A':
			out.WriteString(at.Format("Monday"))
		case 'b', 'h':
			out.WriteString(at.Format("Jan"))
		case 'B':
			out.WriteString(at.Format("January"))
		case 'c':
			out.WriteString(at.Format("Mon Jan  2 15:04:05 2006"))
		case 'C':
			fmt.Fprintf(&out, "%02d", at.Year()/100)
		case 'd':
			fmt.Fprintf(&out, "%02d", at.Day())
		case 'D':
			out.WriteString(at.Format("01/02/06"))
		case 'e':
			fmt.Fprintf(&out, "%2d", at.Day())
		case 'F':
			out.WriteString(at.Format("2006-01-02"))
		case 'H':
			fmt.Fprintf(&out, "%02d", at.Hour())
		case 'I':
			fmt.Fprintf(&out, "%02d", (at.Hour()+11)%12+1)
		case 'j':
			fmt.Fprintf(&out, "%03d", at.YearDay())
		case 'm':
			fmt.Fprintf(&out, "%02d", int(at.Month()))
		case 'M':
			fmt.Fprintf(&out, "%02d", at.Minute())
		case 'n':
			out.WriteByte('\n')
		case 'p':
			out.WriteString(at.Format("PM"))
		case 'r':
			out.WriteString(at.Format("03:04:05 PM"))
		case 'R':
			out.WriteString(at.Format("15:04"))
		case 'S':
			fmt.Fprintf(&out, "%02d", at.Second())
		case 't':
			out.WriteByte('\t')
		case 'T', 'X':
			out.WriteString(at.Format("15:04:05"))
		case 'u':
			fmt.Fprintf(&out, "%d", (int(at.Weekday())+6)%7+1)
		case 'V':
			fmt.Fprintf(&out, "%02d", week)
		case 'w':
			fmt.Fprintf(&out, "%d", int(at.Weekday()))
		case 'x':
			out.WriteString(at.Format("01/02/06"))
		case 'y':
			fmt.Fprintf(&out, "%02d", at.Year()%100)
		case 'Y':
			fmt.Fprintf(&out, "%d", at.Year())
		case 'z':
			out.WriteString("+0000")
		case 'Z':
			out.WriteString("UTC")
		case '%':
			out.WriteByte('%')
		default:
			return "", fmt.Errorf("invalid time format %q", format)
		}
	}
	return out.String(), nil
}

// ParseTime(const char[] dateTime, const char[] format)
func (n *timeNatives) parseTime(c vm.Call) int32 {
	stamp, err := n.strptime(c.String(1), n.format(c, 2))
	if err != nil {
		c.Throw("%v", err)
	}
	return int32(stamp)
}

// strptime parses text the way std::get_time does, from a zeroed tm, and
// returns the UTC timestamp it names.
func (n *timeNatives) strptime(text, format string) (int64, error) {
	year, month, day, hour, minute, second, pm := 1900, 1, 0, 0, 0, 0, -1
	invalid := fmt.Errorf("invalid date/time string %q for format %q", text, format)
	pos := 0
	number := func(digits int) (int, bool) {
		start := pos
		for pos < len(text) && pos-start < digits && text[pos] >= '0' && text[pos] <= '9' {
			pos++
		}
		value, err := strconv.Atoi(text[start:pos])
		return value, err == nil
	}
	name := func(names []string) (int, bool) {
		for i, full := range names {
			for _, candidate := range []string{full, full[:min(3, len(full))]} {
				if len(text)-pos >= len(candidate) && strings.EqualFold(text[pos:pos+len(candidate)], candidate) {
					pos += len(candidate)
					return i, true
				}
			}
		}
		return 0, false
	}
	months := []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	days := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	for i := 0; i < len(format); i++ {
		if n.s.formatter.isSpace(format[i]) {
			for pos < len(text) && n.s.formatter.isSpace(text[pos]) {
				pos++
			}
			continue
		}
		if format[i] != '%' || i+1 >= len(format) {
			if pos >= len(text) || text[pos] != format[i] {
				return 0, invalid
			}
			pos++
			continue
		}
		i++
		ok := true
		switch format[i] {
		case 'Y':
			year, ok = number(4)
		case 'y':
			year, ok = number(2)
			if year < 69 {
				year += 2000
			} else {
				year += 1900
			}
		case 'm':
			month, ok = number(2)
		case 'd', 'e':
			day, ok = number(2)
		case 'H':
			hour, ok = number(2)
		case 'I':
			hour, ok = number(2)
			hour %= 12
		case 'M':
			minute, ok = number(2)
		case 'S':
			second, ok = number(2)
		case 'b', 'B', 'h':
			month, ok = name(months)
			month++
		case 'a', 'A':
			_, ok = name(days)
		case 'p':
			pm, ok = name([]string{"AM", "PM"})
		case '%':
			ok = pos < len(text) && text[pos] == '%'
			pos++
		default:
			return 0, fmt.Errorf("invalid time format %q", format)
		}
		if !ok {
			return 0, invalid
		}
	}
	if pm == 1 {
		hour += 12
	}
	return time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC).Unix(), nil
}

// GetSysTickCount() returns the milliseconds since the server started.
func (n *timeNatives) getSysTickCount(vm.Call) int32 {
	return int32(n.s.elapsed().Milliseconds())
}

// GetTickInterval()
func (n *timeNatives) getTickInterval(vm.Call) int32 {
	return vm.Float(n.s.game.tickInterval)
}

// GetTickedTime()
func (n *timeNatives) getTickedTime(vm.Call) int32 {
	return vm.Float(n.s.gameTime)
}

// IsServerProcessing() is always true: the fake server never hibernates.
func (n *timeNatives) isServerProcessing(vm.Call) int32 {
	return 1
}

// GetMapTimeLimit(int &time) stores mp_timelimit, in minutes.
func (n *timeNatives) getMapTimeLimit(c vm.Call) int32 {
	c.SetRef(1, int32(n.s.timeLimit().Int()))
	return 1
}

// GetMapTimeLeft(int &timeleft) stores the seconds until mp_timelimit ends
// the map, or -1 when there is no time limit.
func (n *timeNatives) getMapTimeLeft(c vm.Call) int32 {
	limit := n.s.timeLimit().Float()
	if limit <= 0 {
		c.SetRef(1, -1)
		return 1
	}
	c.SetRef(1, int32(n.s.mapStarted+limit*60-n.s.gameTime))
	return 1
}

// ExtendMapTimeLimit(int time) adds time seconds to mp_timelimit and fires
// OnMapTimeLeftChanged.
func (n *timeNatives) extendMapTimeLimit(c vm.Call) int32 {
	if c.Int(1) == 0 {
		return 1
	}
	limit := n.s.timeLimit()
	limit.SetString(strconv.FormatFloat(float64(limit.Float()+float32(c.Int(1))/60), 'f', -1, 32))
	n.s.forward("OnMapTimeLeftChanged")
	return 1
}
