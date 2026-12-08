package smx

func newLineInfo(address, line uint32) lineInfo {
	return lineInfo{address: address, line: line}
}

// lineInfo maps a code address to the 0-based source line it starts.
type lineInfo struct {
	address uint32
	line    uint32
}
