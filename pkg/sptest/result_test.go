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

func TestResult_WarnedWhenItPassedWithWarnings(t *testing.T) {
	writeSource(t, "", "")
	warnings := []string{"the test performed no assertions"}

	if !(Result{Name: "Test_A", Warnings: warnings}).Warned() {
		t.Error("Warned() = false for a pass with warnings")
	}
	if (Result{Name: "Test_A"}).Warned() {
		t.Error("Warned() = true for a pass without warnings")
	}
	if (Result{Name: "Test_A", Err: errors.New("failed"), Warnings: warnings}).Warned() {
		t.Error("Warned() = true for a failure")
	}
}

func TestResult_SkippedTestsNeitherPassNorWarn(t *testing.T) {
	writeSource(t, "", "")

	result := Result{Name: "Test_A", Skipped: true, SkipReason: "needs TF2", Warnings: []string{"warning"}}

	if result.Passed() || result.Warned() {
		t.Errorf("Passed() = %v, Warned() = %v; want both false for a skipped test", result.Passed(), result.Warned())
	}
}
