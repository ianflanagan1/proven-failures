// Package changes returns values beside checked errors that something assigns to.
package changes

func write() error { return nil }

func pair() (int, error) { return 1, nil }

func reset(p *error) { *p = nil }

// InBody assigns to the error in the checked body.
func InBody(err error) (int, error) {
	if err != nil {
		err = write()
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// InBodyAfter assigns to the error in the checked body, after the return.
func InBodyAfter(err error, n int) (int, error) {
	if err != nil {
		if n > 0 {
			return 0, err // want "^beside unproved err$"
		}
		err = write()
	}
	return 1, err // want "^beside unproved err$"
}

// InElse assigns to the error in the else.
func InElse(err error) (int, error) {
	if err == nil {
		return 1, nil
	} else {
		err = write()
		return 0, err // want "^beside unproved err$"
	}
}

// Redeclared assigns to the error with a declaration that redeclares it.
func Redeclared(err error) (int, error) {
	if err != nil {
		return 0, err // want "^beside a failure$"
	}
	n, err := pair()
	return n, err // want "^beside unproved err$"
}

// ByRange assigns to the error as the value of a range clause in the checked body.
func ByRange(err error, errs []error) (int, error) {
	if err != nil {
		for _, err = range errs {
		}
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// ByRangeKey assigns to the error as the key of a range clause in the checked body.
func ByRangeKey(err error, errs map[error]int) (int, error) {
	if err != nil {
		for err = range errs {
		}
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// Outside assigns to the error only outside the checked body.
func Outside() (int, error) {
	err := write()
	if err != nil {
		return 0, err // want "^beside a failure$"
	}
	err = write()
	return 1, err // want "^beside unproved err$"
}

// OtherVariable assigns to other things in the checked body.
func OtherVariable(err error, n int, ns []int) (int, error) {
	if err != nil {
		n++
		ns[0] = n
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// InLiteral checks an error that a function literal assigns to.
func InLiteral(err error) (int, error) {
	clear := func() { err = nil }
	if err != nil {
		clear()
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// ByAddress checks an error whose address is taken.
func ByAddress(err error) (int, error) {
	p := &err
	if err != nil {
		reset(p)
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// OwnLiteral checks an error that only the function literal declaring it assigns to.
func OwnLiteral() {
	_ = func() (int, error) {
		var err error
		err = write()
		if err != nil {
			return 0, err // want "^beside a failure$"
		}
		return 1, nil
	}
}

// InNestedLiteral checks an error that a literal within the literal declaring it assigns to.
func InNestedLiteral() {
	_ = func(err error) (int, error) {
		clear := func() { err = nil }
		if err != nil {
			clear()
			return 0, err // want "^beside unproved err$"
		}
		return 1, nil
	}
}
