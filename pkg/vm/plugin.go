package vm

import (
	"fmt"
	"slices"

	"github.com/ampersoftware/sptest/pkg/smx"
)

const defaultMaxLoopIterations = 50_000_000

func newPlugin(image smx.Image, mem *memory, in *interpreter) *plugin {
	p := &plugin{image: image, mem: mem, in: in, publics: map[string]int{}}
	for i, public := range image.Publics() {
		p.publics[public.Name] = i
	}
	for _, pubvar := range image.Pubvars() {
		switch pubvar.Name {
		case "NULL_STRING":
			p.nullString = int32(pubvar.Address)
		case "NULL_VECTOR":
			p.nullVector = int32(pubvar.Address)
		}
	}
	in.plugin = p
	return p
}

// plugin is a loaded plugin instance.
type plugin struct {
	image      smx.Image
	mem        *memory
	in         *interpreter
	publics    map[string]int
	nullString int32
	nullVector int32
}

func (p *plugin) Image() smx.Image { return p.image }

func (p *plugin) Public(name string) (FuncID, bool) {
	index, ok := p.publics[name]
	if !ok {
		return 0, false
	}
	return FuncID(index<<1 | 1), true
}

func (p *plugin) FuncName(fn FuncID) string {
	if !p.IsValidFunc(fn) {
		return fmt.Sprintf("<invalid function %#x>", int32(fn))
	}
	return p.in.publics[fn>>1].FunctionName()
}

func (p *plugin) IsValidFunc(fn FuncID) bool {
	index := int(fn >> 1)
	return fn&1 == 1 && index >= 0 && index < len(p.in.publics)
}

func (p *plugin) NullFunc() FuncID {
	if p.image.HasFeature(smx.FeatureNullFunctions) {
		return 0
	}
	return -1
}

func (p *plugin) Pubvar(name string) (int32, bool) {
	for _, pubvar := range p.image.Pubvars() {
		if pubvar.Name == name {
			return int32(pubvar.Address), true
		}
	}
	return 0, false
}

func (p *plugin) Invoke(fn FuncID, args ...any) (result int32, err error) {
	if !p.IsValidFunc(fn) {
		return 0, fmt.Errorf("%w: %#x", ErrInvalidFunction, int32(fn))
	}
	mem, in := p.mem, p.in
	savedSp, savedHp, savedFrm, savedScope := mem.sp, mem.hp, mem.frm, mem.hpScope
	savedDepth := len(in.stack)
	if savedDepth == 0 {
		in.jumps = 0
	}

	var copyBacks []func()
	defer func() {
		recovered := recover()
		if recovered == nil {
			for _, copyBack := range copyBacks {
				copyBack()
			}
		} else if sp, ok := recovered.(scriptPanic); ok {
			result, err = 0, in.runtimeError(sp.message)
			recovered = nil
		}
		mem.sp, mem.hp, mem.frm, mem.hpScope = savedSp, savedHp, savedFrm, savedScope
		in.stack = in.stack[:savedDepth]
		if recovered != nil {
			panic(recovered)
		}
	}()

	cells := make([]int32, len(args))
	for i, arg := range args {
		switch value := arg.(type) {
		case int:
			cells[i] = int32(value)
		case int32:
			cells[i] = value
		case FuncID:
			cells[i] = int32(value)
		case bool:
			cells[i] = Bool(value)
		case float32:
			cells[i] = Float(value)
		case float64:
			cells[i] = Float(float32(value))
		case string:
			cells[i] = mem.allocString(value)
		case []int32:
			address := mem.allocCells(value)
			cells[i] = address
			copyBacks = append(copyBacks, func() {
				for j := range value {
					value[j] = mem.load(address + int32(j)*cellBytes)
				}
			})
		case *int32:
			address := mem.allocCells([]int32{*value})
			cells[i] = address
			copyBacks = append(copyBacks, func() { *value = mem.load(address) })
		case *float32:
			address := mem.allocCells([]int32{Float(*value)})
			cells[i] = address
			copyBacks = append(copyBacks, func() { *value = CellFloat(mem.load(address)) })
		case *bool:
			address := mem.allocCells([]int32{Bool(*value)})
			cells[i] = address
			copyBacks = append(copyBacks, func() { *value = mem.load(address) != 0 })
		default:
			return 0, fmt.Errorf("%w: %T", ErrUnsupportedArgument, arg)
		}
	}

	argCount := int32(len(cells))
	if mem.hp+16*cellBytes > mem.sp-(argCount+1)*cellBytes {
		mem.fail("stack overflow")
	}
	mem.sp -= (argCount + 1) * cellBytes
	mem.store(mem.sp, argCount)
	for i, cell := range cells {
		mem.store(mem.sp+int32(i+1)*cellBytes, cell)
	}
	return in.run(int32(p.in.publics[fn>>1].Address)), nil
}

