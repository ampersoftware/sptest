package commands

func newTestEvent(action, file string) testEvent {
	return testEvent{Action: action, File: file}
}

// testEvent is one line `sptest test --json` writes. Action says what
// happened and which other fields it fills:
//
//   - compile: File is about to be compiled.
//   - compiled: File compiled; Tests are the tests of it that are selected.
//   - compile-fail: File did not compile; Message is why and Diagnostics are
//     the compiler's errors and warnings.
//   - run: Test of File is about to run.
//   - result: Test of File ran; Status, Elapsed, Message (the failure or the
//     skip reason), Stack and Warnings say how it went.
//   - coverage: Coverage holds the lines of the plugin the tests ran.
//   - error: Message is an error that is not about one file.
//   - summary: the counts of tests, and Elapsed for the whole run.
type testEvent struct {
	Action      string              `json:"action"`
	File        string              `json:"file,omitempty"`
	Test        string              `json:"test,omitempty"`
	Tests       []string            `json:"tests,omitempty"`
	Status      string              `json:"status,omitempty"`
	Elapsed     float64             `json:"elapsed,omitempty"` // seconds
	Message     string              `json:"message,omitempty"`
	Stack       []eventFrame        `json:"stack,omitempty"`
	Warnings    []string            `json:"warnings,omitempty"`
	Diagnostics []eventDiagnostic   `json:"diagnostics,omitempty"`
	Coverage    []eventFileCoverage `json:"coverage,omitempty"`

	Total         int `json:"total,omitempty"`
	Passed        int `json:"passed,omitempty"` // includes the tests that passed with warnings
	Failed        int `json:"failed,omitempty"`
	Skipped       int `json:"skipped,omitempty"`
	Warned        int `json:"warned,omitempty"`
	CompileFailed int `json:"compileFailed,omitempty"`
}

const (
	statusPassed  = "passed"
	statusFailed  = "failed"
	statusSkipped = "skipped"
)
