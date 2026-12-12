// Package helpers returns values beside calls to functions of the package that return an error.
package helpers

import (
	"errors"
	"fmt"
)

type store struct{}

var errMissing = errors.New("missing")

func wrongType(path string) error { return fmt.Errorf("%s: wrong type", path) }

func (store) closed() error { return errMissing }

func wrapIf(err error) error {
	if err != nil {
		return fmt.Errorf("wrapped: %w", err)
	}
	return errMissing
}

func checked(err error) error {
	if err != nil {
		return err
	}
	return wrongType("checked")
}

func retry(n int) error {
	if n == 0 {
		return errMissing
	}
	return retry(n - 1)
}

func ping(n int) error { return pong(n) }

func pong(n int) error {
	if n == 0 {
		return errMissing
	}
	return ping(n - 1)
}

// literalReturnsNil returns nil only from a function literal.
func literalReturnsNil() error {
	_ = func() error { return nil }
	return errMissing
}

func panics() error { panic("always") }

func maybe(err error) error {
	if err != nil {
		return fmt.Errorf("maybe: %w", err)
	}
	return nil
}

func passesOn(err error) error { return maybe(err) }

func named() (err error) {
	err = errMissing
	return
}

// declared has its body in assembly, which the analyzer doesn't read.
func declared() error

func concrete() *pathError { return nil }

type pathError struct{}

func (*pathError) Error() string { return "path" }

type coded interface {
	error
	Code() int
}

func otherInterface(c coded) coded {
	if c != nil {
		return c
	}
	panic("nil")
}

// Proved returns beside helpers whose every return is a non-nil error.
func Proved(s store, err error, n int) (int, error) {
	switch n {
	case 0:
		return 0, wrongType("p") // want "^beside a failure$"
	case 1:
		return 0, s.closed() // want "^beside a failure$"
	case 2:
		return 0, wrapIf(err) // want "^beside a failure$"
	case 3:
		return 0, checked(err) // want "^beside a failure$"
	case 4:
		return 0, retry(n) // want "^beside a failure$"
	case 5:
		return 0, ping(n) // want "^beside a failure$"
	case 6:
		return 0, literalReturnsNil() // want "^beside a failure$"
	case 7:
		return 0, panics() // want "^beside a failure$"
	}
	return 0, concrete() // want "^beside a failure$"
}

// Unproved returns beside functions of the package that aren't helpers.
func Unproved(c coded, err error, n int) (int, error) {
	switch n {
	case 0:
		return 0, maybe(err) // want `^beside unproved maybe\(err\)$`
	case 1:
		return 0, passesOn(err) // want `^beside unproved passesOn\(err\)$`
	case 2:
		return 0, named() // want `^beside unproved named\(\)$`
	case 3:
		return 0, declared() // want `^beside unproved declared\(\)$`
	}
	return 0, otherInterface(c) // want `^beside unproved otherInterface\(c\)$`
}
