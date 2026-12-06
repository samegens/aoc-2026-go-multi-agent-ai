# 3. Testable `run` with an injected registry

## Context

`main` cannot be tested without starting a process: it reads `os.Args`, writes to the real
stdout and calls `os.Exit`. CLI tests also need stub solvers instead of the real days.

## Decision

`cmd/solve/run.go` defines an `app` struct with two fields, `days map[int]day` and
`readFile func(name string) ([]byte, error)`, and
`func (a app) run(ctx context.Context, args []string, stdout io.Writer) error`.
`run` reads the input through `a.readFile` and wraps the error with the path.
`main` calls `os.Exit(runMain())`; `runMain` sets up `signal.NotifyContext`, calls
`app{days: days(), readFile: os.ReadFile}.run(ctx, os.Args[1:], os.Stdout)`, prints errors to
stderr and returns the exit code.

## Consequences

- Tests build `app{days: fake, readFile: fakeRead}` and check output in a `bytes.Buffer`,
  without a process or the file system.
- One separate test covers `os.ReadFile` with a real file in `t.TempDir()`.
- No package-level mutable state; the registry and the file reader are values.
- `os.Exit` runs after the deferred `stop` has run, because they live in different functions.
- `main` and `runMain` are thin wiring and stay untested.
