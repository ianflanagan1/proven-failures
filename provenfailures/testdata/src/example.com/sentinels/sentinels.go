// Package sentinels returns values beside package-level error variables.
package sentinels

import (
	"errors"
	"fmt"
	"io"

	"example.com/lib"
)

type notFound struct{}

func (*notFound) Error() string { return "not found" }

type coded interface {
	error
	Code() int
}

type store struct{ Err error }

func write() error { return nil }

func pair() (int, error) { return 1, nil }

func build(what string) error { return fmt.Errorf("%s", what) }

var errNew = errors.New("new")

var errWrapped = fmt.Errorf("wrapped: %w", errNew)

var errAlias = errWrapped

var errConcrete error = &notFound{}

// errBuilt is built by a helper that itself returns only proved errors.
var errBuilt = build("built")

// errEarly takes its value from a variable declared after it.
var errEarly = errLate

var errLate = errors.New("late")

var (
	errUnset  error                   // want "errUnset may be nil"
	errNil    error = nil             // want "errNil may be nil"
	errMade         = write()         // want "errMade may be nil"
	errCopied       = errMade         // want "errCopied may be nil"
	errMoved        = errors.New("m") // want "errMoved may be nil"
	errShared       = errors.New("s") // want "errShared may be nil"
)

var count, errPaired = pair() // want "errPaired may be nil"

var errFirst, errSecond = errors.New("first"), write() // want "errSecond may be nil"

// errCoded is of another interface type that implements error.
var errCoded coded // want "errCoded may be nil"

// Not error variables, so not asked about.
var (
	concrete *notFound
	_        error = write()
	holder   store
	anything any
)

// Constant is no variable.
const Constant = 1

func init() { errMoved = nil }

// Share gives out the address of a package-level error variable.
func Share() *error { return &errShared }

// Local declares an error variable that isn't at package level.
func Local() {
	var errLocal error
	_ = errLocal
}

// Proved returns beside sentinels that are never nil.
func Proved(n int) (int, error) {
	switch n {
	case 0:
		return 0, errNew // want "^beside a failure$"
	case 1:
		return 0, errWrapped // want "^beside a failure$"
	case 2:
		return 0, errAlias // want "^beside a failure$"
	case 3:
		return 0, errConcrete // want "^beside a failure$"
	case 4:
		return 0, errBuilt // want "^beside a failure$"
	case 5:
		return 0, errEarly // want "^beside a failure$"
	}
	return 0, errFirst // want "^beside a failure$"
}

// OtherPackages returns beside variables of other packages, which are taken to be non-nil.
func OtherPackages(n int) (int, error) {
	switch n {
	case 0:
		return 0, lib.ErrMissing // want "^beside a failure$"
	case 1:
		return 0, lib.ErrUnset // want "^beside a failure$"
	}
	return 0, io.EOF // want "^beside a failure$"
}

// Unproved returns beside package-level error variables that may be nil.
func Unproved(n int) (int, error) {
	switch n {
	case 0:
		return 0, errUnset // want "^beside unproved errUnset$"
	case 1:
		return 0, errNil // want "^beside unproved errNil$"
	case 2:
		return 0, errMade // want "^beside unproved errMade$"
	case 3:
		return 0, errCopied // want "^beside unproved errCopied$"
	case 4:
		return 0, errMoved // want "^beside unproved errMoved$"
	case 5:
		return 0, errShared // want "^beside unproved errShared$"
	case 6:
		return 0, errPaired // want "^beside unproved errPaired$"
	case 7:
		return 0, errCoded // want "^beside unproved errCoded$"
	}
	return 0, errSecond // want "^beside unproved errSecond$"
}

// Checked checks a package-level variable, which other code may change after the check.
func Checked() (int, error) {
	if errUnset != nil {
		return 0, errUnset // want "^beside unproved errUnset$"
	}
	return 1, nil
}

// Field returns beside a field, which no check proves.
func Field(s store) (int, error) {
	if s.Err != nil {
		return 0, s.Err // want "^beside unproved s.Err$"
	}
	return 0, holder.Err // want "^beside unproved holder.Err$"
}
