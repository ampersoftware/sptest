package sptest

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCompile_FailsForAFileWithoutTests(t *testing.T) {
	path := writeSource(t, `public void OnPluginStart() {}`, "")

	if _, err := Compile(path); !errors.Is(err, ErrNoTests) {
		t.Errorf("Compile() = %v, want ErrNoTests", err)
	}
}

func TestRunFile_RunsEveryTestAsASubtest(t *testing.T) {
	path := writeSource(t, `
#include <sptest>
public void Test_One() { Assert(true); }
public void Test_Two() { AssertEquals(2, 1 + 1); }
`, "")

	RunFile(t, path)
}

func TestWriteInclude_WritesSptestInc(t *testing.T) {
	writeSource(t, "", "")
	dir := filepath.Join(t.TempDir(), "include")

	if err := WriteInclude(dir); err != nil {
		t.Fatalf("WriteInclude() = %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "sptest.inc")); err != nil {
		t.Errorf("sptest.inc not written: %v", err)
	}
}

func TestLoad_UsesTheGameConVarsFromOptions(t *testing.T) {
	path := writeSource(t, `
public void OnPluginStart() { FindConVar("tf_bot_quota").SetInt(16); }
`, "")

	Load(t, path, WithConVar("tf_bot_quota", "0"), WithVersion(DefaultVersion), WithIncludeDir(t.TempDir()), WithServerOption()).
		AssertConVar("tf_bot_quota", "16")
}
