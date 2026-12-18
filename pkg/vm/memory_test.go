package vm

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestMemory_PushAndPopAreLastInFirstOut(t *testing.T) {
	m := newMemory(make([]byte, 16), 1024, true, true)

	m.push(1)
	m.push(2)

	if a, b := m.pop(), m.pop(); a != 2 || b != 1 {
		t.Errorf("popped %d, %d; want 2, 1", a, b)
	}
}

func TestMemory_PopFailsOnAnEmptyStack(t *testing.T) {
	m := newMemory(nil, 1024, true, true)

	defer func() {
		if sp, ok := recover().(scriptPanic); !ok || sp.message != "stack underflow" {
			t.Errorf("recovered %v, want a stack underflow script panic", sp)
		}
	}()
	m.pop()
}

func TestMemory_HeapAllocFailsWhenItWouldReachTheStack(t *testing.T) {
	m := newMemory(nil, 256, true, true)

	defer func() {
		if sp, ok := recover().(scriptPanic); !ok || !strings.Contains(sp.message, "out of memory") {
			t.Errorf("recovered %v, want an out of memory script panic", sp)
		}
	}()
	m.heapAlloc(250)
}

func TestMemory_RejectsAccessBetweenHeapAndStack(t *testing.T) {
	m := newMemory(make([]byte, 8), 1024, true, true)

	defer func() {
		if _, ok := recover().(scriptPanic); !ok {
			t.Errorf("load in the free gap did not raise a script panic")
		}
	}()
	m.load(512)
}

func TestMemory_HeapScopesFreeEverythingAllocatedInside(t *testing.T) {
	m := newMemory(nil, 1024, true, true)
	before := m.hp

	m.enterHeapScope()
	m.heapAlloc(64)
	m.leaveHeapScope()

	if m.hp != before || m.hpScope != -1 {
		t.Errorf("hp, hpScope = %d, %d; want %d, -1", m.hp, m.hpScope, before)
	}
}

func TestMemory_TrackersFreeTheTrackedAmount(t *testing.T) {
	m := newMemory(nil, 1024, false, true)
	before := m.hp

	m.push(8)
	m.genArray(1, true)
	m.pop()
	m.popTracker()

	if m.hp != before {
		t.Errorf("hp = %d, want %d after popping the tracker", m.hp, before)
	}
}

func TestMemory_GenArrayBuildsRelativeVectorsForLegacyPlugins(t *testing.T) {
	m := newMemory(nil, 4096, true, false)
	m.push(3) // outer dimension
	m.push(2) // inner dimension (pushed last, read first)

	m.genArray(2, true)
	base := m.pop()

	for row := range int32(3) {
		slot := base + row*cellBytes
		rowAddress := slot + int32(binary.LittleEndian.Uint32(m.bytes[slot:]))
		if want := base + 3*cellBytes + row*2*cellBytes; rowAddress != want {
			t.Errorf("row %d at %#x, want %#x", row, rowAddress, want)
		}
	}
}

func TestMemory_WriteStringTruncatesOnARuneBoundary(t *testing.T) {
	m := newMemory(make([]byte, 16), 1024, true, true)

	n := m.writeString(0, 4, "aéé")

	if n != 3 || m.readString(0) != "aé" {
		t.Errorf("wrote %d bytes, read %q; want 3, %q", n, m.readString(0), "aé")
	}
}

func TestMemory_InitArrayCopiesTheTemplateAndFillsTheRest(t *testing.T) {
	data := make([]byte, 8)
	binary.LittleEndian.PutUint32(data[0:], 11)
	binary.LittleEndian.PutUint32(data[4:], 22)
	m := newMemory(data, 1024, true, true)
	array := m.heapAlloc(4 * cellBytes)

	m.initArray(array, 0, 0, 2, 2, 9)

	for i, want := range []int32{11, 22, 9, 9} {
		if got := m.load(array + int32(i)*cellBytes); got != want {
			t.Errorf("cell %d = %d, want %d", i, got, want)
		}
	}
}

func TestMemory_FillAndMoveCopyCells(t *testing.T) {
	m := newMemory(nil, 1024, true, true)
	src := m.heapAlloc(3 * cellBytes)
	dst := m.heapAlloc(3 * cellBytes)

	m.fill(src, 3*cellBytes, 5)
	m.move(dst, src, 3*cellBytes)
	m.storeByte(dst, 1)
	m.storeHalf(dst+cellBytes, 2)

	if m.load(dst) != 1 || m.load(dst+cellBytes) != 2 || m.load(dst+2*cellBytes) != 5 {
		t.Errorf("dst = %d %d %d, want 1 2 5", m.load(dst), m.load(dst+cellBytes), m.load(dst+2*cellBytes))
	}
}

func TestMemory_AllocStringAndAllocCellsCopyOntoTheHeap(t *testing.T) {
	m := newMemory(nil, 1024, true, true)

	s := m.allocString("hi")
	cells := m.allocCells([]int32{4, 5})

	if m.readString(s) != "hi" || m.load(cells) != 4 || m.load(cells+cellBytes) != 5 {
		t.Errorf("string = %q, cells = %d %d", m.readString(s), m.load(cells), m.load(cells+cellBytes))
	}
}

func TestMemory_LoadWidthReadsOnlyThoseBytesUpToTheEndOfMemory(t *testing.T) {
	m := newMemory(nil, 1024, true, true)
	m.push(0x12345678)
	last := m.stp - 1

	if got := m.loadWidth(last, 1); got != 0x12 {
		t.Errorf("loadWidth(last, 1) = %#x, want 0x12", got)
	}
	if got := m.loadWidth(last-1, 2); got != 0x1234 {
		t.Errorf("loadWidth(last-1, 2) = %#x, want 0x1234", got)
	}
}
