package console

import "errors"

// ErrFailure ends a run whose handler already told the operator what went wrong, so it is not printed again.
var ErrFailure = errors.New("console: command failed")
