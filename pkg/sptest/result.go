package sptest

import "time"

// Result is the outcome of one test.
type Result struct {
	Name     string
	Err      error // nil when the test passed
	Duration time.Duration
}

// Passed reports whether the test passed.
func (r Result) Passed() bool {
	return r.Err == nil
}
