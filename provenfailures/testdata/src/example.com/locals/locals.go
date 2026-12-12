// Package locals returns values beside local variables that nothing checks.
package locals

import (
	"errors"
	"fmt"
)

type notFound struct{}

func (*notFound) Error() string { return "not found" }

func write() error { return nil }

func pair() (int, error) { return 1, nil }

func reset(p *error) { *p = nil }

// Assigned returns beside a variable every assignment of which is non-nil.
func Assigned(n int) (int, error) {
	err := errors.New("assigned")
	if n > 0 {
		err = fmt.Errorf("n is %d", n)
	}
	return 0, err // want "^beside a failure$"
}

// Declared returns beside a variable declared with a non-nil value, and a copy of it.
func Declared(n int) (int, error) {
	var err error = &notFound{}
	copied := err
	if n > 0 {
		return 0, err // want "^beside a failure$"
	}
	return 0, copied // want "^beside a failure$"
}

// Together returns beside variables that one assignment gives a value each.
func Together(n int) (int, error) {
	a, b := errors.New("a"), write()
	if n > 0 {
		return 0, a // want "^beside a failure$"
	}
	return 0, b // want "^beside unproved b$"
}

// InLiteral returns beside a variable that the function literal around it declares.
func InLiteral() {
	_ = func() (int, error) {
		err := errors.New("first")
		err = errors.New("second")
		return 0, err // want "^beside a failure$"
	}
}

// Param returns beside a parameter.
func Param(err error) (int, error) {
	return 0, err // want "^beside unproved err$"
}

// AssignedMaybeNil returns beside a variable one assignment of which may be nil.
func AssignedMaybeNil(n int) (int, error) {
	err := errors.New("assigned")
	if n > 0 {
		err = write()
	}
	return 0, err // want "^beside unproved err$"
}

// CopiedMaybeNil returns beside a copy of a variable that may be nil.
func CopiedMaybeNil() (int, error) {
	err := write()
	copied := err
	return 0, copied // want "^beside unproved copied$"
}

// DeclaredNil returns beside a variable declared with no value.
func DeclaredNil() (int, error) {
	var err error
	err = errors.New("later")
	return 0, err // want "^beside unproved err$"
}

// OneOfSeveral returns beside one of a call's several results.
func OneOfSeveral() (int, error) {
	_, err := pair()
	return 0, err // want "^beside unproved err$"
}

// DeclaredOneOfSeveral returns beside one of several results given to a declaration.
func DeclaredOneOfSeveral() (int, error) {
	var _, err = pair()
	return 0, err // want "^beside unproved err$"
}

// Ranged returns beside the variable a range clause declares.
func Ranged(errs []error) (int, error) {
	for _, err := range errs {
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// RangeAssigned returns beside a variable a range clause assigns to.
func RangeAssigned(errs []error) (int, error) {
	err := errors.New("assigned")
	for _, err = range errs {
	}
	return 0, err // want "^beside unproved err$"
}

// RangeKeyAssigned returns beside a variable a range clause assigns a key to.
func RangeKeyAssigned(errs map[error]int) (int, error) {
	err := errors.New("assigned")
	for err = range errs {
	}
	return 0, err // want "^beside unproved err$"
}

// Captured returns beside a variable that a function literal sets to nil.
func Captured() (int, error) {
	err := errors.New("assigned")
	clear := func() { err = nil }
	clear()
	return 0, err // want "^beside unproved err$"
}

// CapturedNonNil returns beside a variable that a function literal assigns a non-nil error.
func CapturedNonNil() (int, error) {
	err := errors.New("assigned")
	change := func() { err = errors.New("changed") }
	change()
	return 0, err // want "^beside unproved err$"
}

// Address returns beside a variable whose address is taken.
func Address() (int, error) {
	err := errors.New("assigned")
	reset(&err)
	return 0, err // want "^beside unproved err$"
}

// ParamAssigned returns beside a parameter that one branch gives a non-nil error.
func ParamAssigned(err error, n int) (int, error) {
	if n > 0 {
		err = errors.New("assigned")
	}
	return 0, err // want "^beside unproved err$"
}

// LiteralParamAssigned returns beside a function literal's parameter that one branch gives a non-nil error.
func LiteralParamAssigned() {
	_ = func(err error, n int) (int, error) {
		if n > 0 {
			err = errors.New("assigned")
		}
		return 0, err // want "^beside unproved err$"
	}
}

// NamedResultAssigned returns beside a named result that one branch gives a non-nil error.
func NamedResultAssigned(n int) (v int, err error) {
	if n > 0 {
		err = errors.New("assigned")
	}
	return 0, err // want "^beside unproved err$"
}

// TypeSwitchAssigned returns beside a type switch's variable that one branch gives a non-nil error.
func TypeSwitchAssigned(err error, n int) (int, error) {
	switch e := err.(type) {
	case *notFound:
		return 1, nil
	default:
		if n > 0 {
			e = errors.New("assigned")
		}
		return 0, e // want "^beside unproved e$"
	}
}
