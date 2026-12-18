package sourcemod

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ampersoftware/sptest/internal/keyvalues"
	"github.com/ampersoftware/sptest/pkg/vm"
)

func newKeyValuesNatives(s *server) *keyValuesNatives {
	return &keyValuesNatives{s: s, symbols: map[string]int32{}}
}

// keyValuesNatives implements the KeyValues methodmap and the Kv natives.
// Key names have symbols, shared by every KeyValues on the server and
// ignoring case like Valve's symbol table, handed out as they are asked for.
type keyValuesNatives struct {
	s       *server
	symbols map[string]int32 // by lower-cased name
	names   []string         // names by symbol - 1
}

func (n *keyValuesNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"KeyValues.KeyValues":          n.create,
		"CreateKeyValues":              n.create,
		"KeyValues.ImportFromFile":     n.importFromFile,
		"FileToKeyValues":              n.importFromFile,
		"KeyValues.ImportFromString":   n.importFromString,
		"KeyValues.JumpToKey":          n.jumpToKey,
		"KvJumpToKey":                  n.jumpToKey,
		"KeyValues.GotoFirstSubKey":    n.gotoFirstSubKey,
		"KvGotoFirstSubKey":            n.gotoFirstSubKey,
		"KeyValues.GotoNextKey":        n.gotoNextKey,
		"KvGotoNextKey":                n.gotoNextKey,
		"KeyValues.GoBack":             n.goBack,
		"KvGoBack":                     n.goBack,
		"KeyValues.Rewind":             n.rewind,
		"KvRewind":                     n.rewind,
		"KeyValues.GetSectionName":     n.getSectionName,
		"KvGetSectionName":             n.getSectionName,
		"KeyValues.SetSectionName":     n.setSectionName,
		"KvSetSectionName":             n.setSectionName,
		"KeyValues.GetString":          n.getString,
		"KvGetString":                  n.getString,
		"KeyValues.GetNum":             n.getNum,
		"KvGetNum":                     n.getNum,
		"KeyValues.GetFloat":           n.getFloat,
		"KvGetFloat":                   n.getFloat,
		"KeyValues.SetString":          n.setString,
		"KvSetString":                  n.setString,
		"KeyValues.SetNum":             n.setNum,
		"KvSetNum":                     n.setNum,
		"KeyValues.SetFloat":           n.setFloat,
		"KvSetFloat":                   n.setFloat,
		"KeyValues.NodesInStack":       n.nodesInStack,
		"KvNodesInStack":               n.nodesInStack,
		"KeyValues.SetColor":           n.setColor,
		"KvSetColor":                   n.setColor,
		"KeyValues.GetColor":           n.getColor,
		"KvGetColor":                   n.getColor,
		"KeyValues.SetVector":          n.setVector,
		"KvSetVector":                  n.setVector,
		"KeyValues.GetVector":          n.getVector,
		"KvGetVector":                  n.getVector,
		"KeyValues.SetUInt64":          n.setUInt64,
		"KvSetUInt64":                  n.setUInt64,
		"KeyValues.GetUInt64":          n.getUInt64,
		"KvGetUInt64":                  n.getUInt64,
		"KeyValues.GetDataType":        n.getDataType,
		"KvGetDataType":                n.getDataType,
		"KeyValues.SavePosition":       n.savePosition,
		"KvSavePosition":               n.savePosition,
		"KeyValues.DeleteThis":         n.deleteThis,
		"KvDeleteThis":                 n.deleteThis,
		"KeyValues.DeleteKey":          n.deleteKey,
		"KvDeleteKey":                  n.deleteKey,
		"KeyValues.SetEscapeSequences": n.setEscapeSequences,
		"KvSetEscapeSequences":         n.setEscapeSequences,
		"KeyValues.GetSectionSymbol":   n.getSectionSymbol,
		"KvGetSectionSymbol":           n.getSectionSymbol,
		"KeyValues.GetNameSymbol":      n.getNameSymbol,
		"KvGetNameSymbol":              n.getNameSymbol,
		"KeyValues.JumpToKeySymbol":    n.jumpToKeySymbol,
		"KvJumpToKeySymbol":            n.jumpToKeySymbol,
		"KeyValues.FindKeyById":        n.findKeyByID,
		"KvFindKeyById":                n.findKeyByID,
		"KeyValues.Import":             n.importKeys,
		"KvCopySubkeys":                n.copySubkeys,
		"KeyValues.ExportToFile":       n.exportToFile,
		"KeyValuesToFile":              n.exportToFile,
		"KeyValues.ExportToString":     n.exportToString,
		"KeyValues.ExportLength.get":   n.exportLength,
		"StringToKeyValues":            n.importFromString,
	}
}

