# 3. Testable `run` with an injected registry

## Context

`main` cannot be tested without starting a process: it reads `os.Args`, writes to the real
stdout and calls `os.Exit`. CLI tests also need stub solvers instead of the real days.

## Decision

`cmd/solve/run.go` defines `type app struct{ days map[int]day }` with
`func (a app) run(ctx context.Context, args []string, stdout io.Writer) error`.
`main` calls `os.Exit(runMain())`; `runMain` sets up `signal.NotifyContext`, calls
`app{days: days()}.run(ctx, os.Args[1:], os.Stdout)`, prints errors to stderr and returns the
exit code.

## Consequences

- Tests build `app{days: fake}` and check output in a `bytes.Buffer`, without a process.
- No package-level mutable state; the registry is a value.
- `os.Exit` runs after the deferred `stop` has run, because they live in different functions.
- `main` and `runMain` are thin wiring and stay untested.
