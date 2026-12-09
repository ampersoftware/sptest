package vm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFloat_RoundTripsThroughCellFloat(t *testing.T) {
	if got := CellFloat(Float(-12.5)); got != -12.5 {
		t.Errorf("CellFloat(Float(-12.5)) = %v", got)
	}
	if Float(1.0) != 0x3f800000 {
		t.Errorf("Float(1.0) = %#x, want the IEEE-754 bits 0x3f800000", Float(1.0))
	}
}

func TestNewCoverage_StartsWithNothingRun(t *testing.T) {
	p := loadPlugin(t, `public void F() { int x = 1; x++; }`, nil)

	lines := NewCoverage(p.Image()).Lines()

	if len(lines) == 0 {
		t.Fatalf("Lines() is empty, want the lines of F")
	}
	for _, line := range lines {
		if line.Covered() {
			t.Errorf("line %d is covered before anything ran", line.Line)
		}
	}
}

func TestBool_ConvertsToOneAndZero(t *testing.T) {
	if Bool(true) != 1 || Bool(false) != 0 {
		t.Errorf("Bool(true), Bool(false) = %d, %d", Bool(true), Bool(false))
	}
}

func TestLoad_BindsCoreNativesAndTheHostsNatives(t *testing.T) {
	p := loadPlugin(t, `
native int Host();
public float F() { return float(Host()) * 2.0; }`, map[string]NativeFunc{
		"Host": func(c Call) int32 { return 21 },
	})

	if got, err := p.InvokeName("F"); err != nil || CellFloat(got) != 42 {
		t.Errorf("F() = %v, %v; want 42", CellFloat(got), err)
	}
}

func TestLoadFile_ReturnsTheErrorForAFileThatIsNotAPlugin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin.smx")
	if err := os.WriteFile(path, []byte("not a plugin at all, just text"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadFile(path, nil); err == nil {
		t.Error("LoadFile succeeded on a text file")
	}
}
