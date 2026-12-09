package vm

import (
	"fmt"
	"math"

	"github.com/ampersoftware/sptest/pkg/smx"
)

const maxCallDepth = 1000

func newInterpreter(image smx.Image, mem *memory, maxJumps int) *interpreter {
	return &interpreter{
		image:    image,
		code:     image.Code(),
		publics:  image.Publics(),
		mem:      mem,
		natives:  make([]NativeFunc, len(image.Natives())),
		names:    image.Natives(),
		maxJumps: maxJumps,
	}
}

// interpreter executes a plugin's bytecode.
type interpreter struct {
	image   smx.Image
	code    []int32
	publics []smx.Public
	mem     *memory
	plugin  Plugin // handed to natives through Call

	natives []NativeFunc // by native index; nil when unbound
	names   []string     // native names by index

	maxJumps int // backward jumps allowed per top-level call, 0 for no limit
	jumps    int
	stack    []frame

	coverage *coverage // nil unless coverage is being recorded
}

func (in *interpreter) fail(format string, args ...any) {
	panic(newScriptPanic(fmt.Sprintf(format, args...)))
}

// bind binds fn to every import of the native called name.
func (in *interpreter) bind(name string, fn NativeFunc) {
	for i, native := range in.names {
		if native == name {
			in.natives[i] = fn
		}
	}
}

// native returns the binding of the native called name, if it is imported and bound.
func (in *interpreter) native(name string) (NativeFunc, bool) {
	for i, native := range in.names {
		if native == name {
			return in.natives[i], in.natives[i] != nil
		}
	}
	return nil, false
}

