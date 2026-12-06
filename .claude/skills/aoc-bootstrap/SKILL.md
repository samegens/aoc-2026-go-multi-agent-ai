---
name: aoc-bootstrap
description: One-time system design, then build the solve CLI with TDD.
disable-model-invocation: true
---

# AoC bootstrap

Run each step with the named subagent. Pass file paths, not context.

1. **architect**: write `docs/architecture.md` and ADRs in `docs/adr/`.
2. **Stop.** Show the user a summary and wait for approval or changes.
3. **tester**: write `cmd/solve/tests.md` from `docs/architecture.md`, for tests through
   `app.run(ctx, args, stdout)` with a fake registry and a fake file reader: prints both parts,
   accepts `07` and `day07`, unknown day, missing file, wrong argument count, solver error,
   passes `ctx` to the solvers. One separate test reads a real file from `t.TempDir()` through
   `os.ReadFile`.
4. **coder**: build `cmd/solve` with TDD from `cmd/solve/tests.md` (`main.go` with
   `signal.NotifyContext`, errors to stderr, exit code 1; `run` reading the input through the
   injected `readFile`; an empty registry in `days.go`).
5. **reviewer** → save its output to `cmd/solve/review.md`. If not `APPROVED`,
   send the findings to **coder** and run **reviewer** again. Max 2 loops; then stop and report.
6. Run the CI checks: `golangci-lint run ./...`, `npx markdownlint-cli2@0.24.2 "**/*.md"`,
   `go test -race ./...`, `go build ./...`.
   Update CLAUDE.md status and todo.md. Report what was created. Never stage or commit.
