package sptest

import "errors"

var (
	// ErrNoSource is returned when the plugin or test source file does not exist.
	ErrNoSource = errors.New("sptest: source not found")
	// ErrBadConfig is returned when sptest.json cannot be read.
	ErrBadConfig = errors.New("sptest: invalid config file")
	// ErrNoTests is returned when a test file declares no Test_ functions.
	ErrNoTests = errors.New("sptest: no tests found")
	// ErrUnknownFake is returned when WriteInclude is asked for a fake sptest does not have.
	ErrUnknownFake = errors.New("sptest: no such fake")
)
