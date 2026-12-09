// Package smx parses compiled SourcePawn plugins (.smx files, format v1).
package smx

const (
	// FeatureDirectArrays marks code whose multi-dimensional arrays store
	// absolute addresses in their indirection vectors.
	FeatureDirectArrays uint32 = 1 << 1
	// FeatureHeapScopes marks code that frees heap memory with heap scopes
	// instead of trackers.
	FeatureHeapScopes uint32 = 1 << 2
	// FeatureNullFunctions marks code that uses 0 rather than -1 for
	// INVALID_FUNCTION.
	FeatureNullFunctions uint32 = 1 << 3
)

// Image is a parsed plugin.
type Image interface {
	// CodeVersion returns the bytecode version the compiler emitted.
	CodeVersion() uint8
	// Features returns the code feature flags (FeatureDirectArrays, ...).
	Features() uint32
	// HasFeature reports whether the code uses feature.
	HasFeature(feature uint32) bool
	// Code returns the code section as cells.
	Code() []int32
	// Data returns the initialised data section.
	Data() []byte
	// MemorySize returns the total memory (data, heap and stack) the plugin requested.
	MemorySize() uint32
	// Publics returns the exported functions, in public-index order.
	Publics() []Public
	// Pubvars returns the exported global variables.
	Pubvars() []Pubvar
	// Natives returns the imported native names, in native-index order.
	Natives() []string
	// LookupLine returns the source file and 1-based line of a code address,
	// or false when the plugin carries no debug info for it.
	LookupLine(address uint32) (file string, line int, ok bool)
	// Lines returns the debug line table as address ranges, in address order,
	// or nothing when the plugin carries no debug info.
	Lines() []LineRange
}
