package testfiles

import "errors"

var errInTest = errors.New("in test")

func find() (int, error) {
	return 0, errInTest // want "^beside a failure$"
}
