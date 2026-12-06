# 1. One CLI with a registry of days

## Context

Every day needs a way to run its solver on the user's input. A binary per day duplicates the
argument handling, file reading and output formatting.

## Decision

One binary, `solve <day> <input-file>`, prints both parts. The day argument accepts `07`, `7`
and `day07`. `cmd/solve/days.go` has a `days()` function that returns a `map[int]day`, where a
`day` holds the two solver functions. Registering a day is one line in that map.

## Consequences

- Adding a day touches one line outside the day folder.
- All days share one argument parser, one output format and one set of CLI tests.
- `days()` is a function, not a package-level variable, so there is no global state and tests
  build their own registry.
- `cmd/solve` imports every day package; the binary grows with each day, which is negligible.
