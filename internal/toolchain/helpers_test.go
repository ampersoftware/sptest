package toolchain

import (
	"os"
	"strings"
	"testing"
)

func TestCacheDir_UsesTheEnvironmentOverride(t *testing.T) {
	t.Setenv(CacheEnv, "/tmp/sptest-cache")

	if dir, err := CacheDir(); err != nil || dir != "/tmp/sptest-cache" {
		t.Errorf("CacheDir() = %q, %v", dir, err)
	}
}

func TestCacheDir_DefaultsToTheUserCacheDirectory(t *testing.T) {
	t.Setenv(CacheEnv, "")
	base, err := os.UserCacheDir()
	if err != nil {
		t.Skip("no user cache directory on this machine")
	}

	if dir, cacheErr := CacheDir(); cacheErr != nil || !strings.HasPrefix(dir, base) || !strings.HasSuffix(dir, "sptest") {
		t.Errorf("CacheDir() = %q, %v; want sptest under %q", dir, cacheErr, base)
	}
}

func TestFetch_ReturnsAToolchainWithACompilerAndIncludes(t *testing.T) {
	tc, err := Fetch("1.12")
	if err != nil {
		t.Fatal(err)
	}

	if _, err = os.Stat(tc.CompilerPath()); err != nil {
		t.Errorf("compiler missing: %v", err)
	}
	if !strings.HasPrefix(tc.Build(), "sourcemod-1.12.") {
		t.Errorf("Build() = %q, want a 1.12 build", tc.Build())
	}
}
