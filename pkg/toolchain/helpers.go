package toolchain

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Fetch returns the toolchain of the latest build of a SourceMod branch such
// as "1.12", downloading it into the cache when needed. When the build server
// cannot be reached, the newest cached build of the branch is used.
func Fetch(version string) (Toolchain, error) {
	cacheDir, err := CacheDir()
	if err != nil {
		return nil, err
	}
	platform, compilerNames := "", []string{"spcomp64", "spcomp"}
	switch runtime.GOOS {
	case "windows":
		platform, compilerNames = "windows", []string{"spcomp64.exe", "spcomp.exe"}
	case "linux":
		platform = "linux"
	case "darwin":
		platform = "mac"
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedPlatform, runtime.GOOS)
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	return newFetcher(client, DropURL, cacheDir, platform, compilerNames).fetch(version)
}

// CacheDir returns the directory toolchains are cached in: $SPTEST_CACHE, or
// "sptest" under the user cache directory.
func CacheDir() (string, error) {
	if dir := os.Getenv(CacheEnv); dir != "" {
		return dir, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "sptest"), nil
}
