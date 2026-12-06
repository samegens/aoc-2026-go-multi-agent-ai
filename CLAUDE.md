# AoC 2026 in Go, multi-agent

Advent of Code solutions in one command line tool. Claude Code agents build each day with TDD.

```bash
solve 07 internal/day07/input.txt   # prints part 1 and part 2
```

## Rules

- Never run sudo: ask the user to run it.
- Never stage, commit or push.
- Never fetch from or submit to adventofcode.com.
- Never commit `input.txt` or `puzzle.md` (gitignored).

## Stack

Go 1.27, standard library first, golangci-lint v2 (`.golangci.yml`).

## Commands

```bash
go test ./...                                     # TDD loop (CI adds -race)
golangci-lint run ./...                           # lint and format check
golangci-lint fmt ./...                           # format
go build -o bin/solve ./cmd/solve                 # build the tool
go run ./cmd/solve 07 internal/day07/input.txt    # solve without building
```

## Layout

- `cmd/solve/`: the CLI. `main.go` calls a testable `run`; `days.go` maps day numbers to solvers.
- `internal/dayNN/`: the day's solver plus handoff files:
  `puzzle.md` (user) → `spec.md` (po) → `design.md` (architect) → `review.md` (reviewer); `input.txt` (user).
- `docs/architecture.md`, `docs/adr/`: system design.
- `.github/workflows/ci.yml`: lint, `go test -race ./...` and `go build ./...` on push to main and on PRs.

## Code conventions

- Each day exports only `Part1` and `Part2`: `func(ctx context.Context, input string) (string, error)`.
- TDD; table-driven tests in `package dayNN_test` with `// Arrange`, `// Act`, `// Assert`.
- Minimal exported surface. Exported identifiers get a one-line doc comment about their contract;
  no other comments unless they explain a non-obvious *why*.

## Workflow

- `/aoc-bootstrap`: one-time system design and the `solve` CLI.
- `/aoc-day dayNN [part]`: po → architect → tester → coder → reviewer, then run `solve`.
- Agents: `.claude/agents/`. Skills: `.claude/skills/`.

## Status

- Agents, skills and lint config are in place. Next: run `/aoc-bootstrap`.
- Decisions: [decisions.md](decisions.md). To-dos: [todo.md](todo.md).
