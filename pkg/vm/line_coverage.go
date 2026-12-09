package vm

func newLineCoverage(file string, line int, count uint64) LineCoverage {
	return LineCoverage{File: file, Line: line, Count: count}
}

// LineCoverage is how often one source line with code ran.
type LineCoverage struct {
	// File is the source file as the compiler recorded it.
	File string
	// Line is the 1-based source line.
	Line int
	// Count is how many times the line ran: the most any of its instructions ran.
	Count uint64
}

// Covered reports whether the line ran at all.
func (l LineCoverage) Covered() bool { return l.Count > 0 }
