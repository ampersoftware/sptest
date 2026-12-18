package vm

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"unicode/utf8"
)

const (
	cellBytes        = 4
	stackMarginBytes = 64
	minHeapBytes     = 16384
)

func newMemory(data []byte, size int32, heapScopes, directArrays bool) *memory {
	m := &memory{
		bytes:        make([]byte, size),
		dataSize:     int32(len(data)),
		heapScopes:   heapScopes,
		directArrays: directArrays,
		hpScope:      -1,
	}
	copy(m.bytes, data)
	m.hp = m.dataSize
	m.sp = size - cellBytes
	m.stp = m.sp
	m.frm = m.sp
	return m
}

// memory is a plugin's address space: the data section, then the heap growing
// up, then the stack growing down from the top.
type memory struct {
	bytes        []byte
	dataSize     int32
	heapScopes   bool // heap is freed with heap scopes, not trackers
	directArrays bool // array indirection vectors hold absolute addresses

	hp      int32 // heap pointer
	sp      int32 // stack pointer
	stp     int32 // stack top
	frm     int32 // frame pointer
	hpScope int32 // address of the current heap scope, or -1
}

func (m *memory) fail(format string, args ...any) {
	panic(newScriptPanic(fmt.Sprintf(format, args...)))
}

func (m *memory) validAddress(address int32) bool {
	return address >= 0 && !(address >= m.hp && address < m.sp) && address < m.stp
}

func (m *memory) checkRange(address, size int32) {
	if size < 0 || !m.validAddress(address) || (size > 0 && !m.validAddress(address+size-1)) {
		m.fail("invalid memory access at %#x (%d bytes)", address, size)
	}
}

func (m *memory) load(address int32) int32 {
	m.checkRange(address, cellBytes)
	return int32(binary.LittleEndian.Uint32(m.bytes[address:]))
}

func (m *memory) store(address, value int32) {
	m.checkRange(address, cellBytes)
	binary.LittleEndian.PutUint32(m.bytes[address:], uint32(value))
}

// loadWidth reads the 1, 2 or 4 bytes at address, as lodb.i does, without
// touching the bytes after them.
func (m *memory) loadWidth(address, width int32) int32 {
	m.checkRange(address, width)
	switch width {
	case 1:
		return int32(m.bytes[address])
	case 2:
		return int32(binary.LittleEndian.Uint16(m.bytes[address:]))
	}
	return int32(binary.LittleEndian.Uint32(m.bytes[address:]))
}

func (m *memory) storeByte(address int32, value byte) {
	m.checkRange(address, 1)
	m.bytes[address] = value
}

func (m *memory) storeHalf(address int32, value uint16) {
	m.checkRange(address, 2)
	binary.LittleEndian.PutUint16(m.bytes[address:], value)
}

func (m *memory) move(dst, src, size int32) {
	m.checkRange(src, size)
	m.checkRange(dst, size)
	copy(m.bytes[dst:dst+size], m.bytes[src:src+size])
}

func (m *memory) fill(dst, size, value int32) {
	m.checkRange(dst, size)
	for offset := int32(0); offset+cellBytes <= size; offset += cellBytes {
		binary.LittleEndian.PutUint32(m.bytes[dst+offset:], uint32(value))
	}
}

func (m *memory) push(value int32) {
	if m.sp <= m.hp+cellBytes {
		m.fail("stack overflow")
	}
	m.sp -= cellBytes
	binary.LittleEndian.PutUint32(m.bytes[m.sp:], uint32(value))
}

func (m *memory) pop() int32 {
	if m.sp >= m.stp {
		m.fail("stack underflow")
	}
	value := int32(binary.LittleEndian.Uint32(m.bytes[m.sp:]))
	m.sp += cellBytes
	return value
}

func (m *memory) addStack(amount int32) {
	newSp := m.sp + amount
	if amount < 0 && newSp < m.hp+stackMarginBytes {
		m.fail("stack overflow")
	}
	if amount >= 0 && newSp > m.stp {
		m.fail("stack underflow")
	}
	m.sp = newSp
}

// heapAlloc moves the heap pointer by amount bytes and returns its old value.
func (m *memory) heapAlloc(amount int32) int32 {
	newHp := m.hp + amount
	if amount < 0 && newHp < m.dataSize {
		m.fail("heap underflow")
	}
	if amount >= 0 && newHp+stackMarginBytes > m.sp {
		m.fail("out of memory (heap and stack collided)")
	}
	address := m.hp
	m.hp = newHp
	return address
}

func (m *memory) pushTracker(amount int32) {
	if amount < 0 || m.sp-m.hp < stackMarginBytes {
		m.fail("heap tracker out of bounds")
	}
	binary.LittleEndian.PutUint32(m.bytes[m.hp:], uint32(amount))
	m.hp += cellBytes
}

