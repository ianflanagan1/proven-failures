// Package branches returns values beside errors that an if around the return checks.
package branches

func write() error { return nil }

func reset(p *error) { *p = nil }

// Body returns in the body of a check that the error isn't nil.
func Body(err error) (int, error) {
	if err != nil {
		return 0, err // want "^beside a failure$"
	}
	return 0, err // want "^beside unproved err$"
}

// Init returns beside an error that the if declares.
func Init() (int, error) {
	if err := write(); err != nil {
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// Else returns in the else of a check that the error is nil.
func Else(err error) (int, error) {
	if err == nil {
		return 0, err // want "^beside unproved err$"
	} else {
		return 0, err // want "^beside a failure$"
	}
}

// ElseIf returns in an if that is itself the else of a check that the error is nil.
func ElseIf(err error, n int) (int, error) {
	if err == nil {
		return 1, nil
	} else if n > 0 {
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// ElseOfNotNil returns in the else of a check that the error isn't nil.
func ElseOfNotNil(err error) (int, error) {
	if err != nil {
		return 1, nil
	} else {
		return 0, err // want "^beside unproved err$"
	}
}

// Nested returns from deeper inside the checked body.
func Nested(err error, n int, c chan int) (int, error) {
	if err != nil {
		for range n {
			switch {
			case n > 1:
				return 0, err // want "^beside a failure$"
			}
			select {
			case <-c:
				return 0, err // want "^beside a failure$"
			}
		}
	}
	return 1, nil
}

// OtherVariable checks an error other than the one returned.
func OtherVariable(a, b error) (int, error) {
	if a != nil {
		return 0, b // want "^beside unproved b$"
	}
	return 1, nil
}

// Shadowed returns a variable that shadows the one checked.
func Shadowed(err error) (int, error) {
	if err != nil {
		err := write()
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// InLiteral checks an error inside the function literal that returns it.
func InLiteral() {
	_ = func(err error) (int, error) {
		if err != nil {
			return 0, err // want "^beside a failure$"
		}
		return 1, nil
	}
}

// AroundLiteral checks an error outside the function literal that returns it.
func AroundLiteral(err error) func() (int, error) {
	if err != nil {
		return func() (int, error) {
			return 0, err // want "^beside unproved err$"
		}
	}
	return nil
}
