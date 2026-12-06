# Day 1 review

Scope: part 2 re-review of `internal/day01/day01.go` and `internal/day01/day01_test.go`, checked
against `spec.md`, `design.md`, `tests.md`, `docs/architecture.md` and the code conventions in
CLAUDE.md.

## Tools

- `go test ./...`: all packages pass. `go test -race -count=1 ./internal/day01/` also passes.
- `go vet ./...`: no issues.
- `golangci-lint run ./...`: 0 issues.
- `npx markdownlint-cli2@0.24.2 "**/*.md"`: 0 issues in 24 files. The "Part 2" heading prefixes
  in `spec.md` fix MD024.

## Spec and design

- `SolvePart2` calls `multiplyTopIDs(input, leastFirst)`, which matches the design. Both parts
  share one pipeline (parse, count, rank, select, multiply), and the only difference is the
  comparator.
- Every function signature matches `design.md`. Malformed input, fewer than three distinct IDs
  and a tie at the cutoff each return a wrapped `aocerr.ErrInvalidInput`.
- The part 2 acceptance criterion (`193050`) is covered by the `example` case.
- The design explains why the solver does not check `ctx`: every step is linear or a sort.
- Only `SolvePart1` and `SolvePart2` are exported, each with a one-line doc comment that states
  its contract. There are no what-comments.
- `cmd/solve/days.go` registers both day 1 solvers.

## Tests

- The tests are table-driven in `package day01_test` and use `// Arrange`, `// Act` and
  `// Assert` comments. They use `t.Context()` and match errors with `errors.Is`.
- All 8 cases from the `TestSolvePart1` table in `tests.md` are present, with the same inputs and
  expected results.
- All 8 cases from the `TestSolvePart2` table in `tests.md` are present, with the same inputs and
  expected results. Expected values checked by hand:
  - "least common, not most": the three least common IDs are 7, 5 and 3, so 105.
  - "tie among least three": the three least common IDs are 2, 3 and 5, so 30.
  - "tie for third-least place": IDs 5 and 7 both occur 3 times, so the case errors.
- The test plan covers every part 2 acceptance criterion and edge case in `spec.md`.

## Not blocking

- `docs/architecture.md` uses the name `errInvalidInput`, but the code uses
  `aocerr.ErrInvalidInput`. This is tracked in `todo.md` as a separate task outside day01.

APPROVED
