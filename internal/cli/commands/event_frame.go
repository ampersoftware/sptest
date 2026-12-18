package commands

func newEventFrame(function, file string, line int) eventFrame {
	return eventFrame{Function: function, File: file, Line: line}
}

// eventFrame is one entry of the SourcePawn call stack of a failed test,
// innermost first.
type eventFrame struct {
	Function string `json:"function"`
	File     string `json:"file,omitempty"` // absolute
	Line     int    `json:"line,omitempty"` // 1-based; 0 when the plugin has no debug info for it
}
