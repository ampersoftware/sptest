package sptest

import (
	"errors"
	"testing"
)

func TestResult_PassedWhenThereIsNoError(t *testing.T) {
	writeSource(t, "", "")

	if !(Result{Name: "Test_A"}).Passed() {
		t.Error("Passed() = false without an error")
	}
	if (Result{Name: "Test_A", Err: errors.New("failed")}).Passed() {
		t.Error("Passed() = true with an error")
	}
}
