package commands

func newEventDiagnostic(file string, line int, severity, code, message string) eventDiagnostic {
	return eventDiagnostic{File: file, Line: line, Severity: severity, Code: code, Message: message}
}

// eventDiagnostic is one error or warning the compiler reported.
type eventDiagnostic struct {
	File     string `json:"file"` // absolute
	Line     int    `json:"line"` // 1-based
	EndLine  int    `json:"endLine,omitempty"`
	Column   int    `json:"column,omitempty"` // 1-based; 0 when the compiler did not point at one
	Severity string `json:"severity"`         // error or warning
	Code     string `json:"code,omitempty"`
	Message  string `json:"message"`
}
