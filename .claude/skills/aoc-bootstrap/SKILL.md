---
name: aoc-bootstrap
description: One-time system design, then build the solve CLI with TDD.
disable-model-invocation: true
---

Run each step with the named subagent. Pass file paths, not context.

1. **architect**: write `docs/architecture.md` and ADRs in `docs/adr/`.
2. **Stop.** Show the user a summary and wait for approval or changes.
3. **tester**: tests for `cmd/solve` from `docs/architecture.md`, through `run(ctx, args, stdout)`
   with a fake registry: prints both parts, accepts `07` and `day07`, unknown day,
   missing file, wrong argument count, solver error.
4. **coder**: implement `cmd/solve` (`main.go` with `signal.NotifyContext`, errors to stderr,
   exit code 1; `run`; an empty registry in `days.go`).
5. **reviewer** → save its output to `cmd/solve/review.md`. If not `APPROVED`,
   send the findings to **coder** and run **reviewer** again. Max 2 loops; then stop and report.
6. Run `go test ./...`, `golangci-lint run ./...` and `go build -o bin/solve ./cmd/solve`.
   Update CLAUDE.md status and todo.md. Report what was created. Never stage or commit.
