package vm

import "errors"

var (
	// ErrInvalidFunction is returned when invoking a FuncID that refers to no function.
	ErrInvalidFunction = errors.New("vm: invalid function")
	// ErrNoPublic is returned when invoking a public function that does not exist.
	ErrNoPublic = errors.New("vm: no such public function")
	// ErrUnsupportedArgument is returned for an Invoke argument of a type the VM cannot pass.
	ErrUnsupportedArgument = errors.New("vm: unsupported argument type")
	// ErrMemoryTooLarge is returned for a plugin that requests more memory than a cell can address.
	ErrMemoryTooLarge = errors.New("vm: plugin memory too large")
)
