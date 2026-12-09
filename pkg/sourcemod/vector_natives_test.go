package sourcemod

import (
	"slices"
	"testing"
)

func TestVectorNatives_MeasureAndCombineVectors(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	float a[3] = {3.0, 4.0, 0.0}, b[3] = {0.0, 0.0, 12.0}, result[3];
	PrintToServer("%.1f %.1f %.1f %.1f %.1f", GetVectorLength(a), GetVectorLength(a, true),
		GetVectorDistance(a, b), GetVectorDistance(a, b, true), GetVectorDotProduct(a, a));
	GetVectorCrossProduct(a, b, result);
	PrintToServer("%.1f %.1f %.1f", result[0], result[1], result[2]);
	float length = NormalizeVector(a, result);
	PrintToServer("%.1f %.2f %.2f %.2f", length, result[0], result[1], result[2]);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{"5.0 25.0 13.0 169.0 25.0", "48.0 -36.0 0.0", "5.0 0.60 0.80 0.00"}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestVectorNatives_ConvertBetweenAnglesAndDirections(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	float angles[3] = {0.0, 90.0, 0.0}, fwd[3], right[3], up[3];
	GetAngleVectors(angles, fwd, right, up);
	PrintToServer("%.1f %.1f %.1f|%.1f %.1f %.1f|%.1f %.1f %.1f",
		fwd[0], fwd[1], fwd[2], right[0], right[1], right[2], up[0], up[1], up[2]);
	GetAngleVectors(angles, fwd, NULL_VECTOR, NULL_VECTOR);

	float down[3] = {0.0, 0.0, -1.0}, result[3];
	GetVectorAngles(down, result);
	PrintToServer("%.1f %.1f %.1f", result[0], result[1], result[2]);
	float west[3] = {-1.0, 0.0, 1.0};
	GetVectorAngles(west, result);
	PrintToServer("%.1f %.1f %.1f", result[0], result[1], result[2]);

	float x[3] = {1.0, 0.0, 0.0};
	GetVectorVectors(x, right, up);
	PrintToServer("%.1f %.1f %.1f|%.1f %.1f %.1f", right[0], right[1], right[2], up[0], up[1], up[2]);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"0.0 1.0 -0.0|1.0 -0.0 -0.0|0.0 0.0 1.0",
		"90.0 0.0 0.0",
		"315.0 180.0 0.0",
		"0.0 -1.0 0.0|-0.0 0.0 1.0",
	}
	if got := s.Output(); !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}