// kv returns the KeyValues behind handle argument 1.
func (n *keyValuesNatives) kv(c vm.Call) *keyValues {
	return n.kvArg(c, 1)
}

// kvArg returns the KeyValues behind handle argument i.
func (n *keyValuesNatives) kvArg(c vm.Call, i int) *keyValues {
	k, ok := n.s.handles.get(c, i).(*keyValues)
	if !ok {
		c.Throw("handle %x is not a KeyValues", c.Arg(i))
	}
	return k
}

// symbol returns the symbol of a key name, handing out the next one the
// first time the name is asked for.
func (n *keyValuesNatives) symbol(name string) int32 {
	key := strings.ToLower(name)
	if id, ok := n.symbols[key]; ok {
		return id
	}
	n.names = append(n.names, name)
	n.symbols[key] = int32(len(n.names))
	return n.symbols[key]
}

// child returns the child of the current node whose name has symbol id.
func (n *keyValuesNatives) child(k *keyValues, id int32) *keyvalues.Node {
	if id < 1 || int(id) > len(n.names) {
		return nil
	}
	return k.current().Child(n.names[id-1])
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
	value, ok := n.kv(c).text(n.key(c, 2))
	if !ok {
		value = ""
		if c.Count() >= 5 {
			value = c.String(5)
		}
	}
	c.SetString(3, c.Arg(4), value)
	return 0
}

// GetNum(const char[] key, int defvalue=0) reads 0 from a color or a uint64,
// as Valve's GetInt does.
func (n *keyValuesNatives) getNum(c vm.Call) int32 {
	k := n.kv(c)
	node := k.find(n.key(c, 2))
	if node == nil || node.Section {
		if c.Count() >= 3 {
			return c.Arg(3)
		}
		return 0
	}
	if kind := k.dataType(node); kind == kvDataColor || kind == kvDataUInt64 {
		return 0
	}
	return n.s.formatter.atoi(node.Value)
}

// GetFloat(const char[] key, float defvalue=0.0) reads 0.0 from a color, as
// Valve's GetFloat does.
func (n *keyValuesNatives) getFloat(c vm.Call) int32 {
	k := n.kv(c)
	node := k.find(n.key(c, 2))
	if node == nil || node.Section {
		if c.Count() >= 3 {
			return c.Arg(3)
		}
		return 0
	}
	switch k.dataType(node) {
	case kvDataColor:
		return 0
	case kvDataUInt64:
		number, _ := strconv.ParseInt(node.Value, 10, 64)
		return vm.Float(float32(uint64(number)))
	}
	return vm.Float(n.s.formatter.atof(node.Value))
}

// SetString(const char[] key, const char[] value)
func (n *keyValuesNatives) setString(c vm.Call) int32 {
	n.kv(c).setValue(n.key(c, 2), c.String(3))
	return 0
}

// SetNum(const char[] key, int value)
func (n *keyValuesNatives) setNum(c vm.Call) int32 {
	n.kv(c).setTyped(n.key(c, 2), strconv.Itoa(int(c.Arg(3))), kvDataInt)
	return 0
}

// SetFloat(const char[] key, float value) keeps the value as "%f" prints it.
func (n *keyValuesNatives) setFloat(c vm.Call) int32 {
	n.kv(c).setTyped(n.key(c, 2), strconv.FormatFloat(float64(c.Float(3)), 'f', 6, 32), kvDataFloat)
	return 0
}

