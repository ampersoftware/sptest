package sourcemod

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/pkg/keyvalues"
	"github.com/ampersoftware/sptest/pkg/vm"
)

func newKeyValuesNatives(s *server) *keyValuesNatives {
	return &keyValuesNatives{s: s}
}

// keyValuesNatives implements the KeyValues methodmap.
type keyValuesNatives struct {
	s *server
}

func (n *keyValuesNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"KeyValues.KeyValues":        n.create,
		"CreateKeyValues":            n.create,
		"KeyValues.ImportFromFile":   n.importFromFile,
		"FileToKeyValues":            n.importFromFile,
		"KeyValues.ImportFromString": n.importFromString,
		"KeyValues.JumpToKey":        n.jumpToKey,
		"KvJumpToKey":                n.jumpToKey,
		"KeyValues.GotoFirstSubKey":  n.gotoFirstSubKey,
		"KvGotoFirstSubKey":          n.gotoFirstSubKey,
		"KeyValues.GotoNextKey":      n.gotoNextKey,
		"KvGotoNextKey":              n.gotoNextKey,
		"KeyValues.GoBack":           n.goBack,
		"KvGoBack":                   n.goBack,
		"KeyValues.Rewind":           n.rewind,
		"KvRewind":                   n.rewind,
		"KeyValues.GetSectionName":   n.getSectionName,
		"KvGetSectionName":           n.getSectionName,
		"KeyValues.SetSectionName":   n.setSectionName,
		"KeyValues.GetString":        n.getString,
		"KvGetString":                n.getString,
		"KeyValues.GetNum":           n.getNum,
		"KvGetNum":                   n.getNum,
		"KeyValues.GetFloat":         n.getFloat,
		"KvGetFloat":                 n.getFloat,
		"KeyValues.SetString":        n.setString,
		"KeyValues.SetNum":           n.setNum,
		"KeyValues.SetFloat":         n.setFloat,
		"KeyValues.NodesInStack":     n.nodesInStack,
	}
}

// kv returns the KeyValues behind handle argument 1.
func (n *keyValuesNatives) kv(c vm.Call) *keyValues {
	k, ok := n.s.handles.get(c, 1).(*keyValues)
	if !ok {
		c.Throw("handle %x is not a KeyValues", c.Arg(1))
	}
	return k
}

// key returns string argument i, treating NULL_STRING as "".
func (n *keyValuesNatives) key(c vm.Call, i int) string {
	if c.Plugin().IsNullString(c.Arg(i)) {
		return ""
	}
	return c.String(i)
}

// KeyValues(const char[] name, const char[] firstKey="", const char[] firstValue="")
func (n *keyValuesNatives) create(c vm.Call) int32 {
	root := keyvalues.NewSection(c.String(1))
	if c.Count() >= 3 && c.String(2) != "" {
		root.Add(keyvalues.NewKey(c.String(2), c.String(3)))
	}
	return n.s.handles.alloc(newKeyValues(root))
}

// load replaces the tree's contents with the first section of parsed text,
// keeping the root's name, like SourceMod.
func (n *keyValuesNatives) load(k *keyValues, text string) bool {
	parsed, err := keyvalues.Parse(text)
	if err != nil || len(parsed.Children) == 0 {
		return false
	}
	k.root.Children = parsed.Children[0].Children
	k.root.Section = true
	k.rewind()
	return true
}

// ImportFromFile(const char[] file) reads a path relative to the game root.
func (n *keyValuesNatives) importFromFile(c vm.Call) int32 {
	k := n.kv(c)
	path := c.String(2)
	if !filepath.IsAbs(path) {
		path = filepath.Join(n.s.gameRoot, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	return vm.Bool(n.load(k, string(data)))
}

// ImportFromString(const char[] buffer, const char[] resourceName="StringToKeyValues")
func (n *keyValuesNatives) importFromString(c vm.Call) int32 {
	return vm.Bool(n.load(n.kv(c), c.String(2)))
}

// JumpToKey(const char[] key, bool create=false)
func (n *keyValuesNatives) jumpToKey(c vm.Call) int32 {
	create := c.Count() >= 3 && c.Bool(3)
	return vm.Bool(n.kv(c).jumpToKey(c.String(2), create))
}

// GotoFirstSubKey(bool keyOnly=true)
func (n *keyValuesNatives) gotoFirstSubKey(c vm.Call) int32 {
	keyOnly := c.Count() < 2 || c.Bool(2)
	return vm.Bool(n.kv(c).gotoFirstSubKey(keyOnly))
}

// GotoNextKey(bool keyOnly=true)
func (n *keyValuesNatives) gotoNextKey(c vm.Call) int32 {
	keyOnly := c.Count() < 2 || c.Bool(2)
	return vm.Bool(n.kv(c).gotoNextKey(keyOnly))
}

// GoBack()
func (n *keyValuesNatives) goBack(c vm.Call) int32 {
	return vm.Bool(n.kv(c).goBack())
}

// Rewind()
func (n *keyValuesNatives) rewind(c vm.Call) int32 {
	n.kv(c).rewind()
	return 0
}

// GetSectionName(char[] section, int maxlength)
func (n *keyValuesNatives) getSectionName(c vm.Call) int32 {
	c.SetString(2, c.Arg(3), n.kv(c).current().Key)
	return 1
}

// SetSectionName(const char[] section)
func (n *keyValuesNatives) setSectionName(c vm.Call) int32 {
	n.kv(c).current().Key = c.String(2)
	return 0
}

// GetString(const char[] key, char[] value, int maxlength, const char[] defvalue="")
func (n *keyValuesNatives) getString(c vm.Call) int32 {
	value, ok := n.kv(c).value(n.key(c, 2))
	if !ok {
		value = ""
		if c.Count() >= 5 {
			value = c.String(5)
		}
	}
	c.SetString(3, c.Arg(4), value)
	return 0
}

// GetNum(const char[] key, int defvalue=0)
func (n *keyValuesNatives) getNum(c vm.Call) int32 {
	value, ok := n.kv(c).value(n.key(c, 2))
	if !ok {
		if c.Count() >= 3 {
			return c.Arg(3)
		}
		return 0
	}
	return n.s.formatter.atoi(value)
}

// GetFloat(const char[] key, float defvalue=0.0)
func (n *keyValuesNatives) getFloat(c vm.Call) int32 {
	value, ok := n.kv(c).value(n.key(c, 2))
	if !ok {
		if c.Count() >= 3 {
			return c.Arg(3)
		}
		return 0
	}
	return vm.Float(n.s.formatter.atof(value))
}

// SetString(const char[] key, const char[] value)
func (n *keyValuesNatives) setString(c vm.Call) int32 {
	n.kv(c).setValue(n.key(c, 2), c.String(3))
	return 0
}

// SetNum(const char[] key, int value)
func (n *keyValuesNatives) setNum(c vm.Call) int32 {
	n.kv(c).setValue(n.key(c, 2), strconv.Itoa(int(c.Arg(3))))
	return 0
}

// SetFloat(const char[] key, float value)
func (n *keyValuesNatives) setFloat(c vm.Call) int32 {
	n.kv(c).setValue(n.key(c, 2), strings.TrimRight(strconv.FormatFloat(float64(c.Float(3)), 'f', 6, 32), "0"))
	return 0
}

// NodesInStack()
func (n *keyValuesNatives) nodesInStack(c vm.Call) int32 {
	return int32(len(n.kv(c).path) - 1)
}
