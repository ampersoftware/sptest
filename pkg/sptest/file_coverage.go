package sptest

import (
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/ampersoftware/sptest/pkg/vm"
)

func newFileCoverage(path string, lines []vm.LineCoverage) FileCoverage {
	return FileCoverage{Path: path, Lines: lines}
}

// FileCoverage is how much of one source file of the plugin the tests ran.
type FileCoverage struct {
	// Path is the file's absolute path.
	Path string
	// Lines are the file's lines that have code, in line order.
	Lines []vm.LineCoverage
}

// Covered returns how many of the file's lines with code ran.
func (f FileCoverage) Covered() int {
	covered := 0
	for _, line := range f.Lines {
		if line.Covered() {
			covered++
		}
	}
	return covered
}

// Percent returns the share of the file's lines with code that ran, from 0 to
// 100. A file without code is fully covered.
func (f FileCoverage) Percent() float64 {
	if len(f.Lines) == 0 {
		return 100
	}
	return float64(f.Covered()) * 100 / float64(len(f.Lines))
}

// Missed returns the lines with code that never ran.
func (f FileCoverage) Missed() []int {
	var missed []int
	for _, line := range f.Lines {
		if !line.Covered() {
			missed = append(missed, line.Line)
		}
	}
	return missed
}

// MissedRanges returns the lines that never ran as first-last pairs. A range
// runs on across lines without code (blank lines, comments, braces), so it
// only ends at a line that ran.
func (f FileCoverage) MissedRanges() [][2]int {
	var ranges [][2]int
	for i, line := range f.Lines {
		switch {
		case line.Covered():
		case i > 0 && !f.Lines[i-1].Covered():
			ranges[len(ranges)-1][1] = line.Line
		default:
			ranges = append(ranges, [2]int{line.Line, line.Line})
		}
	}
	return ranges
}

// merge adds other's counts, for the same file run by another test file.
func (f FileCoverage) merge(other FileCoverage) FileCoverage {
	byNumber := map[int]vm.LineCoverage{}
	for _, line := range slices.Concat(f.Lines, other.Lines) {
		if existing, ok := byNumber[line.Line]; ok {
			line.Count += existing.Count
		}
		byNumber[line.Line] = line
	}
	lines := make([]vm.LineCoverage, 0, len(byNumber))
	for _, number := range slices.Sorted(maps.Keys(byNumber)) {
		lines = append(lines, byNumber[number])
	}
	return newFileCoverage(f.Path, lines)
}

// writeLCOV writes the file's record of an LCOV tracefile.
func (f FileCoverage) writeLCOV(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "SF:%s\n", f.Path); err != nil {
		return err
	}
	for _, line := range f.Lines {
		if _, err := fmt.Fprintf(w, "DA:%d,%d\n", line.Line, line.Count); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "LF:%d\nLH:%d\nend_of_record\n", len(f.Lines), f.Covered())
	return err
}