// run executes the function whose PROC is at byte address function and
// returns its return value. Its arguments and argument count must already be
// on the stack.
func (in *interpreter) run(function int32) int32 {
	code, mem := in.code, in.mem
	if function < 0 || function%cellBytes != 0 || int(function/cellBytes) >= len(code) || code[function/cellBytes] != opPROC {
		in.fail("invalid function address %#x", function)
	}
	if len(in.stack) >= maxCallDepth {
		in.fail("call stack too deep (more than %d calls; infinite recursion?)", maxCallDepth)
	}
	in.stack = append(in.stack, newFrame(function))
	frameIndex := len(in.stack) - 1

	cip := function/cellBytes + 1
	mem.pushFrame()
	var pri, alt int32

	operand := func() int32 {
		value := code[cip]
		cip++
		return value
	}
	jump := func(target int32) {
		if target < cip*cellBytes && in.maxJumps > 0 {
			in.jumps++
			if in.jumps > in.maxJumps {
				in.fail("script took too long (more than %d loop iterations)", in.maxJumps)
			}
		}
		if target < 0 || target%cellBytes != 0 || int(target/cellBytes) >= len(code) {
			in.fail("invalid jump target %#x", target)
		}
		cip = target / cellBytes
	}
	local := func(offset int32) int32 { return mem.frm + offset }
	var counts []uint64
	if in.coverage != nil {
		counts = in.coverage.counts
	}

	for int(cip) < len(code) {
		in.stack[frameIndex].instruction = cip * cellBytes
		op := code[cip]
		if op == opPROC || op == opENDPROC {
			break
		}
		if counts != nil {
			counts[cip]++
		}
		cip++

		switch op {
		case opNOP, opBREAK:

		case opLOAD_PRI:
			pri = mem.load(operand())
		case opLOAD_ALT:
			alt = mem.load(operand())
		case opLOAD_S_PRI:
			pri = mem.load(local(operand()))
		case opLOAD_S_ALT:
			alt = mem.load(local(operand()))
		case opLREF_S_PRI:
			pri = mem.load(mem.load(local(operand())))
		case opLREF_S_ALT:
			alt = mem.load(mem.load(local(operand())))
		case opLOAD_I:
			pri = mem.load(pri)
		case opLODB_I:
			width := operand()
			value := mem.load(pri)
			switch width {
			case 1:
				value &= 0xff
			case 2:
				value &= 0xffff
			case 4:
			default:
				in.fail("invalid lodb.i width %d", width)
			}
			pri = value
		case opLOAD_BOTH:
			priAddress, altAddress := operand(), operand()
			pri, alt = mem.load(priAddress), mem.load(altAddress)
		case opLOAD_S_BOTH:
			priOffset, altOffset := operand(), operand()
			pri, alt = mem.load(local(priOffset)), mem.load(local(altOffset))
		case opCONST_PRI:
			pri = operand()
		case opCONST_ALT:
			alt = operand()
		case opCONST:
			address, value := operand(), operand()
			mem.store(address, value)
		case opCONST_S:
			offset, value := operand(), operand()
			mem.store(local(offset), value)
		case opADDR_PRI:
			pri = local(operand())
		case opADDR_ALT:
			alt = local(operand())

		case opSTOR_PRI:
			mem.store(operand(), pri)
		case opSTOR_ALT:
			mem.store(operand(), alt)
		case opSTOR_S_PRI:
			mem.store(local(operand()), pri)
		case opSTOR_S_ALT:
			mem.store(local(operand()), alt)
		case opSREF_S_PRI:
			mem.store(mem.load(local(operand())), pri)
		case opSREF_S_ALT:
			mem.store(mem.load(local(operand())), alt)
		case opSTOR_I:
			mem.store(alt, pri)
		case opSTRB_I:
			switch width := operand(); width {
			case 1:
				mem.storeByte(alt, byte(pri))
			case 2:
				mem.storeHalf(alt, uint16(pri))
			case 4:
				mem.store(alt, pri)
			default:
				in.fail("invalid strb.i width %d", width)
			}
		case opZERO_PRI:
			pri = 0
		case opZERO_ALT:
			alt = 0
		case opZERO:
			mem.store(operand(), 0)
		case opZERO_S:
			mem.store(local(operand()), 0)

		case opLIDX:
			pri = mem.load(alt + pri*cellBytes)
		case opIDXADDR:
			pri = alt + pri*cellBytes
		case opBOUNDS:
			if limit := operand(); uint32(pri) > uint32(limit) {
				in.fail("array index out of bounds (index %d, length %d)", pri, limit+1)
			}
		case opMOVS:
			mem.move(alt, pri, operand())
		case opFILL:
			mem.fill(alt, operand(), pri)
		case opGENARRAY, opGENARRAY_Z:
			mem.genArray(operand(), op == opGENARRAY_Z)
		case opINITARRAY_PRI, opINITARRAY_ALT:
			array := pri
			if op == opINITARRAY_ALT {
				array = alt
			}
			template, vectorCells, copyCells, fillCells, value := operand(), operand(), operand(), operand(), operand()
			mem.initArray(array, template, vectorCells, copyCells, fillCells, value)
		case opSTRADJUST_PRI:
			pri = (pri + 4) >> 2

		case opMOVE_PRI:
			pri = alt
		case opMOVE_ALT:
			alt = pri
		case opXCHG:
			pri, alt = alt, pri
		case opSWAP_PRI:
			top := mem.pop()
			mem.push(pri)
			pri = top
		case opSWAP_ALT:
			top := mem.pop()
			mem.push(alt)
			alt = top

		case opPUSH_PRI:
			mem.push(pri)
		case opPUSH_ALT:
			mem.push(alt)
		case opPUSH_C, opPUSH2_C, opPUSH3_C, opPUSH4_C, opPUSH5_C:
			for range in.pushCount(op, opPUSH_C, opPUSH2_C) {
				mem.push(operand())
			}
		case opPUSH, opPUSH2, opPUSH3, opPUSH4, opPUSH5:
			for range in.pushCount(op, opPUSH, opPUSH2) {
				mem.push(mem.load(operand()))
			}
		case opPUSH_S, opPUSH2_S, opPUSH3_S, opPUSH4_S, opPUSH5_S:
			for range in.pushCount(op, opPUSH_S, opPUSH2_S) {
				mem.push(mem.load(local(operand())))
			}
		case opPUSH_ADR, opPUSH2_ADR, opPUSH3_ADR, opPUSH4_ADR, opPUSH5_ADR:
			for range in.pushCount(op, opPUSH_ADR, opPUSH2_ADR) {
				mem.push(local(operand()))
			}
		case opPOP_PRI:
			pri = mem.pop()
		case opPOP_ALT:
			alt = mem.pop()
		case opSTACK:
			mem.addStack(operand())
		case opHEAP:
			alt = mem.heapAlloc(operand())
		case opHEAP_SAVE:
			mem.enterHeapScope()
		case opHEAP_RESTORE:
			mem.leaveHeapScope()
		case opTRACKER_PUSH_C:
			mem.pushTracker(operand())
		case opTRACKER_POP_SETHEAP:
			mem.popTracker()

		case opCALL:
			pri = in.run(operand())
		case opRETN:
			mem.popFrame()
			in.stack = in.stack[:frameIndex]
			return pri
		case opSYSREQ_C:
			pri = in.callNative(operand(), mem.sp)
		case opSYSREQ_N:
			index, argCount := operand(), operand()
			mem.push(argCount)
			pri = in.callNative(index, mem.sp)
			mem.sp += (argCount + 1) * cellBytes

		case opJUMP:
			jump(operand())
		case opJZER:
			if target := operand(); pri == 0 {
				jump(target)
			}
		case opJNZ:
			if target := operand(); pri != 0 {
				jump(target)
			}
		case opJEQ:
			if target := operand(); pri == alt {
				jump(target)
			}
		case opJNEQ:
			if target := operand(); pri != alt {
				jump(target)
			}
		case opJSLESS:
			if target := operand(); pri < alt {
				jump(target)
			}
		case opJSLEQ:
			if target := operand(); pri <= alt {
				jump(target)
			}
		case opJSGRTR:
			if target := operand(); pri > alt {
				jump(target)
			}
		case opJSGEQ:
			if target := operand(); pri >= alt {
				jump(target)
			}
		case opSWITCH:
			table := operand() / cellBytes
			if code[table] != opCASETBL {
				in.fail("switch without a case table")
			}
			caseCount, target := code[table+1], code[table+2]
			for i := int32(0); i < caseCount; i++ {
				if code[table+3+i*2] == pri {
					target = code[table+4+i*2]
					break
				}
			}
			jump(target)
		case opCASETBL:
			cip += operand()*2 + 1

		case opADD:
			pri += alt
		case opADD_C:
			pri += operand()
		case opSUB:
			pri -= alt
		case opSUB_ALT:
			pri = alt - pri
		case opSMUL:
			pri *= alt
		case opSMUL_C:
			pri *= operand()
		case opSDIV:
			pri, alt = in.divide(pri, alt)
		case opSDIV_ALT:
			pri, alt = in.divide(alt, pri)
		case opNEG:
			pri = -pri
		case opINC_PRI:
			pri++
		case opINC_ALT:
			alt++
		case opINC:
			address := operand()
			mem.store(address, mem.load(address)+1)
		case opINC_S:
			address := local(operand())
			mem.store(address, mem.load(address)+1)
		case opINC_I:
			mem.store(pri, mem.load(pri)+1)
		case opDEC_PRI:
			pri--
		case opDEC_ALT:
			alt--
		case opDEC:
			address := operand()
			mem.store(address, mem.load(address)-1)
		case opDEC_S:
			address := local(operand())
			mem.store(address, mem.load(address)-1)
		case opDEC_I:
			mem.store(pri, mem.load(pri)-1)

		case opAND:
			pri &= alt
		case opOR:
			pri |= alt
		case opXOR:
			pri ^= alt
		case opINVERT:
			pri = ^pri
		case opNOT:
			pri = Bool(pri == 0)
		case opSHL:
			pri <<= uint32(alt) & 31
		case opSHR:
			pri = int32(uint32(pri) >> (uint32(alt) & 31))
		case opSSHR:
			pri >>= uint32(alt) & 31
		case opSHL_C_PRI:
			pri <<= uint32(operand()) & 31
		case opSHL_C_ALT:
			alt <<= uint32(operand()) & 31

		case opEQ:
			pri = Bool(pri == alt)
		case opNEQ:
			pri = Bool(pri != alt)
		case opSLESS:
			pri = Bool(pri < alt)
		case opSLEQ:
			pri = Bool(pri <= alt)
		case opSGRTR:
			pri = Bool(pri > alt)
		case opSGEQ:
			pri = Bool(pri >= alt)
		case opEQ_C_PRI:
			pri = Bool(pri == operand())
		case opEQ_C_ALT:
			pri = Bool(alt == operand())

		case opHALT:
			operand()
			in.fail("halt instruction reached")
		default:
			name := "unknown"
			if op >= 0 && int(op) < len(opNames) {
				name = opNames[op]
			}
			in.fail("unsupported instruction %d (%s)", op, name)
		}
	}

	// The function ran into the next one without returning. The reference VM
	// returns 0 here without unwinding, and so does this one.
	in.stack = in.stack[:frameIndex]
	return 0
}

