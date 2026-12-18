package toolchain

import "fmt"

func newCompileError(source, output string) *CompileError {
	return &CompileError{Source: source, Output: output}
}

// CompileError is returned when spcomp rejects a plugin.
type CompileError struct {
	// Source is the path of the .sp file that failed to compile.
	Source string
	// Output is everything spcomp printed.
	Output string
}

func (e *CompileError) Error() string {
	return fmt.Sprintf("spcomp failed for %s:\n%s", e.Source, e.Output)
}
