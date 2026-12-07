# Architecture

One Go module (`aoc2026`) with one command line tool, `solve`, that runs any day's solver on an
input file and prints both answers. Standard library only.

## Structure

```text
cmd/solve/
  main.go        signal handling, stderr, exit code
  run.go         app.run: arguments → day → input → answers
  days.go        the registry: day number → solvers
  run_test.go    tests through app.run with a fake registry
  tests.md       test plan
internal/dayNN/
  dayNN.go       SolvePart1, SolvePart2 and unexported helpers
  dayNN_test.go  table-driven tests on the puzzle examples
  *.md           handoff files: spec, test plan, review
internal/aocerr/
  aocerr.go      errors shared by all days
docs/
  architecture.md
  adr/           one record per key decision
```

Days depend on nothing but the standard library and `internal/aocerr`. `cmd/solve` depends on
the days. Days never depend on each other; shared parsing moves to `internal/parse` once two days
need it.

## The solver contract

Each day package exports exactly two functions ([ADR 0002](adr/0002-solver-contract.md)):

```go
// SolvePart1 returns the part 1 answer for the puzzle input.
func SolvePart1(ctx context.Context, input string) (string, error)

// SolvePart2 returns the part 2 answer for the puzzle input.
func SolvePart2(ctx context.Context, input string) (string, error)
```

- `input` is the file content, unchanged. Each day parses it and tolerates a trailing newline.
- The answer is text, so numbers of any size and string answers fit the same signature.
- Malformed input returns a wrapped `aocerr.ErrInvalidInput`, never a panic.
- Each part has 10 seconds: `run` gives each solver a context with that deadline. Solvers check
  `ctx.Err()` in their loops and return it, so the deadline or Ctrl+C stops a slow solver while
  it runs.
- Until part 2 is solved, `SolvePart2` returns `aocerr.ErrNotImplemented`.

## The `solve` CLI and its registry

```bash
solve 07 internal/day07/input.txt
```

```text
Part 1: 1234
Part 2: 5678
```

`days.go` holds the registry ([ADR 0001](adr/0001-one-cli-with-registry.md)):

```go
type solverFunc func(ctx context.Context, input string) (string, error)

type day struct {
    part1, part2 solverFunc
}

func days() map[int]day // one line per day: 7: {day07.SolvePart1, day07.SolvePart2}
```

`run.go` holds the testable core ([ADR 0003](adr/0003-testable-run.md)):

```go
type app struct {
    days        map[int]day
    readFile    func(name string) ([]byte, error)
    partTimeout time.Duration // zero means the 10-second default
}

func (a app) run(ctx context.Context, args []string, stdout io.Writer) error
```

`run` takes the arguments without the program name and does, each step a small function:

1. Check there are exactly two arguments, else `errUsage`.
2. `parseDay`: strip an optional `day` prefix and parse the number, so `07`, `7` and `day07`
   all mean day 7. Anything else is `errUsage`.
3. Look the day up in `a.days`, else `errUnknownDay`.
4. Read the file through `a.readFile`; wrap the error with the path.
5. Run part 1 and print `Part 1: <answer>`, then run part 2 and print `Part 2: <answer>`.
   Part 1 prints before part 2 runs, so a part 1 answer is visible while part 2 is unsolved.
   A solver error is wrapped with the part (`part 2: ...`) and returned; nothing runs after it.
   Each part runs with its own deadline, `context.WithTimeout(ctx, timeout)`, so a slow part
   fails with `context.DeadlineExceeded`. Tests set a short `partTimeout`; `main` leaves it zero.

`main.go` only wires: `main` calls `os.Exit(runMain())`. `runMain` creates the context with
`signal.NotifyContext(ctx, os.Interrupt)`, defers `stop`, calls
`app{days: days(), readFile: os.ReadFile}.run` with `os.Args[1:]` and `os.Stdout`, prints any
error to stderr and returns the exit code. The split keeps `os.Exit` out of the function with
the `defer`.

## Error handling and exit codes

See [ADR 0004](adr/0004-errors-and-exit-codes.md) and
[ADR 0006](adr/0006-shared-day-errors.md).

- Errors are package-level sentinels wrapped with `fmt.Errorf("...: %w", err)` to add context
  such as the day or path. Tests match them with `errors.Is`.
- `cmd/solve` owns the unexported `errUsage` and `errUnknownDay`. Days return the shared
  `aocerr.ErrInvalidInput` and `aocerr.ErrNotImplemented` from `internal/aocerr`, and add a new
  error there when they need one. The CLI prints them without inspecting them.
- Answers go to stdout; errors go to stderr as `solve: <error>`. `errUsage` also prints
  `usage: solve <day> <input-file>`.
- Exit code `0` on success, `1` on any error, including cancellation.

## Testing strategy

See [ADR 0005](adr/0005-testing-strategy.md).

- TDD: the tester writes the test plan `tests.md` from the spec; the coder adds its
  cases one at a time: failing test, minimal code, refactor.
- Table-driven tests with `t.Run`, `t.Parallel()` and `// Arrange`, `// Act`, `// Assert`.
- Days: black-box tests in `package dayNN_test` through `SolvePart1` and `SolvePart2`, using
  the puzzle examples from `spec.md`, plus a case for malformed input.
- CLI: tests in `package main` through `app.run` with a fake registry of stub solvers, a fake
  `readFile`, a `bytes.Buffer` for stdout and `t.Context()`. Cases: both parts printed, `07`
  and `day07`, unknown day, missing file (the fake returns an error wrapping `fs.ErrNotExist`),
  wrong argument count, solver error, and the per-part deadline with a short `partTimeout`. One
  separate test reads a real file from `t.TempDir()` through `os.ReadFile`. `main` and `runMain`
  stay untested wiring.
- CI runs `go test -race ./...`, golangci-lint, markdownlint and `go build ./...`.
