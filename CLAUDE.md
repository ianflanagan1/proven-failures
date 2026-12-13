# go-facts-proven-failures

A library: the analyzer in `provenfailures` proves which returns say that their
call failed, for no-zero-values and no-value-construction-outside-parse-function,
and reports nothing. It has no command.

## Checks

Every linter, analyzer and unit test runs from the git pre-commit hook,
`.githooks/pre-commit`, which `task setup` turns on. It runs `task
pre-commit`, the fast local gate, which adds what the fixers changed to the
commit. That task refuses to run while the working tree has unstaged changes
or untracked files, so commit with `git add -A && git commit -m "…"`, and
stage everything before running it by hand. No Claude
Code hook checks this project: static-checks leaves alone a project with a
`pre-commit` task.

Run each as `devbox run -- task <name>`:

| Task | Runs |
|---|---|
| `fix` | Every auto-fixer, fixes applied: `golangci-lint fmt`, the custom fixers, `golangci-lint run --fix` and `go mod tidy`. Fails only when a tool errors, never on a finding it can't fix |
| `fix:check` | The same fixers without fixing; fails if any would change a file |
| `lint` | The project's own rules: the pinned toolchain, no import from `testdata/`, and `coupled` |
| `analyze` | `go vet`, golangci-lint (with exhaustruct, which requires every field in every struct literal, and exhaustive, which requires every constant of an enum in each switch on it), the custom analyzers, govulncheck and deadcode |
| `test:unit` | `go test -race ./...` |
| `test:all` (alias `test`) | `go test -race -tags integration ./...`, which would add integration tests; there are none yet |
| `pre-commit` | Refuses unless everything is staged, then `fix`, `lint`, `analyze`, `test:unit`, in that order, then `git add -A`; the hook and `task agent:land` run it |
| `check` | `fix:check`, `lint`, `analyze`, `test:all`; for CI, and changes nothing |

## Tools and layout

The tools, tasks and linter settings come from go-preset-ianf-strict-2
(`~/projects/go/presets/ianf-strict-2`): `devbox.json` includes its
`plugin.json`, each task in `Taskfile.yml` runs the preset's task of the same
name from its `Taskfile.project.yml`, and golangci-lint reads the preset's
`.config/.golangci.yml`. Change a check, or the Go toolchain pin, there, not here.

The preset and the custom analyzers it runs (in `~/projects/go/custom-analyzers`
and `~/projects/go/presets`) aren't published yet. Until they are, `go.work` (not
committed) is a symlink to `../../shared.go.work`, the workspace the Go projects
in `~/projects/go` share, which lists their modules, this one among them. Create
it with `ln -s ../../shared.go.work go.work`.

In `provenfailures/`, `returns.go` finds what a return gives beside an
expression, `writes.go` records where each variable is given a value, `proofs.go`
proves what is non-nil, and `checks.go` proves what a check around a place makes
non-nil there.

The analyzer reports nothing, so its tests check its result through a test-only
probe analyzer in `provenfailures_test.go`, which asks about every expression of
a fixture. An expression it doesn't report is beside neither a failure nor an
unproved error, so a fixture line with no `// want` states that too.

Parallel agent sessions each work in a slot of the agent worktree pool
(`task agent:start`; see `~/projects/agent-worktrees/README.md`), configured by
`.agent-worktrees.toml`. A slot is at `~/agent-worktrees/go/facts/proven-failures/slot-NN`,
so a path to anything outside the repository must not be relative:
`devbox.json` includes the preset through `$HOME`, and each slot gets its own
`go.work`, written from the main checkout's with the slot's path in place of
the main checkout's.

@~/projects/agent-worktrees/AGENT.md
