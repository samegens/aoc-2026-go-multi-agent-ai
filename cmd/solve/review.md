# Review: cmd/solve, 10-second per-part deadline

## Scope

- Code: `cmd/solve/run.go`.
- Tests: `cmd/solve/deadline_test.go`.
- Test plan: `cmd/solve/tests.md`.
- Checked against `docs/architecture.md`, `decisions.md` and `CLAUDE.md`.

## Tool results

- `go vet ./...`: clean.
- `go test -race -count=1 ./...`: ok (`cmd/solve` and `internal/day01`).
- `golangci-lint run ./...`: 0 issues.
- `npx markdownlint-cli2@0.24.2 "**/*.md"`: 0 issues.

## Checks

- **Design:** `solvePart` wraps each part in `context.WithTimeout(ctx, a.timeout())` and defers
  `cancel`, so each part gets its own deadline. A shorter parent deadline still wins and Ctrl+C
  cancellation is kept. Errors are wrapped with `%w` and the part number. This matches
  `docs/architecture.md` step 5 and the 10-second decision in `decisions.md`.
- **The `partTimeout` field:** its zero value means the default, so `main.go` and the other tests
  leave it unset. It is documented in `docs/architecture.md`.
- **Code quality:** small functions at one level of abstraction; `timeout()` is a cheap
  accessor, so a noun fits; no what-comments.
- **Tests:** table-driven with AAA comments. None sleeps or waits 10 seconds: blocking stubs wait
  on `<-ctx.Done()` with a 20 ms timeout. Every case in `tests.md` is present with the same
  inputs and expectations: 4 in `TestAppRunGivesEachPartDeadline`, 4 in
  `TestAppRunStopsSlowSolver` and 2 in `TestAppRunKeepsCallerCancellation`.
- **Formatting:** no blank line before `// Assert` when it starts with `if err != nil`; gofumpt
  removes it, as in `run_test.go`.

APPROVED
