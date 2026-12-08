// Package toolchain downloads the SourcePawn compiler and SourceMod include
// files for a SourceMod version and compiles plugins with them.
//
// Only the compiler and scripting/include are fetched. On Windows the SourceMod
// package is a zip, which is read with HTTP range requests so the rest of the
// package (extension DLLs and so on) is never downloaded.
package toolchain

const (
	// DropURL is the base URL of SourceMod's build server.
	DropURL = "https://sm.alliedmods.net/smdrop"
	// CacheEnv names the environment variable that overrides the cache directory.
	CacheEnv = "SPTEST_CACHE"
)

// Toolchain is a SourcePawn compiler plus the SourceMod core includes, on local disk.
type Toolchain interface {
	// Build returns the SourceMod package the toolchain came from, such as
	// "sourcemod-1.12.0-git7264-windows".
	Build() string
	// Dir returns the toolchain's root directory.
	Dir() string
	// CompilerPath returns the path of the spcomp executable.
	CompilerPath() string
	// IncludeDir returns the path of SourceMod's scripting/include directory.
	IncludeDir() string
	// Compile compiles the .sp file src to out. includeDirs are searched before
	// SourceMod's own include directory. A rejected plugin returns a *CompileError.
	Compile(src, out string, includeDirs ...string) error
}
