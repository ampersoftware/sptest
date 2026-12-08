package keyvalues

import "errors"

// ErrSyntax is returned for text that is not valid KeyValues.
var ErrSyntax = errors.New("keyvalues: syntax error")
