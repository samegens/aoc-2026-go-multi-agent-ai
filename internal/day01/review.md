# Day 1 review

## Scope

Part 1 changes in these files:

- `internal/day01/day01.go`
- `internal/day01/day01_test.go`
- `cmd/solve/days.go`

I checked them against `spec.md`, `design.md`, `tests.md`, `docs/architecture.md` and
`CLAUDE.md`.

## Checks

- `go test ./...`: ok (`cmd/solve`, `internal/day01`).
- `go vet ./...`: no issues.
- `golangci-lint run ./...`: 0 issues.
- `npx markdownlint-cli2@0.24.2 "**/*.md"`: 0 issues in 23 files.

## Findings

- **Contract:** The package exports only `SolvePart1` and `SolvePart2`, each with the documented
  signature and a one-line doc comment. `SolvePart2` returns `aocerr.ErrNotImplemented`.
- **Design:** The helpers match `design.md`: `parseIDs`, `countIDs`, `rankByCount`, `selectTop`
  and `multiplyIDs`, plus a small `isTiedAtCutoff` predicate. Errors wrap
  `aocerr.ErrInvalidInput` with `%w` and carry the messages from the design. The solver does
  not check `ctx`, as the design decides. It uses only the standard library and `aocerr`.
- **Edge cases:** Fewer than three distinct IDs, including empty input, returns an error. So
  does a tie for third place. A tie inside the top three is accepted. The sort has no
  tie-breaker, and map order is random, so the tie check is what keeps the result
  deterministic.
- **Tests:** All 8 cases in `tests.md` are present with the same names, inputs and expected
  results. The `example` constant matches the spec's acceptance input. The tests are
  table-driven in `package day01_test`, use `t.Parallel()` and `t.Context()`, have
  `// Arrange`, `// Act` and `// Assert` comments, match errors with `errors.Is`, and do no
  file I/O. Every acceptance criterion and edge case in `spec.md` has a test.
- **Registry:** `cmd/solve/days.go` adds the single line `1: {day01.SolvePart1,
  day01.SolvePart2}`, as `docs/architecture.md` prescribes.
- **Style:** Names are clear, functions are small, each function stays at one level of
  abstraction, and there are no comments explaining what the code does.

## Notes (not blocking)

- `docs/architecture.md:44` and `docs/architecture.md:46` still name unexported
  `errInvalidInput` and `errNotImplemented`. `CLAUDE.md` and the code use
  `aocerr.ErrInvalidInput` and `aocerr.ErrNotImplemented` from `internal/aocerr`. This
  predates day 1 and is outside this change. Fix it separately in the architecture doc.
- `internal/day01/day01.go:77` and `internal/day01/day01.go:80` are longer than 100
  characters. The linter does not flag them and `CLAUDE.md` limits only Markdown line length.
  Wrapping the `fmt.Errorf` arguments onto separate lines would make them easier to read.

APPROVED
