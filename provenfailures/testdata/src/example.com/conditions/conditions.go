// Package conditions returns values beside errors checked by conditions of every shape.
package conditions

import "errors"

type notFound struct{}

func (*notFound) Error() string { return "not found" }

var errMissing = errors.New("missing")

var errUnset error // want "errUnset may be nil"

func isBad(err error) bool { return err != nil }

func same(a, b error) bool { return a == b }

// NotNil returns in the bodies of conditions that prove the error non-nil when true.
func NotNil(ok bool, err error) (int, error) {
	if err != nil {
		return 0, err // want "^beside a failure$"
	}
	if nil != err {
		return 0, err // want "^beside a failure$"
	}
	if (err) != (nil) {
		return 0, err // want "^beside a failure$"
	}
	if ok && (err != nil) {
		return 0, err // want "^beside a failure$"
	}
	if err != nil && ok {
		return 0, err // want "^beside a failure$"
	}
	if err != nil || (ok && err != nil) {
		return 0, err // want "^beside a failure$"
	}
	if !(err == nil) {
		return 0, err // want "^beside a failure$"
	}
	if !(err == nil || ok) {
		return 0, err // want "^beside a failure$"
	}
	if !!(err != nil) {
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// Matched returns in the bodies of errors.As and errors.Is, which match nothing in nil.
func Matched(err error) (int, error) {
	var nf *notFound
	if errors.As(err, &nf) {
		return 0, err // want "^beside a failure$"
	}
	if errors.Is(err, errMissing) {
		return 0, err // want "^beside a failure$"
	}
	if errors.Is(err, &notFound{}) {
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// ProvesNothing returns in the bodies of conditions that may be true of nil.
func ProvesNothing(ok bool, err, other error) (int, error) {
	if ok {
		return 0, err // want "^beside unproved err$"
	}
	if ok || err != nil {
		return 0, err // want "^beside unproved err$"
	}
	if err != nil || ok {
		return 0, err // want "^beside unproved err$"
	}
	if !(ok && err == nil) {
		return 0, err // want "^beside unproved err$"
	}
	if !ok {
		return 0, err // want "^beside unproved err$"
	}
	if err != other {
		return 0, err // want "^beside unproved err$"
	}
	if err == errMissing {
		return 0, err // want "^beside unproved err$"
	}
	if errors.Is(err, errUnset) {
		return 0, err // want "^beside unproved err$"
	}
	if errors.Is(errMissing, err) {
		return 0, err // want "^beside unproved err$"
	}
	if isBad(err) {
		return 0, err // want "^beside unproved err$"
	}
	if same(err, other) {
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// NotMatched returns in the body of the negation of errors.Is.
func NotMatched(err error) (int, error) {
	if !errors.Is(err, errMissing) {
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// IsNil returns in the body of a condition that is true only of nil.
func IsNil(err error) (int, error) {
	if err == nil {
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// IsNotNotNil returns in the body of the negation of a check that the error isn't nil.
func IsNotNotNil(err error) (int, error) {
	if !(err != nil) {
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// Nil returns in the elses of conditions that prove the error non-nil when false.
func Nil(ok bool, err error) (int, error) {
	if err == nil {
	} else {
		return 0, err // want "^beside a failure$"
	}
	if nil == err {
	} else {
		return 0, err // want "^beside a failure$"
	}
	if err == nil || ok {
	} else {
		return 0, err // want "^beside a failure$"
	}
	if ok || err == nil {
	} else {
		return 0, err // want "^beside a failure$"
	}
	if err == nil && (ok || err == nil) {
	} else {
		return 0, err // want "^beside a failure$"
	}
	if !(err != nil) {
	} else {
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// FalseProvesNothing returns in the elses of conditions that may be false of nil.
func FalseProvesNothing(ok bool, err error) (int, error) {
	if err != nil {
	} else {
		return 0, err // want "^beside unproved err$"
	}
	if ok && err == nil {
	} else {
		return 0, err // want "^beside unproved err$"
	}
	if err == nil && ok {
	} else {
		return 0, err // want "^beside unproved err$"
	}
	if errors.Is(err, errMissing) {
	} else {
		return 0, err // want "^beside unproved err$"
	}
	if !(err == nil) {
	} else {
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}
