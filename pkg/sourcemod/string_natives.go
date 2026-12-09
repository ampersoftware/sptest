package sourcemod

import (
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newStringNatives(s *server) *stringNatives {
	return &stringNatives{s: s}
}

// stringNatives implements the string.inc natives beyond the basic ones in
// coreNatives: parsing and printing numbers, splitting, trimming, replacing
// and classifying characters. Like SourceMod, they work on bytes, not runes.
type stringNatives struct {
	s *server
}

func (n *stringNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"StringToIntEx":   n.stringToIntEx,
		"StringToInt64":   n.stringToInt64,
		"Int64ToString":   n.int64ToString,
		"StringToFloatEx": n.stringToFloatEx,
		"FloatToString":   n.floatToString,
		"BreakString":     n.breakString,
		"TrimString":      n.trimString,
		"SplitString":     n.splitString,
		"ReplaceString":   n.replaceString,
		"ReplaceStringEx": n.replaceStringEx,
		"GetCharBytes":    n.getCharBytes,
		"IsCharAlpha":     n.isCharAlpha,
		"IsCharNumeric":   n.isCharNumeric,
		"IsCharSpace":     n.isCharSpace,
		"IsCharMB":        n.isCharMB,
		"IsCharUpper":     n.isCharUpper,
		"IsCharLower":     n.isCharLower,
		"StripQuotes":     n.stripQuotes,
	}
}

// base returns the optional nBase argument i, 10 when it is missing.
func (n *stringNatives) base(c vm.Call, i int) int {
	if c.Count() >= i {
		return c.Int(i)
	}
	return 10
}

// StringToIntEx(const char[] str, int &result, int nBase=10) returns the bytes read.
func (n *stringNatives) stringToIntEx(c vm.Call) int32 {
	value, read := n.s.formatter.strtol(c.String(1), n.base(c, 3))
	c.SetRef(2, int32(value))
	return int32(read)
}

// StringToInt64(const char[] str, int result[2], int nBase=10) stores the low
// then the high 32 bits and returns the bytes read.
func (n *stringNatives) stringToInt64(c vm.Call) int32 {
	value, read := n.s.formatter.strtol(c.String(1), n.base(c, 3))
	c.SetArray(2, []int32{int32(value), int32(value >> 32)})
	return int32(read)
}

// Int64ToString(const int num[2], char[] str, int maxlength)
func (n *stringNatives) int64ToString(c vm.Call) int32 {
	cells := c.Array(1, 2)
	value := int64(cells[1])<<32 | int64(uint32(cells[0]))
	return c.SetString(2, c.Arg(3), strconv.FormatInt(value, 10))
}

// StringToFloatEx(const char[] str, float &result) returns the bytes read.
func (n *stringNatives) stringToFloatEx(c vm.Call) int32 {
	value, read := n.s.formatter.strtod(c.String(1))
	c.SetRefFloat(2, value)
	return int32(read)
}

// FloatToString(float num, char[] str, int maxlength) prints like "%f".
func (n *stringNatives) floatToString(c vm.Call) int32 {
	return c.SetString(2, c.Arg(3), strconv.FormatFloat(float64(c.Float(1)), 'f', 6, 32))
}

// BreakString(const char[] source, char[] arg, int argLen) copies the first
// argument (space-separated, or a quoted string) and returns where the next
// one starts, or -1 when nothing follows.
func (n *stringNatives) breakString(c vm.Call) int32 {
	source := c.String(1)
	i := 0
	for i < len(source) && n.s.formatter.isSpace(source[i]) {
		i++
	}
	start := i
	var arg string
	if i < len(source) && source[i] == '"' {
		i++
		start = i
		for i < len(source) && source[i] != '"' {
			i++
		}
		arg = source[start:i]
		if i < len(source) {
			i++
		}
	} else {
		for i < len(source) && !n.s.formatter.isSpace(source[i]) {
			i++
		}
		arg = source[start:i]
	}
	c.SetString(2, c.Arg(3), arg)
	for i < len(source) && n.s.formatter.isSpace(source[i]) {
		i++
	}
	if i >= len(source) {
		return -1
	}
	return int32(i)
}

// TrimString(char[] str) removes leading and trailing whitespace and returns
// the bytes written.
func (n *stringNatives) trimString(c vm.Call) int32 {
	text := c.String(1)
	trimmed := strings.TrimFunc(text, func(r rune) bool { return r < 128 && n.s.formatter.isSpace(byte(r)) })
	return c.SetString(1, int32(len(text)+1), trimmed)
}

// SplitString(const char[] source, const char[] split, char[] part, int partLen)
// copies source up to split and returns the index after split, or -1.
func (n *stringNatives) splitString(c vm.Call) int32 {
	source, split := c.String(1), c.String(2)
	index := strings.Index(source, split)
	if index < 0 || split == "" {
		return -1
	}
	c.SetString(3, c.Arg(4), source[:index])
	return int32(index + len(split))
}

