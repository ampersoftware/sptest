package sptest

import (
	"bytes"
	"slices"
	"testing"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func TestFileCoverage_CountsCoveredAndMissedLines(t *testing.T) {
	var lines []vm.LineCoverage
	for _, numberCount := range [][2]int{{3, 1}, {4, 0}, {5, 0}, {9, 0}, {12, 4}, {14, 0}} {
		var line vm.LineCoverage
		line.File, line.Line, line.Count = "plugin.sp", numberCount[0], uint64(numberCount[1])
		lines = append(lines, line)
	}
	f := newFileCoverage("/src/plugin.sp", lines)

	if f.Covered() != 2 || f.Percent() != 100*2.0/6 {
		t.Errorf("Covered() = %d, Percent() = %v; want 2 and %v", f.Covered(), f.Percent(), 100*2.0/6)
	}
	if got, want := f.Missed(), []int{4, 5, 9, 14}; !slices.Equal(got, want) {
		t.Errorf("Missed() = %v, want %v", got, want)
	}
	if got, want := f.MissedRanges(), [][2]int{{4, 9}, {14, 14}}; !slices.Equal(got, want) {
		t.Errorf("MissedRanges() = %v, want %v", got, want)
	}
}

func TestFileCoverage_IsFullyCoveredWithoutCode(t *testing.T) {
	if got := newFileCoverage("/src/empty.sp", nil).Percent(); got != 100 {
		t.Errorf("Percent() = %v, want 100", got)
	}
}

func TestFileCoverage_MergeAddsCountsLineByLine(t *testing.T) {
	var first, second []vm.LineCoverage
	for _, numberCount := range [][2]int{{3, 1}, {5, 0}} {
		var line vm.LineCoverage
		line.Line, line.Count = numberCount[0], uint64(numberCount[1])
		first = append(first, line)
	}
	for _, numberCount := range [][2]int{{4, 0}, {5, 2}} {
		var line vm.LineCoverage
		line.Line, line.Count = numberCount[0], uint64(numberCount[1])
		second = append(second, line)
	}

	merged := newFileCoverage("/src/plugin.sp", first).merge(newFileCoverage("/src/plugin.sp", second))

	var got [][2]int
	for _, line := range merged.Lines {
		got = append(got, [2]int{line.Line, int(line.Count)})
	}
	if want := [][2]int{{3, 1}, {4, 0}, {5, 2}}; !slices.Equal(got, want) {
		t.Errorf("merge() lines = %v, want %v", got, want)
	}
}

func TestFileCoverage_WritesAnLCOVRecord(t *testing.T) {
	var lines []vm.LineCoverage
	for _, numberCount := range [][2]int{{3, 2}, {5, 0}} {
		var line vm.LineCoverage
		line.Line, line.Count = numberCount[0], uint64(numberCount[1])
		lines = append(lines, line)
	}
	var out bytes.Buffer

	if err := newFileCoverage("/src/plugin.sp", lines).writeLCOV(&out); err != nil {
		t.Fatal(err)
	}

	if got, want := out.String(), "SF:/src/plugin.sp\nDA:3,2\nDA:5,0\nLF:2\nLH:1\nend_of_record\n"; got != want {
		t.Errorf("writeLCOV() = %q, want %q", got, want)
	}
}
