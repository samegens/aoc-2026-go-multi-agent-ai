# 2. Solver contract

## Context

The registry needs one function type for all days. Answers can be small numbers, numbers beyond
`int64` or text. Some puzzles run for seconds and should stop on Ctrl+C.

## Decision

Each day package exports only:

```go
func SolvePart1(ctx context.Context, input string) (string, error)
func SolvePart2(ctx context.Context, input string) (string, error)
```

`input` is the file content, unchanged. Malformed input returns a wrapped
`aocerr.ErrInvalidInput` ([ADR 0006](0006-shared-day-errors.md)). Long-running loops return
`ctx.Err()` once the context is done. Until part 2 is solved, `SolvePart2` returns
`aocerr.ErrNotImplemented`.

## Consequences

- The registry stores both parts with one type, and the CLI prints any answer as text.
- Each day owns its parsing, including trimming a trailing newline.
- Tests compare strings, so expected answers read the same as the puzzle text.
- Solvers convert their result to a string, usually with `strconv`.
