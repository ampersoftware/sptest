package smx

func newLineRange(file string, line int, start, end uint32) LineRange {
	return LineRange{File: file, Line: line, Start: start, End: end}
}

// LineRange is the code one entry of the plugin's debug line table covers.
// A source line can have several, such as a for loop's initialiser and its
// condition.
type LineRange struct {
	// File is the source file as the compiler recorded it.
	File string
	// Line is the 1-based source line.
	Line int
	// Start is the byte address of the range's first instruction.
	Start uint32
	// End is the byte address just past the range: where the next line's code
	// starts, or the end of the code section.
	End uint32
}