func (m *memory) popTracker() {
	if m.hp-m.dataSize < cellBytes {
		m.fail("heap tracker out of bounds")
	}
	m.hp -= cellBytes
	amount := int32(binary.LittleEndian.Uint32(m.bytes[m.hp:]))
	if amount < 0 || m.hp-m.dataSize < amount {
		m.fail("heap tracker out of bounds")
	}
	m.hp -= amount
}

func (m *memory) enterHeapScope() {
	previous := m.hpScope
	m.hpScope = m.heapAlloc(cellBytes)
	m.store(m.hpScope, previous)
}

func (m *memory) leaveHeapScope() {
	previous := m.load(m.hpScope)
	m.hp = m.hpScope
	m.hpScope = previous
}

// pushFrame enters a function: it saves the frame pointer and the heap scope
// (on the heap) and points the frame at the new stack top.
func (m *memory) pushFrame() {
	m.push(m.frm)
	savedScope := m.heapAlloc(cellBytes)
	m.store(savedScope, m.hpScope)
	m.push(savedScope)
	m.frm = m.sp
}

// popFrame leaves a function, freeing its heap and popping its arguments.
func (m *memory) popFrame() {
	m.sp = m.frm
	savedScope := m.pop()
	m.hpScope = m.load(savedScope)
	m.hp = savedScope
	if m.hp < m.dataSize || m.hp > m.sp {
		m.fail("invalid heap address on return")
	}
	m.frm = m.pop()
	argCount := m.pop()
	if argCount < 0 || m.sp+argCount*cellBytes > m.stp {
		m.fail("stack underflow on return")
	}
	m.sp += argCount * cellBytes
}

// genArray allocates an array whose dimensions are on the stack, innermost
// first, and replaces them with the array's address.
func (m *memory) genArray(dims int32, zero bool) {
	if dims < 1 {
		m.fail("invalid array dimension count %d", dims)
	}
	m.checkRange(m.sp, dims*cellBytes)
	sizes := make([]int32, dims)
	for i := range sizes {
		sizes[i] = m.load(m.sp + int32(i)*cellBytes)
	}

	var base int32
	if dims == 1 {
		base = m.genFlatArray(sizes[0], zero)
	} else {
		base = m.genNestedArray(sizes, zero)
	}
	m.sp += (dims - 1) * cellBytes
	m.store(m.sp, base)
}

func (m *memory) genFlatArray(size int32, zero bool) int32 {
	if size <= 0 {
		m.fail("invalid array size %d", size)
	}
	if int64(size)*cellBytes >= int64(m.sp-m.hp) {
		m.fail("out of memory (array of %d cells)", size)
	}
	bytes := size * cellBytes
	base := m.hp
	m.hp += bytes
	if !m.heapScopes {
		m.pushTracker(bytes)
	}
	if zero {
		clear(m.bytes[base : base+bytes])
	}
	return base
}

// genNestedArray allocates a multi-dimensional array: indirection vectors
// first, then every innermost row in one block. sizes[0] is the innermost
// dimension.
func (m *memory) genNestedArray(sizes []int32, zero bool) int32 {
	if sizes[0] <= 0 {
		m.fail("invalid array size %d", sizes[0])
	}
	cells := int64(sizes[0])
	vectorBytes := int64(0)
	for _, size := range sizes[1:] {
		if size <= 0 {
			m.fail("invalid array size %d", size)
		}
		cells = cells*int64(size) + int64(size)
		vectorBytes = vectorBytes*int64(size) + int64(size)*cellBytes
		if cells > math.MaxInt32/cellBytes {
			m.fail("array too big")
		}
	}
	bytes := int32(cells * cellBytes)
	if int64(m.hp)+int64(bytes) >= int64(m.sp)-stackMarginBytes {
		m.fail("out of memory (array of %d cells)", cells)
	}
	base := m.hp
	if zero {
		clear(m.bytes[base+int32(vectorBytes) : base+bytes])
	}
	if m.directArrays {
		vectorCursor, dataCursor := int32(0), int32(vectorBytes)
		m.writeDirectVectors(base, sizes, len(sizes)-1, &vectorCursor, &dataCursor)
	} else {
		m.writeRelativeVectors(base, sizes)
	}
	m.hp += bytes
	if !m.heapScopes {
		m.pushTracker(bytes)
	}
	return base
}

