// Package provenfailures proves, for the analyzers that let a zero value be
// returned beside a failure, that a return says its call failed: that the
// error it returns is non-nil there, or its ok is the literal false. Those
// analyzers are no-zero-values and
// no-value-construction-outside-parse-function. It reports nothing itself.
//
// A result operand of a return, other than the last, stands beside a
// failure when the function's last result is an error and the last operand
// is proved non-nil there, or the last result is a bool and the last
// operand is the literal false. An operand that is itself a function
// literal is never found to.
//
// An error is proved non-nil wherever it is when it is:
//   - a value of a type that isn't an interface, even a nil pointer, since
//     an interface that holds one never equals nil;
//   - a call to errors.New or fmt.Errorf;
//   - a call to a helper: a function the package declares whose one result
//     is an error that each of its returns proves non-nil, none of them a
//     bare return;
//   - a sentinel: a package-level error variable of the package whose
//     initial value is proved non-nil, that no code of the package assigns
//     to or takes the address of; or any package-level variable of another
//     package, which is trusted, since this analyzer reads one package at a
//     time;
//   - a local variable whose declaration and every assignment give it a
//     value proved non-nil, whose address isn't taken and that no function
//     literal within its scope assigns to. The value that a parameter, a
//     named result or a type switch's variable starts with isn't counted: a
//     known gap, which lets one pass that may be nil.
//
// An error is proved non-nil where a return is when it is:
//   - a local variable that a check around the return, in the same
//     function, proves non-nil: the branch of an if, a case of a switch, or
//     an earlier if that leaves the block when the variable is nil;
//   - errors.Join of an argument proved non-nil wherever it is, or of local
//     variables that a check proves one of non-nil.
//
// The branch, or the rest of the block after an earlier if, must not assign
// to a checked variable, its address must not be taken, and no function
// literal within its scope may assign to it. A condition proves a variable
// non-nil by comparing it with nil or by matching it with errors.As, or
// with errors.Is to an error proved non-nil, joined by &&, || and ! as logic
// allows. A case that the one before falls through into proves nothing, and
// no earlier if counts in a function with a goto, which could jump past it.
//
// The analyzer reads test files too. It exports no facts, and gives the
// requiring analyzers a [Result].
package provenfailures

import (
	"errors"
	"flag"
	"go/ast"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Result is what the analyzer gives the analyzers that require it, about
// the package being analyzed.
type Result struct {
	// NilableErrorVars are the package-level error variables the package
	// declares that may be nil, in source order: each whose initial value
	// isn't proved non-nil, or that code of the package assigns to or takes
	// the address of.
	NilableErrorVars []*types.Var
	p                proofs
}

// NewAnalyzer returns the analyzer. Its result is a [Result].
func NewAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "provenfailures",
		Doc:              `proves which returns say that their call failed; reports nothing`,
		Requires:         []*analysis.Analyzer{inspect.Analyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("provenfailures", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       reflect.TypeFor[Result](),
		FactTypes:        nil,
		Run:              run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, errors.New("provenfailures: no inspector result")
	}
	p := newProofs(pass, in)
	return Result{NilableErrorVars: p.nilableErrorVars(in), p: p}, nil
}

// ReturnedBesideFailure reports whether the expression at cur, through any
// parentheses around it, is a result operand of a return, other than the
// last, beside a last operand that says the call failed: an error proved
// non-nil, or the literal false for a bool. So the caller never reads it.
func (r Result) ReturnedBesideFailure(cur inspector.Cursor) bool {
	operand, result, ok := lastOperandBeside(r.p.Pass, cur)
	if !ok {
		return false
	}
	if types.Identical(result, errorType()) {
		return r.p.nonNilAt(cur, operand)
	}
	return types.Identical(result, types.Typ[types.Bool]) && namesBuiltIn(r.p.Pass, operand, "false")
}

// UnprovedError returns the last operand of the return that the expression
// at cur, through any parentheses around it, is a result operand of, other
// than the last, when that last operand is an error that isn't the literal
// nil and isn't proved non-nil there. It reports false otherwise.
func (r Result) UnprovedError(cur inspector.Cursor) (ast.Expr, bool) {
	operand, result, ok := lastOperandBeside(r.p.Pass, cur)
	if !ok || !types.Identical(result, errorType()) || isNil(r.p.Pass, operand) || r.p.nonNilAt(cur, operand) {
		return nil, false
	}
	return operand, true
}

// ProveHint says how to make operand, the error a return gives beside a
// zero value, one known to be non-nil.
func ProveHint(operand ast.Expr) string {
	const fresh = "or return a new error from errors.New or fmt.Errorf, so that a nil error never hands the caller a zero value as a success"
	if id, ok := ast.Unparen(operand).(*ast.Ident); ok {
		return "test " + id.Name + " != nil before this return, and return the zero value only where it holds, " + fresh
	}
	return "assign it to a variable and test that != nil before this return, " + fresh
}
