package toolchain

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// compileTimeout bounds one spcomp run; some malformed sources make it hang.
const compileTimeout = 2 * time.Minute

func newToolchain(build, dir, compilerPath string) *toolchain {
	return &toolchain{build: build, dir: dir, compilerPath: compilerPath}
}

// toolchain is a compiler and includes extracted into the cache.
type toolchain struct {
	build        string
	dir          string
	compilerPath string
}

func (tc *toolchain) Build() string { return tc.build }

func (tc *toolchain) Dir() string { return tc.dir }

func (tc *toolchain) CompilerPath() string { return tc.compilerPath }

func (tc *toolchain) IncludeDir() string { return filepath.Join(tc.dir, "include") }

func (tc *toolchain) Compile(src, out string, includeDirs ...string) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	args := []string{src, "-o" + out}
	for _, dir := range includeDirs {
		args = append(args, "-i"+dir)
	}
	args = append(args, "-i"+tc.IncludeDir())

	ctx, cancel := context.WithTimeout(context.Background(), compileTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, tc.compilerPath, args...)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return newCompileError(src, fmt.Sprintf("%s\nspcomp did not finish within %s", output.String(), compileTimeout))
		}
		return newCompileError(src, output.String())
	}
	return nil
}