// writeDirectVectors fills the indirection vector for dimension dim with
// absolute addresses and returns its offset from base.
func (m *memory) writeDirectVectors(base int32, sizes []int32, dim int, vectorCursor, dataCursor *int32) int32 {
	if dim == 0 {
		row := *dataCursor
		*dataCursor += sizes[0] * cellBytes
		return row
	}
	vector := *vectorCursor
	*vectorCursor += sizes[dim] * cellBytes
	for i := int32(0); i < sizes[dim]; i++ {
		child := m.writeDirectVectors(base, sizes, dim-1, vectorCursor, dataCursor)
		binary.LittleEndian.PutUint32(m.bytes[base+vector+i*cellBytes:], uint32(base+child))
	}
	return vector
}

// writeRelativeVectors fills indirection vectors with offsets relative to each
// slot, the layout of plugins compiled without direct arrays.
func (m *memory) writeRelativeVectors(base int32, sizes []int32) {
	outerFirst := make([]int32, len(sizes))
	for i := range sizes {
		outerFirst[i] = sizes[len(sizes)-1-i]
	}
	dataOffset := m.relativeVectorCells(outerFirst, 0)
	m.writeRelativeLevel(base, outerFirst, 0, 0, &dataOffset)
}

func (m *memory) relativeVectorCells(outerFirst []int32, dim int) int32 {
	size := outerFirst[dim]
	if dim < len(outerFirst)-2 {
		size += outerFirst[dim] * m.relativeVectorCells(outerFirst, dim+1)
	}
	return size
}

func (m *memory) writeRelativeLevel(base int32, outerFirst []int32, dim int, cursor int32, dataOffset *int32) int32 {
	slot := cursor
	cursor += outerFirst[dim]
	for i := int32(0); i < outerFirst[dim]; i++ {
		var target int32
		if dim < len(outerFirst)-2 {
			target = cursor
		} else {
			target = *dataOffset
			*dataOffset += outerFirst[dim+1]
		}
		binary.LittleEndian.PutUint32(m.bytes[base+slot*cellBytes:], uint32((target-slot)*cellBytes))
		slot++
		if dim < len(outerFirst)-2 {
			cursor = m.writeRelativeLevel(base, outerFirst, dim+1, cursor, dataOffset)
		}
	}
	return cursor
}

// initArray initialises an array from a template in the data section, then
// fills the rest with value.
func (m *memory) initArray(array, template, vectorCells, copyCells, fillCells, value int32) {
	m.checkRange(array, (vectorCells+copyCells+fillCells)*cellBytes)
	data := array + vectorCells*cellBytes
	if vectorCells != 0 || copyCells != 0 {
		if template < 0 || template+(vectorCells+copyCells)*cellBytes > m.dataSize {
			m.fail("invalid array template address %#x", template)
		}
		for i := range vectorCells {
			offset := int32(binary.LittleEndian.Uint32(m.bytes[template+i*cellBytes:]))
			binary.LittleEndian.PutUint32(m.bytes[array+i*cellBytes:], uint32(offset+array))
		}
		templateData := template + vectorCells*cellBytes
		copy(m.bytes[data:data+copyCells*cellBytes], m.bytes[templateData:templateData+copyCells*cellBytes])
	}
	start := data + copyCells*cellBytes
	for i := range fillCells {
		binary.LittleEndian.PutUint32(m.bytes[start+i*cellBytes:], uint32(value))
	}
}

func (m *memory) readString(address int32) string {
	m.checkRange(address, 1)
	end := int32(len(m.bytes))
	if address < m.hp {
		end = m.hp
	}
	length := bytes.IndexByte(m.bytes[address:end], 0)
	if length < 0 {
		m.fail("unterminated string at %#x", address)
	}
	return string(m.bytes[address : int(address)+length])
}

func (m *memory) writeString(address, maxBytes int32, s string) int32 {
	if maxBytes <= 0 {
		return 0
	}
	m.checkRange(address, maxBytes)
	if int32(len(s)) > maxBytes-1 {
		s = s[:maxBytes-1]
		for len(s) > 0 && !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
	}
	copy(m.bytes[address:], s)
	m.bytes[address+int32(len(s))] = 0
	return int32(len(s))
}

// allocString copies s and its terminator onto the heap and returns its address.
func (m *memory) allocString(s string) int32 {
	address := m.heapAlloc((int32(len(s)) + cellBytes) &^ (cellBytes - 1))
	copy(m.bytes[address:], s)
	m.bytes[address+int32(len(s))] = 0
	return address
}

// allocCells copies values onto the heap and returns their address.
func (m *memory) allocCells(values []int32) int32 {
	address := m.heapAlloc(max(int32(len(values)), 1) * cellBytes)
	for i, value := range values {
		binary.LittleEndian.PutUint32(m.bytes[address+int32(i)*cellBytes:], uint32(value))
	}
	return address
}
