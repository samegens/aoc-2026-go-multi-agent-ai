# Advent of Code 2026 using multi-agent AI and Go

This year I decided I wanted to use [AoC 2026](https://adventofcode.com/2026) to practice
using multiple agents to program simple applications. I also wanted to freshen up my
Go knowledge.

## Multi-agent setup

[Claude Code](https://claude.com/claude-code) subagents build each day with TDD. Each agent
has one job and limited tools. Agents hand off through files, not chat context.

| Agent | Model | Role | Writes |
| --- | --- | --- | --- |
| `po` | sonnet | Product owner: turns the puzzle into acceptance criteria | `spec.md` |
| `architect` | opus | Tech lead: system design; no code | `docs/` |
| `tester` | sonnet | Test plan: every case with fixed inputs and expected results; no code | `tests.md` |
| `coder` | opus | TDD per planned case: failing test, minimal code, refactor | `*.go` |
| `reviewer` | opus | Read-only review against spec, test plan and linter; reports findings or `APPROVED` | `review.md` |

Agent definitions live in [`.claude/agents/`](.claude/agents/).

### Workflows

Two skills in [`.claude/skills/`](.claude/skills/) chain the agents:

- `/aoc-bootstrap` (once): architect → user approval → tester → coder → reviewer.
  Builds the `solve` CLI and [`docs/architecture.md`](docs/architecture.md).
- `/aoc-day dayNN [part]`: po → tester → coder → reviewer, then runs `solve`
  on the day's input.

The reviewer loops back to the coder at most twice; after that the run stops for a human.

### Per-day handoff files

```text
internal/dayNN/
  puzzle.md    you: the puzzle text (gitignored)
  input.txt    you: your puzzle input (gitignored)
  spec.md      po
  tests.md     tester
  review.md    reviewer
```

### Guardrails

- Agents never stage, commit or push: a human reviews every change.
- Agents never submit to adventofcode.com. `/aoc-day` fetches only a missing part 1 puzzle
  text, once per day, as `aoc-2026-go-multi-agent-ai (puzzle fetcher)`.
- CI runs golangci-lint, markdownlint, `go test -race ./...` and `go build ./...`.

## Usage

```bash
/aoc-day day07 1                                # in Claude Code
go run ./cmd/solve 07 internal/day07/input.txt  # prints part 1 and part 2
```