func (p *plugin) InvokeName(name string, args ...any) (int32, error) {
	fn, ok := p.Public(name)
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrNoPublic, name)
	}
	return p.Invoke(fn, args...)
}

func (p *plugin) Bind(name string, fn NativeFunc) { p.in.bind(name, fn) }

func (p *plugin) Native(name string) (NativeFunc, bool) { return p.in.native(name) }

func (p *plugin) Natives() []string { return slices.Clone(p.in.names) }

func (p *plugin) UnboundNatives() []string {
	var unbound []string
	for i, fn := range p.in.natives {
		if fn == nil {
			unbound = append(unbound, p.in.names[i])
		}
	}
	return unbound
}

func (p *plugin) SetMaxLoopIterations(n int) { p.in.maxJumps = n }

func (p *plugin) MaxLoopIterations() int { return p.in.maxJumps }

func (p *plugin) SetCoverage(c Coverage) {
	if c == nil {
		p.in.coverage = nil
		return
	}
	cov, ok := c.(*coverage)
	if !ok {
		panic(fmt.Sprintf("vm: SetCoverage with a %T; use NewCoverage", c))
	}
	if cov.image != p.image {
		panic("vm: SetCoverage with a coverage of another image")
	}
	p.in.coverage = cov
}

func (p *plugin) Coverage() Coverage {
	if p.in.coverage == nil {
		return nil
	}
	return p.in.coverage
}

func (p *plugin) ReadCell(address int32) int32 {
	return p.guard(func() int32 { return p.mem.load(address) })
}

func (p *plugin) WriteCell(address, value int32) {
	p.guard(func() int32 { p.mem.store(address, value); return 0 })
}

func (p *plugin) ReadString(address int32) string {
	var s string
	p.guard(func() int32 { s = p.mem.readString(address); return 0 })
	return s
}

func (p *plugin) WriteString(address, maxBytes int32, s string) int32 {
	return p.guard(func() int32 { return p.mem.writeString(address, maxBytes, s) })
}

func (p *plugin) IsNullString(address int32) bool {
	return p.nullString != 0 && address == p.nullString
}

func (p *plugin) IsNullVector(address int32) bool {
	return p.nullVector != 0 && address == p.nullVector
}

func (p *plugin) SubArray(address int32, index int) int32 {
	return p.guard(func() int32 {
		slot := address + int32(index)*cellBytes
		target := p.mem.load(slot)
		if p.mem.directArrays {
			return target
		}
		return slot + target
	})
}

// guard runs a memory access. Inside a native, a bad access raises a script
// error as usual; called from host code outside any Invoke, it panics with a
// readable message instead of the VM's internal panic value.
func (p *plugin) guard(access func() int32) int32 {
	if len(p.in.stack) > 0 {
		return access()
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			if sp, ok := recovered.(scriptPanic); ok {
				panic("vm: " + sp.message)
			}
			panic(recovered)
		}
	}()
	return access()
}
