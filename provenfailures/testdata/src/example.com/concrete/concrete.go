// Package concrete returns values beside errors that are non-nil for what they are.
package concrete

import (
	"errors"
	"fmt"
)

type notFound struct{}

func (*notFound) Error() string { return "not found" }

type code int

func (code) Error() string { return "code" }

type maker struct{ Make func() error }

func find() *notFound { return nil }

func write() error { return nil }

// New returns beside errors.New.
func New() (int, error) {
	return 0, errors.New("new") // want "^beside a failure$"
}

// Errorf returns beside fmt.Errorf.
func Errorf(err error) (int, error) {
	return 0, fmt.Errorf("wrapped: %w", err) // want "^beside a failure$"
}

// Literal returns beside a value of a concrete error type.
func Literal() (int, error) {
	return 0, &notFound{} // want "^beside a failure$"
}

// TypedZero returns beside the zero value of a concrete error type.
func TypedZero() (int, error) {
	return 0, code(0) // want "^beside a failure$"
}

// TypedNil returns beside a nil pointer of a concrete type, which makes a non-nil error.
func TypedNil() (int, error) {
	return 0, find() // want "^beside a failure$"
}

// Call returns beside a call that may return nil.
func Call() (int, error) {
	return 0, write() // want `^beside unproved write\(\)$`
}

// FuncValue returns beside a call of a function value, which names no function.
func FuncValue(m maker) (int, error) {
	return 0, m.Make() // want `^beside unproved m\.Make\(\)$`
}

// Unwrapped returns beside a standard-library call that may return nil.
func Unwrapped(err error) (int, error) {
	return 0, errors.Unwrap(err) // want `^beside unproved errors\.Unwrap\(err\)$`
}

// Asserted returns beside a type assertion to an interface.
func Asserted(v any) (int, error) {
	return 0, v.(error) // want `^beside unproved v\.\(error\)$`
}
