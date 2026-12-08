package smx

import "errors"

var (
	// ErrBadMagic is returned for a file that is not an .smx plugin.
	ErrBadMagic = errors.New("smx: not a SourcePawn plugin")
	// ErrUnsupported is returned for a plugin built for a file format, code
	// version or feature set this package does not run.
	ErrUnsupported = errors.New("smx: unsupported plugin")
	// ErrMalformed is returned for a plugin whose structure is corrupt.
	ErrMalformed = errors.New("smx: malformed plugin")
)
