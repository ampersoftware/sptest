package sourcemod

import (
	"errors"
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newFormatter(s *server) *formatter {
	return &formatter{s: s}
}

// formatter implements SourceMod's Format specifiers and the C number parsing
// natives rely on.
type formatter struct {
	s *server
}

// format formats the string in argument fmtArg with the variadic arguments
// after it. Variadic arguments are passed by reference, so each is an address.
func (f *formatter) format(c vm.Call, fmtArg int) string {
	var args []int32
	for i := fmtArg + 1; i <= c.Count(); i++ {
		args = append(args, c.Arg(i))
	}
	return f.render(c, c.String(fmtArg), args)
}

// vformat formats format with the variadic arguments of the plugin function
// that called the native, from its argument varpos on, like VFormat.
func (f *formatter) vformat(c vm.Call, format string, varpos int) string {
	if varpos < 1 || varpos > c.LocalCount()+1 {
		c.Throw("argument index %d is invalid (the function was passed %d)", varpos, c.LocalCount())
	}
	var args []int32
	for i := varpos; i <= c.LocalCount(); i++ {
		args = append(args, c.LocalArg(i))
	}
	return f.render(c, format, args)
}

// render formats format with args, the addresses of the values its specifiers take.
func (f *formatter) render(c vm.Call, format string, args []int32) string {
	next := 0
	arg := func() int32 {
		if next >= len(args) {
			c.Throw("not enough arguments for format string %q", format)
		}
		next++
		return args[next-1]
	}

	var out strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			out.WriteByte(format[i])
			continue
		}
		i++
		if i >= len(format) {
			break
		}
		left, zero := false, false
		for ; i < len(format) && (format[i] == '-' || format[i] == '0'); i++ {
			left = left || format[i] == '-'
			zero = zero || format[i] == '0'
		}
		width := 0
		for ; i < len(format) && format[i] >= '0' && format[i] <= '9'; i++ {
			width = width*10 + int(format[i]-'0')
		}
		precision := -1
		if i < len(format) && format[i] == '.' {
			precision = 0
			for i++; i < len(format) && format[i] >= '0' && format[i] <= '9'; i++ {
				precision = precision*10 + int(format[i]-'0')
			}
		}
		if i >= len(format) {
			break
		}

		var text string
		numeric := true
		switch format[i] {
		case '%':
			out.WriteByte('%')
			continue
		case 'd', 'i':
			text = strconv.Itoa(int(c.Plugin().ReadCell(arg())))
		case 'u':
			text = strconv.FormatUint(uint64(uint32(c.Plugin().ReadCell(arg()))), 10)
		case 'b':
			text = strconv.FormatUint(uint64(uint32(c.Plugin().ReadCell(arg()))), 2)
		case 'x':
			text = strconv.FormatUint(uint64(uint32(c.Plugin().ReadCell(arg()))), 16)
		case 'X':
			text = strings.ToUpper(strconv.FormatUint(uint64(uint32(c.Plugin().ReadCell(arg()))), 16))
		case 'c':
			text, numeric = string(rune(c.Plugin().ReadCell(arg()))), false
		case 'f':
			if precision < 0 {
				precision = 6
			}
			value := vm.CellFloat(c.Plugin().ReadCell(arg()))
			text = strconv.FormatFloat(float64(value), 'f', precision, 32)
		case 's', 't', 'T':
			text, numeric = c.Plugin().ReadString(arg()), false
			if precision >= 0 && precision < len(text) {
				text = text[:precision]
			}
		case 'N':
			text, numeric = f.clientName(c, int(c.Plugin().ReadCell(arg()))), false
		case 'L':
			text, numeric = f.clientLog(c, int(c.Plugin().ReadCell(arg()))), false
		default:
			c.Throw("invalid format specifier %%%c", format[i])
		}
		for len(text) < width {
			switch {
			case left:
				text += " "
			case zero && numeric:
				if strings.HasPrefix(text, "-") {
					text = "-0" + text[1:]
				} else {
					text = "0" + text
				}
			default:
				text = " " + text
			}
		}
		out.WriteString(text)
	}
	return out.String()
}

// atoi parses leading digits like C's atoi, returning 0 when there are none.
func (f *formatter) atoi(text string) int32 {
	value, _ := f.strtol(text, 10)
	return int32(value)
}

// atof parses a leading float like C's atof, returning 0 when there is none.
func (f *formatter) atof(text string) float32 {
	value, _ := f.strtod(text)
	return value
}

