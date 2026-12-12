// Package switches returns values beside errors that a case of a switch checks.
package switches

import "errors"

var errMissing = errors.New("missing")

var errGone = errors.New("gone")

var errUnset error // want "errUnset may be nil"

func write() error { return nil }

func log() {}

// Tagless returns in the cases of a switch with no tag.
func Tagless(ok bool, err error) (int, error) {
	switch {
	case err != nil:
		return 0, err // want "^beside a failure$"
	case ok:
		return 0, err // want "^beside unproved err$"
	case err != nil, ok:
		return 0, err // want "^beside unproved err$"
	default:
		return 0, err // want "^beside unproved err$"
	}
}

// TaglessChanged assigns to the error in the case that checks it.
func TaglessChanged(err error) (int, error) {
	switch {
	case err != nil:
		err = write()
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// Tagged returns in the cases of a switch on the error, one of which lists nil.
func Tagged(err error) (int, error) {
	switch err {
	case nil:
		return 0, err // want "^beside unproved err$"
	case errMissing:
		return 0, err // want "^beside a failure$"
	case errGone, errors.New("new"):
		return 0, err // want "^beside a failure$"
	case errGone, errUnset:
		return 0, err // want "^beside unproved err$"
	default:
		return 0, err // want "^beside a failure$"
	}
}

// TaggedNilAmongOthers returns in the default when a case lists nil with another error.
func TaggedNilAmongOthers(err error) (int, error) {
	switch (err) {
	case errMissing, nil:
		return 0, err // want "^beside unproved err$"
	default:
		return 0, err // want "^beside a failure$"
	}
}

// TaggedWithoutNil returns in the default of a switch on the error with no nil case.
func TaggedWithoutNil(err error) (int, error) {
	switch err {
	case errMissing:
		return 1, nil
	default:
		return 0, err // want "^beside unproved err$"
	}
}

// TaggedOther returns in the cases of switches on something other than the error.
func TaggedOther(err, other error, n int) (int, error) {
	switch other {
	case nil:
		return 1, nil
	case errMissing:
		return 0, err // want "^beside unproved err$"
	}
	switch n {
	case 1:
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// TypeSwitch returns in the cases of a type switch, which proves nothing.
func TypeSwitch(err error) (int, error) {
	switch err.(type) {
	case nil:
		return 1, nil
	default:
		return 0, err // want "^beside unproved err$"
	}
}

// TaglessFallthrough falls into a case that checks the error from one that found it nil.
func TaglessFallthrough(err error) (int, error) {
	switch {
	case err == nil:
		fallthrough
	case err != nil:
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// TaggedFallthrough falls into the default of a switch on the error from its nil case.
func TaggedFallthrough(err error) (int, error) {
	switch err {
	case nil:
		fallthrough
	default:
		return 0, err // want "^beside unproved err$"
	}
}

// NoFallthrough has clauses before the one that checks the error, which don't fall into it.
func NoFallthrough(ok bool, err error, n int) (int, error) {
	switch {
	case ok:
	case err != nil:
		return 0, err // want "^beside a failure$"
	case n > 0:
		log()
	case n < 0 && err != nil:
		return 0, err // want "^beside a failure$"
	case n == 5:
		break
	case n == 0 && err != nil:
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}