// NodesInStack()
func (n *keyValuesNatives) nodesInStack(c vm.Call) int32 {
	return int32(len(n.kv(c).path) - 1)
}

// SetColor(const char[] key, int r, int g, int b, int a=0)
func (n *keyValuesNatives) setColor(c vm.Call) int32 {
	var color [4]byte
	for i := range color {
		if c.Count() >= 3+i {
			color[i] = byte(c.Arg(3 + i))
		}
	}
	n.kv(c).setTyped(n.key(c, 2), fmt.Sprintf("%d %d %d %d", color[0], color[1], color[2], color[3]), kvDataColor)
	return 1
}

// GetColor(const char[] key, int &r, int &g, int &b, int &a) reads a color,
// or the leading numbers of a string, and 0 for anything else.
func (n *keyValuesNatives) getColor(c vm.Call) int32 {
	k := n.kv(c)
	var color [4]int32
	if node := k.find(n.key(c, 2)); node != nil && !node.Section {
		switch k.dataType(node) {
		case kvDataString, kvDataColor:
			for i, field := range strings.Fields(node.Value) {
				if i < len(color) {
					color[i] = int32(byte(int(n.s.formatter.atof(field))))
				}
			}
		case kvDataInt, kvDataFloat:
			color[0] = int32(byte(int(n.s.formatter.atof(node.Value))))
		}
	}
	for i, value := range color {
		c.SetRef(3+i, value)
	}
	return 1
}

// SetVector(const char[] key, const float vec[3]) stores the vector as a
// "%f %f %f" string.
func (n *keyValuesNatives) setVector(c vm.Call) int32 {
	cells := c.Array(3, 3)
	parts := make([]string, len(cells))
	for i, cell := range cells {
		parts[i] = strconv.FormatFloat(float64(vm.CellFloat(cell)), 'f', 6, 32)
	}
	n.kv(c).setValue(n.key(c, 2), strings.Join(parts, " "))
	return 1
}

// GetVector(const char[] key, float vec[3], const float defvalue[3]={0.0, 0.0, 0.0})
// reads up to three numbers from the key's string, leaving the components
// it cannot read as they were.
func (n *keyValuesNatives) getVector(c vm.Call) int32 {
	value, ok := n.kv(c).text(n.key(c, 2))
	if !ok {
		defaults := []int32{0, 0, 0}
		if c.Count() >= 4 {
			defaults = c.Array(4, 3)
		}
		parts := make([]string, len(defaults))
		for i, cell := range defaults {
			parts[i] = strconv.FormatFloat(float64(vm.CellFloat(cell)), 'f', 6, 32)
		}
		value = strings.Join(parts, " ")
	}
	vec := c.Array(3, 3)
	for i := range vec {
		value = strings.TrimLeft(value, " ")
		number, read := n.s.formatter.strtod(value)
		if read == 0 {
			break
		}
		vec[i] = vm.Float(number)
		value = value[read:]
	}
	c.SetArray(3, vec)
	return 1
}

// SetUInt64(const char[] key, const int value[2]) takes the low then the high 32 bits.
func (n *keyValuesNatives) setUInt64(c vm.Call) int32 {
	cells := c.Array(3, 2)
	number := int64(cells[1])<<32 | int64(uint32(cells[0]))
	n.kv(c).setTyped(n.key(c, 2), strconv.FormatInt(number, 10), kvDataUInt64)
	return 1
}

// GetUInt64(const char[] key, int value[2], int defvalue[2]={0,0}) widens
// only the low cell of the default, like SourceMod.
func (n *keyValuesNatives) getUInt64(c vm.Call) int32 {
	k := n.kv(c)
	var number int64
	if c.Count() >= 4 {
		number = int64(c.Array(4, 1)[0])
	}
	if node := k.find(n.key(c, 2)); node != nil && !node.Section {
		switch k.dataType(node) {
		case kvDataUInt64:
			number, _ = strconv.ParseInt(node.Value, 10, 64)
		case kvDataColor:
			number = 0
		case kvDataFloat:
			number = int64(n.s.formatter.atof(node.Value))
		default:
			number, _ = n.s.formatter.strtol(node.Value, 10)
		}
	}
	c.SetArray(3, []int32{int32(number), int32(number >> 32)})
	return 1
}