// find returns the index of search in text at or after from, ignoring ASCII
// case unless caseSensitive, or -1.
func (n *stringNatives) find(text, search string, from int, caseSensitive bool) int {
	if caseSensitive {
		if index := strings.Index(text[from:], search); index >= 0 {
			return from + index
		}
		return -1
	}
	for i := from; i+len(search) <= len(text); i++ {
		if strings.EqualFold(text[i:i+len(search)], search) {
			return i
		}
	}
	return -1
}

// ReplaceString(char[] text, int maxlength, const char[] search, const char[] replace, bool caseSensitive=true)
// returns the number of replacements.
func (n *stringNatives) replaceString(c vm.Call) int32 {
	text, search, replace := c.String(1), c.String(3), c.String(4)
	if search == "" {
		c.Throw("cannot replace searches of empty strings")
	}
	caseSensitive := c.Count() < 5 || c.Bool(5)
	var out strings.Builder
	count, from := 0, 0
	for {
		index := n.find(text, search, from, caseSensitive)
		if index < 0 {
			break
		}
		out.WriteString(text[from:index])
		out.WriteString(replace)
		from = index + len(search)
		count++
	}
	out.WriteString(text[from:])
	c.SetString(1, c.Arg(2), out.String())
	return int32(count)
}

// ReplaceStringEx(char[] text, int maxlength, const char[] search, const char[] replace,
// int searchLen=-1, int replaceLen=-1, bool caseSensitive=true) replaces the
// first match and returns the index where the replacement ends, or -1.
func (n *stringNatives) replaceStringEx(c vm.Call) int32 {
	text, search, replace := c.String(1), c.String(3), c.String(4)
	if c.Count() >= 5 && c.Int(5) >= 0 && c.Int(5) < len(search) {
		search = search[:c.Int(5)]
	}
	if c.Count() >= 6 && c.Int(6) >= 0 && c.Int(6) < len(replace) {
		replace = replace[:c.Int(6)]
	}
	if search == "" {
		c.Throw("cannot replace searches of empty strings")
	}
	index := n.find(text, search, 0, c.Count() < 7 || c.Bool(7))
	if index < 0 {
		return -1
	}
	c.SetString(1, c.Arg(2), text[:index]+replace+text[index+len(search):])
	return int32(min(index+len(replace), c.Int(2)-1))
}

// utf8Bytes returns how many bytes the UTF-8 character led by b uses, the way
// SourceMod reads a lead byte.
func (n *stringNatives) utf8Bytes(b byte) int32 {
	switch {
	case b&0x80 == 0:
		return 1
	case b&0x20 == 0:
		return 2
	case b&0x10 == 0:
		return 3
	}
	return 4
}

// GetCharBytes(const char[] source)
func (n *stringNatives) getCharBytes(c vm.Call) int32 {
	source := c.String(1)
	if source == "" {
		return 1
	}
	return n.utf8Bytes(source[0])
}

// IsCharMB(int chr) returns 0 for ASCII, else the character's byte count.
func (n *stringNatives) isCharMB(c vm.Call) int32 {
	if bytes := n.utf8Bytes(byte(c.Arg(1))); bytes > 1 {
		return bytes
	}
	return 0
}

// char returns argument 1 as an ASCII character, and false for anything else.
func (n *stringNatives) char(c vm.Call) (byte, bool) {
	chr := c.Arg(1)
	return byte(chr), chr >= 0 && chr < 128
}

// IsCharAlpha(int chr)
func (n *stringNatives) isCharAlpha(c vm.Call) int32 {
	b, ok := n.char(c)
	return vm.Bool(ok && (b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'))
}

// IsCharNumeric(int chr)
func (n *stringNatives) isCharNumeric(c vm.Call) int32 {
	b, ok := n.char(c)
	return vm.Bool(ok && b >= '0' && b <= '9')
}

// IsCharSpace(int chr)
func (n *stringNatives) isCharSpace(c vm.Call) int32 {
	b, ok := n.char(c)
	return vm.Bool(ok && n.s.formatter.isSpace(b))
}

// IsCharUpper(int chr)
func (n *stringNatives) isCharUpper(c vm.Call) int32 {
	b, ok := n.char(c)
	return vm.Bool(ok && b >= 'A' && b <= 'Z')
}

// IsCharLower(int chr)
func (n *stringNatives) isCharLower(c vm.Call) int32 {
	b, ok := n.char(c)
	return vm.Bool(ok && b >= 'a' && b <= 'z')
}

// StripQuotes(char[] text) removes one pair of surrounding quotes.
func (n *stringNatives) stripQuotes(c vm.Call) int32 {
	text := c.String(1)
	if len(text) < 2 || text[0] != '"' || text[len(text)-1] != '"' {
		return 0
	}
	c.SetString(1, int32(len(text)), text[1:len(text)-1])
	return 1
}
