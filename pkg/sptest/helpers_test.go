package sptest

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ampersoftware/sptest/pkg/vm"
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
public void Test_One() { SPTest_Assert(true); }
public void Test_Two() { SPTest_AssertEquals(2, 1 + 1); }
`, "")

	RunFile(t, path)
}

func TestMergeCoverage_AddsUpTheSameFileAndKeepsOthers(t *testing.T) {
	report := func(path string, count uint64) []FileCoverage {
		var line vm.LineCoverage
		line.Line, line.Count = 3, count
		return []FileCoverage{newFileCoverage(path, []vm.LineCoverage{line})}
	}

	merged := MergeCoverage(report("/src/b.sp", 0), report("/src/a.sp", 1), report("/src/b.sp", 2))

	if len(merged) != 2 || merged[0].Path != "/src/a.sp" || merged[1].Path != "/src/b.sp" {
		t.Fatalf("MergeCoverage() = %+v, want a.sp then b.sp", merged)
	}
	if merged[1].Lines[0].Count != 2 {
		t.Errorf("b.sp line 3 count = %d, want 2", merged[1].Lines[0].Count)
	}
}

func TestWriteLCOV_WritesATestNameThenEveryFile(t *testing.T) {
	var out bytes.Buffer

	if err := WriteLCOV(&out, []FileCoverage{newFileCoverage("/src/a.sp", nil), newFileCoverage("/src/b.sp", nil)}); err != nil {
		t.Fatal(err)
	}

	want := "TN:\nSF:/src/a.sp\nLF:0\nLH:0\nend_of_record\nSF:/src/b.sp\nLF:0\nLH:0\nend_of_record\n"
	if out.String() != want {
		t.Errorf("WriteLCOV() = %q, want %q", out.String(), want)
	}
}

func TestWriteInclude_WritesSptestIncAndTheFakesNamed(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "include")

	if err := WriteInclude(dir, "tf2items"); err != nil {
		t.Fatalf("WriteInclude() = %v", err)
	}

	for _, name := range []string{"sptest.inc", "sptest/tf2items.inc"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			t.Errorf("%s not written: %v", name, err)
		}
	}
	for _, name := range []string{"sptest/tf2attributes.inc", "sptest/tf_econ_data.inc"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err == nil {
			t.Errorf("%s written, want only the fakes named", name)
		}
	}
}

func TestWriteInclude_WritesOnlySptestIncWithoutFakes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "include")

	if err := WriteInclude(dir); err != nil {
		t.Fatalf("WriteInclude() = %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "sptest.inc")); err != nil {
		t.Errorf("sptest.inc not written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sptest")); err == nil {
		t.Errorf("sptest/ written, want no fakes")
	}
}

func TestWriteInclude_RejectsAnUnknownFake(t *testing.T) {
	err := WriteInclude(t.TempDir(), "tf2items", "steamworks")

	if !errors.Is(err, ErrUnknownFake) || !strings.Contains(err.Error(), "steamworks") {
		t.Errorf("WriteInclude() = %v, want ErrUnknownFake naming steamworks", err)
	}
}

func TestFakes_ListsTheEmbeddedFakesSorted(t *testing.T) {
	fakes := Fakes()

	if want := []string{"ripext", "socket", "tf2attributes", "tf2items", "tf_econ_data"}; !slices.Equal(fakes, want) {
		t.Errorf("Fakes() = %q, want %q", fakes, want)
	}
}

func TestDetectFakes_LeavesOutTheSkippedDirectories(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"scripting/plugin.sp":                        "#include <tf2items>\n",
		"scripting/include/sptest/tf2attributes.inc": "#include <tf2attributes>\n",
	})

	fakes, err := DetectFakes(root, filepath.Join(root, "scripting", "include", "sptest"))

	if err != nil || !slices.Equal(fakes, []string{"tf2items"}) {
		t.Errorf("DetectFakes() = %q, %v; want [tf2items]", fakes, err)
	}
}

func TestLoad_UsesTheGameConVarsFromOptions(t *testing.T) {
	path := writeSource(t, `
public void OnPluginStart() { FindConVar("tf_bot_quota").SetInt(16); }
`, "")

	Load(t, path, WithConVar("tf_bot_quota", "0"), WithVersion(DefaultVersion), WithIncludeDir(t.TempDir()), WithServerOption()).
		AssertConVar("tf_bot_quota", "16")
}

func TestWithGame_RunsThePluginOnTheGame(t *testing.T) {
	path := writeSource(t, `
public void OnPluginStart() { PrintToServer("engine %d", GetEngineVersion()); }
`, "")

	p := Load(t, path, WithGame("csgo"))

	p.AssertOutputContains("engine 12")
	if got := p.Server().Game(); got != "csgo" {
		t.Errorf("Server().Game() = %q, want csgo", got)
	}
}

func TestWithNative_BindsAFakeBeforeThePluginStarts(t *testing.T) {
	path := writeSource(t, `
native int Connect_GetCount();
public void OnPluginStart() { PrintToServer("count %d", Connect_GetCount()); }
`, "")

	Load(t, path, WithNative("Connect_GetCount", func(c vm.Call) int32 { return 42 })).
		AssertOutputContains("count 42")
}
