// Package lib declares the sentinels other fixtures return.
package lib

import "errors"

// ErrMissing is never nil.
var ErrMissing = errors.New("missing")

// ErrUnset may be nil, which the analyzer says here, where it is declared.
var ErrUnset error // want "ErrUnset may be nil"
