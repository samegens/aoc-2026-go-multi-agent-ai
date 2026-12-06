# 6. Shared day errors

## Context

Day tests are black-box, in `package dayNN_test` ([ADR 0005](0005-testing-strategy.md)), and
match errors with `errors.Is`. A day exports only `SolvePart1` and `SolvePart2`
([ADR 0002](0002-solver-contract.md)), so its tests cannot reach an error the day declares itself.

## Decision

Package `internal/aocerr` exports the errors that days return, starting with `ErrInvalidInput` and
`ErrNotImplemented`. Days wrap them with `fmt.Errorf("...: %w", err)`. A day that needs a new kind
of error adds it to `aocerr`. `cmd/solve` keeps its own unexported errors, because its tests are in
`package main`.

## Consequences

- Day tests assert the exact error with `errors.Is(err, aocerr.ErrInvalidInput)`.
- Days keep their exported surface to `SolvePart1` and `SolvePart2`.
- Every day reports the same failure with the same error, so the CLI could treat it alike later.
