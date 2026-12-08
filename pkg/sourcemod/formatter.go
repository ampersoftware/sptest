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
	format := c.String(fmtArg)
	next := fmtArg + 1
	arg := func() int {
		if next > c.Count() {
			c.Throw("not enough arguments for format string %q", format)
		}
		next++
		return next - 1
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
			text = strconv.Itoa(int(c.Plugin().ReadCell(c.Arg(arg()))))
		case 'u':
			text = strconv.FormatUint(uint64(uint32(c.Plugin().ReadCell(c.Arg(arg())))), 10)
		case 'b':
			text = strconv.FormatUint(uint64(uint32(c.Plugin().ReadCell(c.Arg(arg())))), 2)
		case 'x':
			text = strconv.FormatUint(uint64(uint32(c.Plugin().ReadCell(c.Arg(arg())))), 16)
		case 'X':
			text = strings.ToUpper(strconv.FormatUint(uint64(uint32(c.Plugin().ReadCell(c.Arg(arg())))), 16))
		case 'c':
			text, numeric = string(rune(c.Plugin().ReadCell(c.Arg(arg())))), false
		case 'f':
			if precision < 0 {
				precision = 6
			}
			value := vm.CellFloat(c.Plugin().ReadCell(c.Arg(arg())))
			text = strconv.FormatFloat(float64(value), 'f', precision, 32)
		case 's', 't', 'T':
			text, numeric = c.String(arg()), false
			if precision >= 0 && precision < len(text) {
				text = text[:precision]
			}
		case 'N', 'L':
			client := c.Plugin().ReadCell(c.Arg(arg()))
			text, numeric = "Console", false
			if client != 0 {
				text = "Player " + strconv.Itoa(int(client))
			}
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
