package toolchain

import "errors"

var (
	// ErrUnknownVersion is returned for a SourceMod version the build server has no builds of.
	ErrUnknownVersion = errors.New("toolchain: unknown SourceMod version")
	// ErrUnsupportedPlatform is returned on an OS SourceMod publishes no compiler for.
	ErrUnsupportedPlatform = errors.New("toolchain: unsupported platform")
	// ErrIncompletePackage is returned when a SourceMod package lacks the compiler or includes.
	ErrIncompletePackage = errors.New("toolchain: package has no compiler or includes")
	// ErrNotAnInclude is returned by FetchInclude for a URL that does not name an .inc file.
	ErrNotAnInclude = errors.New("toolchain: url does not name an .inc file")
	// ErrRangeUnsupported is returned when the build server will not serve partial downloads.
	ErrRangeUnsupported = errors.New("toolchain: server does not support range requests")
)
