package sptest

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestIncludeScanner_ReadsTheIncludeLinesOfSourcesWithoutPlugins(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"scripting/plugin.sp":       "#include <sourcemod>\n  #  include <tf2items>\n",
		"scripting/include/own.inc": "#tryinclude \"tf_econ_data.inc\"\n",
	})

	fakes, err := newIncludeScanner(Fakes(), nil).scan(root)

	if err != nil || !slices.Equal(fakes, []string{"tf2items", "tf_econ_data"}) {
		t.Errorf("scan() = %q, %v; want [tf2items tf_econ_data]", fakes, err)
	}
}

func TestIncludeScanner_IgnoresIncludesInComments(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"plugin.sp": "// #include <tf2items>\n/*\n#include <tf2attributes>\n*/\n#include <tf_econ_data>\n",
	})

	fakes, err := newIncludeScanner(Fakes(), nil).scan(root)

	if err != nil || !slices.Equal(fakes, []string{"tf_econ_data"}) {
		t.Errorf("scan() = %q, %v; want [tf_econ_data]", fakes, err)
	}
}

func TestIncludeScanner_ReadsTheExtensionsAndLibrariesOfCompiledPlugins(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"scripting/plugin.sp": `
public Extension __ext_tf2items = { name = "TF2Items", file = "tf2items.ext", autoload = 0, required = 0 };
public SharedPlugin __pl_tf2attributes = { name = "tf2attributes", file = "tf2attributes.smx", required = 0 };
public void OnPluginStart() {}
`,
	})
	compilePlugin(t, filepath.Join(root, "scripting", "plugin.sp"), filepath.Join(root, "plugins", "plugin.smx"))
	if err := os.Remove(filepath.Join(root, "scripting", "plugin.sp")); err != nil {
		t.Fatal(err)
	}

	fakes, err := newIncludeScanner(Fakes(), nil).scan(root)

	if err != nil || !slices.Equal(fakes, []string{"tf2attributes", "tf2items"}) {
		t.Errorf("scan() = %q, %v; want [tf2attributes tf2items]", fakes, err)
	}
}

func TestIncludeScanner_ReadsOnlyTheSourcesNotCompiledWhenThereArePlugins(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"scripting/compiled.sp":     "#tryinclude <tf2items>\npublic void OnPluginStart() {}\n",
		"scripting/uncompiled.sp":   "#include <tf_econ_data>\n",
		"scripting/include/own.inc": "#include <tf2attributes>\n",
	})
	compilePlugin(t, filepath.Join(root, "scripting", "compiled.sp"), filepath.Join(root, "plugins", "compiled.smx"))

	fakes, err := newIncludeScanner(Fakes(), nil).scan(root)

	if err != nil || !slices.Equal(fakes, []string{"tf_econ_data"}) {
		t.Errorf("scan() = %q, %v; want [tf_econ_data], from the uncompiled source only", fakes, err)
	}
}

func TestIncludeScanner_LeavesOutHiddenAndSkippedDirectories(t *testing.T) {
	root := writeFiles(t, map[string]string{
		".git/hooks/a.sp":         "#include <tf2items>\n",
		"node_modules/b.sp":       "#include <tf2items>\n",
		"include/sptest/fake.inc": "#include <tf2attributes>\n",
		"scripting/plugin.sp":     "#include <tf_econ_data>\n",
	})

	fakes, err := newIncludeScanner(Fakes(), []string{filepath.Join(root, "include", "sptest")}).scan(root)

	if err != nil || !slices.Equal(fakes, []string{"tf_econ_data"}) {
		t.Errorf("scan() = %q, %v; want [tf_econ_data]", fakes, err)
	}
}

func TestIncludeScanner_FailsForAPluginThatDoesNotParse(t *testing.T) {
	root := writeFiles(t, map[string]string{"plugins/broken.smx": "not a plugin"})

	if _, err := newIncludeScanner(Fakes(), nil).scan(root); err == nil {
		t.Errorf("scan() = nil, want the parse error")
	}
}

func TestIncludeScanner_NamesTheFakeForAnInclude(t *testing.T) {
	s := newIncludeScanner(Fakes(), nil)

	for target, want := range map[string]string{
		"tf2items":                             "tf2items",
		"tf2items.inc":                         "tf2items",
		"sptest/tf2items":                      "tf2items",
		`C:\sm\scripting\include\tf2items.inc`: "tf2items",
		"/sm/include/tf_econ_data.inc":         "tf_econ_data",
		" sourcemod ":                          "sourcemod",
	} {
		if got := s.fakeName(target); got != want {
			t.Errorf("fakeName(%q) = %q, want %q", target, got, want)
		}
	}
}

func TestIncludeScanner_KnowsTheOtherNamesOfAFake(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"scripting/source.sp": "#include <ripext/json>\n",
	})

	fakes, err := newIncludeScanner(Fakes(), nil).scan(root)

	if err != nil || !slices.Equal(fakes, []string{"ripext"}) {
		t.Errorf("scan() = %q, %v; want [ripext] for <ripext/json>", fakes, err)
	}
}

func TestIncludeScanner_ReadsAnExtensionByTheNameItsIncludeGivesIt(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"scripting/plugin.sp": `
public Extension __ext_rip = { name = "REST in Pawn", file = "rip.ext", autoload = 0, required = 0 };
public void OnPluginStart() {}
`,
	})
	compilePlugin(t, filepath.Join(root, "scripting", "plugin.sp"), filepath.Join(root, "plugins", "plugin.smx"))
	if err := os.Remove(filepath.Join(root, "scripting", "plugin.sp")); err != nil {
		t.Fatal(err)
	}

	fakes, err := newIncludeScanner(Fakes(), nil).scan(root)

	if err != nil || !slices.Equal(fakes, []string{"ripext"}) {
		t.Errorf("scan() = %q, %v; want [ripext] for __ext_rip", fakes, err)
	}
}
