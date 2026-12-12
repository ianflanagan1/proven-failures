// Package testfiles has a test file whose returns are read too.
package testfiles

import "errors"

var errMissing = errors.New("missing")

// Find returns beside an error variable.
func Find() (int, error) {
	return 0, errMissing // want "^beside a failure$"
}
