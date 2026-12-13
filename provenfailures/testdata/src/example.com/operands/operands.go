// Package operands returns values beside last operands of every kind.
package operands

import "errors"

type myErr struct{}

func (*myErr) Error() string { return "mine" }

type coded interface {
	error
	Code() int
}

type found bool

var errMissing = errors.New("missing")

func pair() (int, error) { return 0, errMissing } // want "^beside a failure$"

// BesideError returns a value beside an error proved non-nil.
func BesideError() (int, error) {
	return 0, errMissing // want "^beside a failure$"
}

// BesideFalse returns a value beside the literal false.
func BesideFalse() (int, bool) {
	return 0, false // want "^beside a failure$"
}

// BesideParenthesised returns values beside last operands in parentheses.
func BesideParenthesised(n int) (int, bool, error) {
	if n > 0 {
		return 0, true, (errMissing) // want "^beside a failure$" "^beside a failure$"
	}
	_ = func() (int, bool) {
		return 0, (false) // want "^beside a failure$"
	}
	return 0, true, nil
}

// Parenthesised returns a value in parentheses, inside and around which the answer is the same.
func Parenthesised(err error) (int, error) {
	if err == nil {
		return ((0)), err // want "^beside unproved err$" "^beside unproved err$" "^beside unproved err$"
	}
	return ((0)), errMissing // want "^beside a failure$" "^beside a failure$" "^beside a failure$"
}

// EveryOtherOperand returns two values beside an error.
func EveryOtherOperand() (int, string, error) {
	return 0, "", errMissing // want "^beside a failure$" "^beside a failure$"
}

// PartOfAnOperand returns a value whose parts aren't operands themselves.
func PartOfAnOperand(n int) (int, error) {
	return n + 1, errMissing // want "^beside a failure$"
}

// InLiteral returns from a function literal, whose own results count.
func InLiteral() {
	_ = func() (int, error) {
		return 0, errMissing // want "^beside a failure$"
	}
	_ = func() (int, int) {
		return 0, 1
	}
}

// LiteralAsOperand returns a function literal, which is an operand of the
// function's own return, not a function whose results count.
func LiteralAsOperand(err error) (func(), error) {
	if err == nil {
		return func() {}, err // want "^beside unproved err$"
	}
	if err != nil {
		return func() {}, err // want "^beside a failure$"
	}
	return (func() {}), errMissing // want "^beside a failure$" "^beside a failure$"
}

// BesideNil returns a value beside a nil error, which is no failure and nothing to prove.
func BesideNil() (int, error) {
	return 0, nil
}

// BesideParenthesisedNil returns a value beside nil in parentheses.
func BesideParenthesisedNil() (int, error) {
	return 0, (nil)
}

// BesideTrue returns a value beside true.
func BesideTrue() (int, bool) {
	return 0, true
}

// BesideUnknownOk returns a value beside an ok that may be true.
func BesideUnknownOk(ok bool) (int, bool) {
	return 0, ok
}

// BesideFalseExpression returns a value beside false, but not the literal.
func BesideFalseExpression() (int, bool) {
	return 0, !true
}

// BesideShadowedFalse returns a value beside a variable named false.
func BesideShadowedFalse() (int, bool) {
	false := true
	return 0, false
}

// BesideNamedBool returns a value beside false for a type other than bool.
func BesideNamedBool() (int, found) {
	return 0, false
}

// BesideConcreteError returns a value beside a result of a concrete type.
func BesideConcreteError() (int, *myErr) {
	return 0, &myErr{}
}

// BesideOtherInterface returns a value beside a result of an interface type other than error.
func BesideOtherInterface(c coded) (int, coded) {
	return 0, c
}

// LastOperand returns the error first, so nothing is beside a failure.
func LastOperand() (error, int) {
	return errMissing, 0
}

// Alone returns one result.
func Alone() error {
	return errMissing
}

// BothFromACall returns both results of one call.
func BothFromACall() (int, error) {
	return pair()
}

// NotReturned uses a value outside a return.
func NotReturned() error {
	_, err := 0, errMissing
	return err
}
