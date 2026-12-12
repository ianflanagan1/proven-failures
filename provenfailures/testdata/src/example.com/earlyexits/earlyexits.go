// Package earlyexits returns values beside errors after an earlier if that leaves when they are nil.
package earlyexits

import "errors"

func write() error { return nil }

func log() {}

func reset(p *error) { *p = nil }

// Return returns after a check that returns.
func Return(err error) (int, error) {
	if err == nil {
		return 1, nil
	}
	log()
	return 0, err // want "^beside a failure$"
}

// Continue returns after a check that continues.
func Continue(errs []error) (int, error) {
	for _, err := range errs {
		if err == nil {
			continue
		}
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// Break returns after a check that breaks out of the loop.
func Break(errs []error) (int, error) {
	for _, err := range errs {
		if err == nil {
			log()
			break
		}
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// Panic returns after a check that panics.
func Panic(err error) (int, error) {
	if err == nil {
		panic("no error")
	}
	return 0, err // want "^beside a failure$"
}

// Or returns after a check that the error, or something else, is nil.
func Or(ok bool, err error) (int, error) {
	if ok || err == nil {
		return 1, nil
	}
	return 0, err // want "^beside a failure$"
}

// Nested returns from a block within the one that holds the check.
func Nested(err error, n int) (int, error) {
	if err == nil {
		return 1, nil
	}
	if n > 0 {
		return 0, err // want "^beside a failure$"
	}
	return 1, nil
}

// InCase returns after a check among the statements of a switch's case.
func InCase(err error, n int) (int, error) {
	switch n {
	case 0:
		if err == nil {
			break
		}
		return 0, err // want "^beside a failure$"
	case 1:
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// InSelect returns after a check among the statements of a select's case.
func InSelect(errs chan error, done chan int) (int, error) {
	select {
	case err := <-errs:
		if err == nil {
			break
		}
		return 0, err // want "^beside a failure$"
	case <-done:
		err := write()
		return 0, err // want "^beside unproved err$"
	}
	return 1, nil
}

// NoExit returns after checks whose bodies don't always leave.
func NoExit(err error, n int) (int, error) {
	if err == nil {
	}
	if err == nil {
		log()
	}
	if err == nil {
		n++
	}
	if err == nil {
		if n > 0 {
			return 1, nil
		}
	}
	if err == nil {
		func() { panic("in a literal, as far as the check sees") }()
	}
	return 0, err // want "^beside unproved err$"
}

// ShadowedPanic returns after a check that calls a function named panic.
func ShadowedPanic(err error) (int, error) {
	panic := func(string) {}
	if err == nil {
		panic("goes on")
	}
	return 0, err // want "^beside unproved err$"
}

// Receives returns after a check that ends with an expression that isn't a call.
func Receives(err error, c chan int) (int, error) {
	if err == nil {
		<-c
	}
	return 0, err // want "^beside unproved err$"
}

// WithElse returns after a check with an else, which isn't taken to leave anything.
func WithElse(err error) (int, error) {
	if err == nil {
		return 1, nil
	} else {
		log()
	}
	return 0, err // want "^beside unproved err$"
}

// WrongWay returns after a check that leaves when the error isn't nil.
func WrongWay(err error) (int, error) {
	if err != nil {
		return 1, nil
	}
	return 0, err // want "^beside unproved err$"
}

// And returns after a check that the error and something else are nil.
func And(ok bool, err error) (int, error) {
	if ok && err == nil {
		return 1, nil
	}
	return 0, err // want "^beside unproved err$"
}

// After returns before the check.
func After(err error, n int) (int, error) {
	if n > 0 {
		return 0, err // want "^beside unproved err$"
	}
	if err == nil {
		return 1, nil
	}
	return 1, nil
}

// InnerBlock returns after a check inside a block that has ended.
func InnerBlock(err error, n int) (int, error) {
	if n > 0 {
		if err == nil {
			return 1, nil
		}
	}
	return 0, err // want "^beside unproved err$"
}

// Changed assigns to the error after the check.
func Changed(err error) (int, error) {
	if err == nil {
		return 1, nil
	}
	err = write()
	return 0, err // want "^beside unproved err$"
}

// ChangedBefore assigns to the error only before the check.
func ChangedBefore(err error) (int, error) {
	err = write()
	if err == nil {
		return 1, nil
	}
	return 0, err // want "^beside a failure$"
}

// ChangedLaterInLoop assigns to the error after the return, in a loop after the check.
func ChangedLaterInLoop(err error, n int) (int, error) {
	if err == nil {
		return 1, nil
	}
	for i := range n {
		if i > 0 {
			return 0, err // want "^beside unproved err$"
		}
		err = write()
	}
	return 1, nil
}

// CheckedAgain checks the error again after assigning to it.
func CheckedAgain(err error) (int, error) {
	if err == nil {
		return 1, nil
	}
	err = write()
	if err == nil {
		return 1, nil
	}
	return 0, err // want "^beside a failure$"
}

// ByAddress checks an error whose address is taken.
func ByAddress(err error) (int, error) {
	defer reset(&err)
	if err == nil {
		return 1, nil
	}
	return 0, err // want "^beside unproved err$"
}

// Goto may jump past the check.
func Goto(err error, skip bool) (int, error) {
	if skip {
		goto done
	}
	if err == nil {
		return 1, nil
	}
done:
	return 0, err // want "^beside unproved err$"
}

// GotoElsewhere has a goto that can't jump past the check, which still doesn't count.
func GotoElsewhere(err error) (int, error) {
	if err == nil {
		return 1, nil
	}
	if err != nil {
		goto done
	}
done:
	return 0, err // want "^beside unproved err$"
}

// GotoAroundLiteral has a goto outside the function literal that holds the check.
func GotoAroundLiteral(skip bool) {
	if skip {
		goto done
	}
	func(err error) (int, error) {
		if err == nil {
			return 1, nil
		}
		return 0, err // want "^beside a failure$"
	}(errors.New("argument"))
done:
}
