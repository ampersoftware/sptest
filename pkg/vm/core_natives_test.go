package vm

import (
	"math"
	"testing"
)

func TestCoreNatives_ImplementFloatIncNatives(t *testing.T) {
	p := loadPlugin(t, `
#include <sourcemod>
public void Floats(float out[16]) {
	out[0] = FloatMod(7.5, 2.0);
	out[1] = FloatFraction(-1.25);
	out[2] = FloatAbs(-3.5);
	out[3] = SquareRoot(16.0);
	out[4] = Pow(2.0, 10.0);
	out[5] = Logarithm(1000.0);
	out[6] = Logarithm(8.0, 2.0);
	out[7] = Sine(0.0);
	out[8] = Cosine(0.0);
	out[9] = ArcTangent2(1.0, 1.0);
	out[10] = Exponential(0.0);
	out[11] = 7.0 % 4.0;
}
public void Ints(int out[8]) {
	out[0] = RoundToZero(-2.7);
	out[1] = RoundToCeil(2.1);
	out[2] = RoundToFloor(-2.1);
	out[3] = RoundToNearest(2.5);
	out[4] = RoundToNearest(3.5);
	out[5] = FloatCompare(1.0, 2.0);
	out[6] = view_as<int>(1.0 != 1.0) + view_as<int>(!0.0) * 10 + view_as<int>(2.0 >= 2.0) * 100;
	out[7] = RoundToFloor(float(9) / 2.0);
}`, nil)

	floats := make([]int32, 16)
	if _, err := p.InvokeName("Floats", floats); err != nil {
		t.Fatal(err)
	}
	wantFloats := []float64{1.5, 0.75, 3.5, 4, 1024, 3, 3, 0, 1, math.Pi / 4, 1, 3}
	for i, want := range wantFloats {
		if got := float64(CellFloat(floats[i])); math.Abs(got-want) > 1e-5 {
			t.Errorf("float %d = %v, want %v", i, got, want)
		}
	}

	ints := make([]int32, 8)
	if _, err := p.InvokeName("Ints", ints); err != nil {
		t.Fatal(err)
	}
	wantInts := []int32{-2, 3, -3, 2, 4, -1, 110, 4}
	for i, want := range wantInts {
		if ints[i] != want {
			t.Errorf("int %d = %d, want %d", i, ints[i], want)
		}
	}
}

func TestCoreNatives_CompareNaNAsUnordered(t *testing.T) {
	natives := newCoreNatives().bindings()
	p := loadPlugin(t, `
native float MakeNaN();
public int F() {
	float nan = MakeNaN();
	return view_as<int>(nan == nan) + view_as<int>(nan != nan) * 10 + view_as<int>(nan < 1.0) * 100 + view_as<int>(!nan) * 1000;
}`, map[string]NativeFunc{
		"MakeNaN": func(c Call) int32 { return Float(float32(math.NaN())) },
	})

	if got, err := p.InvokeName("F"); err != nil || got != 1000 {
		t.Errorf("F() = %d, %v; want 1000 (only !NaN is true)", got, err)
	}
	if len(natives) == 0 {
		t.Errorf("bindings() returned no natives")
	}
}