// GetDataType(const char[] key) returns KvData_None for a section or a missing key.
func (n *keyValuesNatives) getDataType(c vm.Call) int32 {
	k := n.kv(c)
	node := k.find(n.key(c, 2))
	if node == nil {
		return kvDataNone
	}
	return k.dataType(node)
}

// SavePosition()
func (n *keyValuesNatives) savePosition(c vm.Call) int32 {
	return vm.Bool(n.kv(c).savePosition())
}

// DeleteThis()
func (n *keyValuesNatives) deleteThis(c vm.Call) int32 {
	return n.kv(c).deleteThis()
}

// DeleteKey(const char[] key)
func (n *keyValuesNatives) deleteKey(c vm.Call) int32 {
	return vm.Bool(n.kv(c).deleteKey(c.String(2)))
}

// SetEscapeSequences(bool useEscapes)
func (n *keyValuesNatives) setEscapeSequences(c vm.Call) int32 {
	n.kv(c).escapes = c.Bool(2)
	return 1
}

// GetSectionSymbol(int &id)
func (n *keyValuesNatives) getSectionSymbol(c vm.Call) int32 {
	c.SetRef(2, n.symbol(n.kv(c).current().Key))
	return 1
}

// GetNameSymbol(const char[] key, int &id) fails at the root, like SourceMod.
func (n *keyValuesNatives) getNameSymbol(c vm.Call) int32 {
	k := n.kv(c)
	if len(k.path) < 2 {
		return 0
	}
	node := k.find(c.String(2))
	if node == nil {
		return 0
	}
	c.SetRef(3, n.symbol(node.Key))
	return 1
}

// JumpToKeySymbol(int id)
func (n *keyValuesNatives) jumpToKeySymbol(c vm.Call) int32 {
	k := n.kv(c)
	node := n.child(k, c.Arg(2))
	if node == nil {
		return 0
	}
	k.path = append(k.path, node)
	return 1
}

// FindKeyById(int id, char[] name, int maxlength) names the child with
// symbol id without moving.
func (n *keyValuesNatives) findKeyByID(c vm.Call) int32 {
	node := n.child(n.kv(c), c.Arg(2))
	if node == nil {
		return 0
	}
	c.SetString(3, c.Arg(4), node.Key)
	return 1
}

// Import(KeyValues other) copies the subkeys at other's position into this one.
func (n *keyValuesNatives) importKeys(c vm.Call) int32 {
	k := n.kv(c)
	k.copySubKeys(n.kvArg(c, 2), k.current())
	return 1
}

// KvCopySubkeys(Handle origin, Handle dest)
func (n *keyValuesNatives) copySubkeys(c vm.Call) int32 {
	dest := n.kvArg(c, 2)
	dest.copySubKeys(n.kv(c), dest.current())
	return 1
}

// exported returns the current node as KeyValues text.
func (n *keyValuesNatives) exported(k *keyValues) string {
	var b strings.Builder
	k.export(&b, k.current(), 0)
	return b.String()
}

// ExportToFile(const char[] file) writes the current node to a path relative
// to the game root.
func (n *keyValuesNatives) exportToFile(c vm.Call) int32 {
	err := os.WriteFile(n.s.path(c.String(2)), []byte(n.exported(n.kv(c))), 0o644)
	return vm.Bool(err == nil)
}

// ExportToString(char[] buffer, int maxlength) returns the length of the
// whole text, even when it did not fit.
func (n *keyValuesNatives) exportToString(c vm.Call) int32 {
	text := n.exported(n.kv(c))
	c.SetString(2, c.Arg(3), text)
	return int32(len(text))
}

// ExportLength.get
func (n *keyValuesNatives) exportLength(c vm.Call) int32 {
	return int32(len(n.exported(n.kv(c))))
}
