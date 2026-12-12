# go-facts-proven-failures

A Go analysis library that proves which returns say that their call failed, for the analyzers that let a zero value be returned beside a failure: [go-analyzer-no-zero-values](https://github.com/ianflanagan1/go-analyzer-no-zero-values) and [go-analyzer-no-value-construction-outside-parse-function](https://github.com/ianflanagan1/go-analyzer-no-value-construction-outside-parse-function). It reports nothing itself. Every proof comes from the code: nothing is opted in or out by comments, annotations or config.

## What it proves

A result operand of a `return`, other than the last, stands **beside a failure** when the last operand says the call failed:

- the function's last result is an `error`, and the last operand is proved non-nil there;
- the function's last result is a `bool`, and the last operand is the literal `false`.

Parentheses around either operand change nothing. A last result of any other type, such as `*MyError` or a named bool, says nothing, and neither does `return f()`, whose results all come from one call.

### Errors proved non-nil wherever they are

- A value of a type that isn't an interface, such as `&NotFoundError{}`: an `error` holding it never equals `nil`, even when it is a nil pointer.
- A call to `errors.New` or `fmt.Errorf`.
- A call to a **helper**: a function or method the package declares whose one result is an `error` that every one of its returns proves non-nil, such as `func wrongType(p string) error { return fmt.Errorf(…) }`. A function with a bare `return` isn't one. Helpers may call each other and themselves.
- A **sentinel**: a package-level error variable of the package whose initial value is proved non-nil, and that no code of the package assigns to or takes the address of. A package-level variable of another package, such as `io.EOF`, is trusted, since the analyzer reads one package at a time. In its own package, `NilableErrorVars` holds it when it may be nil, for an analyzer to report.
- A local variable whose declaration and every assignment give it a value proved non-nil, such as `err := errors.New("…")` followed only by `err = fmt.Errorf(…)`. A declaration with no value (`var err error`), an assignment of one of several results (`_, err := f()`), a range clause, its address being taken, or a function literal within its scope assigning to it leaves it unproved. This takes every assignment, not only those that reach the `return`, so it needs no flow analysis.

### Errors proved non-nil where the return is

- A local variable that a check, in the same function, proves non-nil there:
  - the body of `if err != nil`, or the `else` of `if err == nil`;
  - a case of a switch with no tag whose one expression proves it, `case err != nil:`;
  - in a switch on the variable, `switch err`, a case that lists only errors proved non-nil wherever they are (`case ErrNotFound, ErrGone:`), or the `default` when another case lists `nil`;
  - after an earlier `if`, with no `else`, in a block around the `return`, whose condition is false only when the variable is non-nil and whose body always leaves: its last statement is a `return`, `break`, `continue` or a call to `panic`.
- `errors.Join` of an argument proved non-nil wherever it is, or of local variables that a check proves one of non-nil, such as `errors.Join(a, b)` inside `if a != nil || b != nil`.

The check may be `err != nil`, `errors.As(err, &t)` or `errors.Is(err, target)` where `target` is proved non-nil wherever it is, combined with `&&`, `||` and `!` as logic allows: `ok && err != nil` proves it, `ok || err != nil` doesn't, and `if ok || err == nil { return … }` proves it after.

A check proves nothing when the variable may change after it: the branch, or the rest of the block after an earlier `if`, assigns to it; a function literal within its scope assigns to it; or its address is taken. A case entered by `fallthrough` from the one before proves nothing, and no earlier `if` counts in a function with a `goto`, which could jump past it. A check outside a function literal proves nothing inside it.

Fields (`s.err`), package-level variables that aren't sentinels, and calls to any other function are never proved, whatever checks them.

## Using it

`provenfailures.NewAnalyzer()` returns the analyzer. Each analyzer that needs it lists it in `Requires` and reads its result:

```go
func NewAnalyzer(provenfailuresAnalyzer *analysis.Analyzer) *analysis.Analyzer {
	return &analysis.Analyzer{
		Requires: []*analysis.Analyzer{inspect.Analyzer, provenfailuresAnalyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			res, ok := pass.ResultOf[provenfailuresAnalyzer].(provenfailures.Result)
			…
		},
		…
	}
}
```

The `Result` answers for the package being analyzed, about an expression given by its cursor in the `inspect` analyzer's inspector:

- `ReturnedBesideFailure(cur)`: whether the expression is a result operand beside a failure.
- `UnprovedError(cur)`: the error the expression is returned beside, when that isn't the literal `nil` and isn't proved non-nil there, for a message that says what to prove.
- `NilableErrorVars`: the package-level error variables the package declares that may be nil, in source order.

`ProveHint(operand)` words the fix for such an unproved error, so that each analyzer gives the same one.

The analyzer exports no facts, so it never needs a dependency's source. Take its instance as an argument rather than calling `NewAnalyzer()` in each analyzer, so that a program running several of them works the proofs out once. A program that runs one analyzer passes it `provenfailures.NewAnalyzer()`.

## Known gaps

- The value a parameter, a named result or a type switch's variable starts with isn't counted among those it is given. One that every assignment gives a non-nil error is taken as proved, though on a path with no assignment it may be nil: `func f(err error, n int) (int, error) { if n > 0 { err = errors.New("n") }; return 0, err }`.
- A function literal that is itself a result operand, `return func() {}, err`, is never found beside a failure or an unproved error: its own signature is read in place of the function's that returns it.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/agent-worktrees`; the other tasks work
without it.
