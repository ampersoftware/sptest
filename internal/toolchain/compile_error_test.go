package toolchain

import "testing"

func TestCompileError_ErrorNamesTheSourceAndIncludesTheOutput(t *testing.T) {
	err := newCompileError("plugin.sp", "error 001: expected token")

	if want := "spcomp failed for plugin.sp:\nerror 001: expected token"; err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
}