// pushCount returns how many values a PUSH/PUSHn instruction pushes: the PUSH2
// to PUSH5 variants of each kind are interleaved four opcodes apart.
func (in *interpreter) pushCount(op, single, double int32) int {
	if op == single {
		return 1
	}
	return int((op-double)/4) + 2
}

func (in *interpreter) divide(dividend, divisor int32) (int32, int32) {
	if divisor == 0 {
		in.fail("divide by zero")
	}
	if divisor == -1 && dividend == math.MinInt32 {
		in.fail("integer overflow")
	}
	return dividend / divisor, dividend % divisor
}

// callNative calls native index with its arguments at params (the address of
// the argument count), restoring the stack and heap pointers afterwards.
func (in *interpreter) callNative(index, params int32) int32 {
	if index < 0 || int(index) >= len(in.natives) {
		in.fail("invalid native index %d", index)
	}
	fn := in.natives[index]
	if fn == nil {
		in.fail("native %q is not implemented (bind a fake for it)", in.names[index])
	}
	savedSp, savedHp := in.mem.sp, in.mem.hp
	result := fn(newCall(in.plugin, in.mem, params, in.names[index]))
	in.mem.sp, in.mem.hp = savedSp, savedHp
	return result
}

// functionName returns the declared name of the function at address.
func (in *interpreter) functionName(address int32) string {
	for _, public := range in.publics {
		if int32(public.Address) == address {
			return public.FunctionName()
		}
	}
	return fmt.Sprintf("<function at %#x>", address)
}

// runtimeError builds a RuntimeError from the current call stack.
func (in *interpreter) runtimeError(message string) *RuntimeError {
	stack := make([]StackFrame, 0, len(in.stack))
	for i := len(in.stack) - 1; i >= 0; i-- {
		f := in.stack[i]
		file, line, _ := in.image.LookupLine(uint32(f.instruction))
		stack = append(stack, newStackFrame(in.functionName(f.function), file, line))
	}
	return newRuntimeError(message, stack)
}