// strtol parses a leading integer in base like C's strtoll: leading
// whitespace and a sign are skipped, base 16 accepts a 0x prefix and base 0
// picks the base from the prefix (0x for 16, 0 for 8, else 10). It returns
// the value and how many bytes it read, 0 when there is no number.
func (f *formatter) strtol(text string, base int) (int64, int) {
	i := 0
	for i < len(text) && f.isSpace(text[i]) {
		i++
	}
	negative := false
	if i < len(text) && (text[i] == '-' || text[i] == '+') {
		negative = text[i] == '-'
		i++
	}
	hasHexPrefix := i+1 < len(text) && text[i] == '0' && (text[i+1] == 'x' || text[i+1] == 'X') &&
		i+2 < len(text) && f.digit(text[i+2]) < 16
	switch {
	case (base == 0 || base == 16) && hasHexPrefix:
		base = 16
		i += 2
	case base == 0 && i < len(text) && text[i] == '0':
		base = 8
	case base == 0:
		base = 10
	}
	if base < 2 || base > 36 {
		return 0, 0
	}
	start := i
	var value uint64
	for ; i < len(text); i++ {
		d := f.digit(text[i])
		if d >= base {
			break
		}
		if value <= (1<<63)/uint64(base) {
			value = value*uint64(base) + uint64(d)
		}
	}
	if i == start {
		return 0, 0
	}
	if value > 1<<63-1 && !negative {
		value = 1<<63 - 1
	}
	if value > 1<<63 {
		value = 1 << 63
	}
	if negative {
		return -int64(value), i
	}
	return int64(value), i
}

// digit returns the value of b as a digit in bases up to 36, or 36 when it is none.
func (f *formatter) digit(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'z':
		return int(b-'a') + 10
	case b >= 'A' && b <= 'Z':
		return int(b-'A') + 10
	}
	return 36
}

// isSpace reports whether b is whitespace to C's isspace.
func (f *formatter) isSpace(b byte) bool {
	return b == 32 || b >= 9 && b <= 13 // space, tab, newline, vertical tab, form feed, carriage return
}

// strtod parses a leading float like C's strtod and returns it with how many
// bytes it read, 0 when there is no number.
func (f *formatter) strtod(text string) (float32, int) {
	i := 0
	for i < len(text) && f.isSpace(text[i]) {
		i++
	}
	start := i
	if i < len(text) && (text[i] == '-' || text[i] == '+') {
		i++
	}
	digits := 0
	for ; i < len(text) && text[i] >= '0' && text[i] <= '9'; i++ {
		digits++
	}
	if i < len(text) && text[i] == '.' {
		i++
		for ; i < len(text) && text[i] >= '0' && text[i] <= '9'; i++ {
			digits++
		}
	}
	if digits == 0 {
		return 0, 0
	}
	if i < len(text) && (text[i] == 'e' || text[i] == 'E') {
		exponent := i + 1
		if exponent < len(text) && (text[exponent] == '-' || text[exponent] == '+') {
			exponent++
		}
		if exponent < len(text) && text[exponent] >= '0' && text[exponent] <= '9' {
			for i = exponent; i < len(text) && text[i] >= '0' && text[i] <= '9'; i++ {
			}
		}
	}
	number, err := strconv.ParseFloat(strings.TrimSuffix(text[start:i], "."), 32)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return 0, 0
	}
	return float32(number), i
}

// itoa formats number in base 10.
func (f *formatter) itoa(number int32) string {
	return strconv.Itoa(int(number))
}

// client returns the connected client in slot index, raising SourceMod's
// error for anything else. Formatting without a server (for natives a test
// host adds) knows no clients.
func (f *formatter) client(c vm.Call, index int) *client {
	if f.s == nil || index < 1 || index > f.s.maxClients {
		c.Throw("client index %d is invalid", index)
	}
	cl := f.s.clients[index]
	if cl == nil {
		c.Throw("client %d is not connected", index)
	}
	return cl
}

// clientName renders %N: the client's name, or "Console" for 0.
func (f *formatter) clientName(c vm.Call, index int) string {
	if index == 0 {
		return "Console"
	}
	return f.client(c, index).name
}

// clientLog renders %L the way logs identify a player: name<userid><auth><>.
func (f *formatter) clientLog(c vm.Call, index int) string {
	if index == 0 {
		return "Console<0><Console><Console>"
	}
	cl := f.client(c, index)
	auth, _ := cl.authID(authIDSteam3)
	if cl.fake() {
		auth = "BOT"
	}
	return cl.name + "<" + strconv.Itoa(int(cl.userID)) + "><" + auth + "><>"
}
