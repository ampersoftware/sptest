package sptest

import "time"

// Result is the outcome of one test.
type Result struct {
	Name string
	Err  error // nil when the test passed or was skipped
	// Skipped is set when the test called Skip, which ended it without
	// passing or failing; SkipReason is the reason it gave.
	Skipped    bool
	SkipReason string
	// Warnings are what the user should know about a test that ran: that it
	// asserted nothing (a risky test), or what it reported with Warn. They do
	// not fail the test.
	Warnings []string
	Duration time.Duration
}

// Passed reports whether the test ran to the end without failing.
func (r Result) Passed() bool {
	return r.Err == nil && !r.Skipped
}

// Warned reports whether the test passed with warnings.
func (r Result) Warned() bool {
	return r.Passed() && len(r.Warnings) > 0
}
