# 5. Testing strategy

## Context

Agents build each day with TDD: the tester writes failing tests, the coder makes them pass and
never edits tests. Tests must therefore pin behaviour through a stable surface, not internals.

## Decision

- Day tests are black-box, in `package dayNN_test`, through `SolvePart1` and `SolvePart2`.
  They use the puzzle examples from `spec.md` and at least one malformed-input case.
- CLI tests are in `package main` through `app.run` with a fake registry, a fake `readFile`
  (fixed content, or an error wrapping `fs.ErrNotExist` for a missing file), a `bytes.Buffer`
  and `t.Context()`. One separate test reads a real file from `t.TempDir()` through
  `os.ReadFile`.
- All tests are table-driven with `t.Run`, call `t.Parallel()` and mark
  `// Arrange`, `// Act`, `// Assert`.
- Errors are matched with `errors.Is`; answers are compared as strings.
- CI runs `go test -race ./...`.

## Consequences

- The coder can restructure a day's helpers freely without breaking tests.
- Real puzzle input is never used in tests, because `input.txt` is gitignored and absent in CI.
- Unexported helpers are tested only through the exported functions; a helper that needs its
  own tests is a sign it belongs in a shared package.
