package sourcemod

import (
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
	text = strings.TrimSpace(text)
	end := 0
	for end < len(text) && (text[end] >= '0' && text[end] <= '9' || end == 0 && (text[end] == '-' || text[end] == '+')) {
		end++
	}
	number, err := strconv.ParseInt(text[:end], 10, 64)
	if err != nil {
		return 0
	}
	return int32(number)
}

// atof parses a leading float like C's atof, returning 0 when there is none.
func (f *formatter) atof(text string) float32 {
	text = strings.TrimSpace(text)
	for end := len(text); end > 0; end-- {
		number, err := strconv.ParseFloat(text[:end], 32)
		if err == nil {
			return float32(number)
		}
	}
	return 0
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
