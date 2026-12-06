# 5. Testing strategy

## Context

Agents build each day with TDD. Tests must pin behaviour through a stable surface, not
internals, and the expected results must not come from the agent that writes the code.

## Decision

- The tester writes `tests.md`: every case with fixed inputs and expected results, taken from
  `spec.md`. The coder writes the Go tests from it, one case at a time (red, green, refactor),
  and never changes a planned case. The reviewer checks the tests against `tests.md`.
- Day tests are black-box, in `package dayNN_test`, through `SolvePart1` and `SolvePart2`.
  They use the puzzle examples from `spec.md` and at least one malformed-input case.
- CLI tests are in `package main` through `app.run` with a fake registry, a fake `readFile`
  (fixed content, or an error wrapping `fs.ErrNotExist` for a missing file), a `bytes.Buffer`
  and `t.Context()`. One separate test reads a real file from `t.TempDir()` through
  `os.ReadFile`.
- All tests are table-driven with `t.Run`, call `t.Parallel()` and mark
  `// Arrange`, `// Act`, `// Assert`.
- Errors are matched with `errors.Is`; day tests match the shared `aocerr` errors
  ([ADR 0006](0006-shared-day-errors.md)). Answers are compared as strings.
- CI runs `go test -race ./...`.

## Consequences

- The coder can restructure a day's helpers freely without breaking tests.
- One agent owns all Go code, so test code is linted, formatted and refactored with the code it
  tests, and the design grows in small TDD steps.
- Real puzzle input is never used in tests, because `input.txt` is gitignored and absent in CI.
- Unexported helpers are tested only through the exported functions; a helper that needs its
  own tests is a sign it belongs in a shared package.
