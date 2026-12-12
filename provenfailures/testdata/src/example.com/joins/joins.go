// Package joins returns values beside errors.Join, which is nil when every argument is.
package joins

import "errors"

func write() error { return nil }

type store struct{ Err error }

// NonNilArgument joins an argument that is never nil.
func NonNilArgument(err error) (int, error) {
	return 0, errors.Join(err, errors.New("joined")) // want "^beside a failure$"
}

// Either joins errors that a check proved one of non-nil.
func Either(a, b error) (int, error) {
	if a != nil || b != nil {
		return 0, errors.Join(a, b) // want "^beside a failure$"
	}
	return 1, nil
}

// Else joins errors in the else of a check that both are nil.
func Else(a, b error) (int, error) {
	if a == nil && b == nil {
		return 1, nil
	} else {
		return 0, errors.Join(a, b) // want "^beside a failure$"
	}
}

// Early joins errors after a check that leaves when both are nil.
func Early(a, b error) (int, error) {
	if a == nil && b == nil {
		return 1, nil
	}
	return 0, errors.Join(a, b) // want "^beside a failure$"
}

// OneChecked joins a checked error with arguments that prove nothing.
func OneChecked(a error, s store) (int, error) {
	if a != nil {
		return 0, (errors.Join(write(), a, s.Err)) // want "^beside a failure$"
	}
	return 1, nil
}

// Unchecked joins an error that nothing checks.
func Unchecked(err error) (int, error) {
	return 0, errors.Join(err) // want `^beside unproved errors\.Join\(err\)$`
}

// NoArguments joins nothing.
func NoArguments() (int, error) {
	return 0, errors.Join() // want `^beside unproved errors\.Join\(\)$`
}

// NoVariable joins arguments that no check could prove.
func NoVariable(s store) (int, error) {
	if s.Err != nil {
		return 0, errors.Join(write(), s.Err) // want `^beside unproved errors\.Join\(write\(\), s\.Err\)$`
	}
	return 1, nil
}

// OneSide joins errors where one side of the or proves nothing.
func OneSide(ok bool, a, b error) (int, error) {
	if a != nil || ok {
		return 0, errors.Join(a, b) // want `^beside unproved errors\.Join\(a, b\)$`
	}
	return 1, nil
}

// Other joins an error other than the one checked.
func Other(a, b error) (int, error) {
	if a != nil {
		return 0, errors.Join(b) // want `^beside unproved errors\.Join\(b\)$`
	}
	return 1, nil
}

// OneChanged assigns to one of the joined errors after the check.
func OneChanged(a, b error) (int, error) {
	if a != nil || b != nil {
		b = write()
		return 0, errors.Join(a, b) // want `^beside unproved errors\.Join\(a, b\)$`
	}
	return 1, nil
}

// Spread joins the elements of a slice.
func Spread(errs []error) (int, error) {
	if errs != nil {
		return 0, errors.Join(errs...) // want `^beside unproved errors\.Join\(errs\.\.\.\)$`
	}
	return 1, nil
}
