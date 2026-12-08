# AoC 2026 in Go, multi-agent

Advent of Code solutions in one command line tool. Claude Code agents build each day with TDD.

```bash
solve 07 internal/day07/input.txt   # prints part 1 and part 2
```

## Rules

- Never run sudo: ask the user to run it.
- Never stage, commit or push.
- Never submit to adventofcode.com. Only `/aoc-day` step 0 fetches from it: the part 1 puzzle
  page, once per day, never the input.
- Never commit `input.txt` or `puzzle.md` (gitignored).
- Write every file for a reader who never saw an earlier version: no change history in code,
  comments or docs ("was X", "now", "no longer", "did not exist when"). History belongs in Git.

## Stack

Go 1.27, standard library first, golangci-lint v2 (`.golangci.yml`).

## Commands

```bash
go test ./...                                     # TDD loop (CI adds -race)
golangci-lint run ./...                           # lint and format check
golangci-lint fmt ./...                           # format
npx markdownlint-cli2@0.24.2 "**/*.md"            # Markdown lint, as in CI
go build -o bin/solve ./cmd/solve                 # build the tool
go run ./cmd/solve 07 internal/day07/input.txt    # solve without building
```

## Layout

- `cmd/solve/`: the CLI. `main.go` calls a testable `run` in `run.go`; `days.go` maps day
  numbers to solvers.
- `internal/dayNN/`: the day's solver plus handoff files:
  `puzzle.md` (user) → `spec.md` (po) → `tests.md` (tester) → `review.md` (reviewer);
  `input.txt` (user).
- `internal/aocerr/`: errors shared by all days, so black-box tests can match them.
- `docs/architecture.md`, `docs/adr/`: system design.
- `.github/workflows/ci.yml`: Go lint, Markdown lint, `go test -race ./...` and `go build ./...`
  on push to main and on PRs.

## Code conventions

- Each day exports only `SolvePart1` and `SolvePart2`:
  `func(ctx context.Context, input string) (string, error)`.
  Errors come from `internal/aocerr`; the tester names new ones in `tests.md`, the coder adds them.
- Empty input is an error (`aocerr.ErrInvalidInput`): a puzzle input is never empty, so an empty
  one is a user mistake. The tester plans an empty-input case for each part.
- Each part must finish within 10 seconds. Solvers check `ctx.Err()` in their loops, so the
  deadline stops a slow solution while it runs instead of after it finishes.
- No upfront day design: it emerges through TDD. The architect only designs the system.
- TDD: the tester plans the cases in `tests.md`, the coder writes tests and code one case at a
  time. Table-driven tests in `package dayNN_test` with `// Arrange`, `// Act`, `// Assert`.
- Unit tests never touch the file system: inject I/O as a dependency and cover the real
  implementation with a single test.
- Minimal exported surface. Exported identifiers get a one-line doc comment about their contract.
- Model puzzle concepts as named types when a bare `int`, `string` or slice can't say what a value
  means (an encoding, a unit, an index). The type's doc comment says what a value means;
  operations on it become methods.
- Command-query separation: a function either reports a value or changes state. One that must
  do both says so in its name (`tryPrint`), as `TryLock` does.
- Comments may explain what a value means or a non-obvious *why*, never what code does.
- Balance readability and speed as an experienced Go developer would. Use the efficient idiom
  whenever it reads just as well: `strings.Builder` over repeated `+=`, a map or set for lookups
  instead of a scan, a guard that skips work which cannot count, an algorithm whose complexity
  fits the input. Tweaks that hide meaning (preset capacity, values encoded as numbers, modulo
  tricks) only when a timed run on the real input shows they are needed, or when the linter
  requires them (`prealloc` asks for preset capacity). The linter wins over this rule. Aim for
  about a second per part, well within the 10-second limit.
- Follow Effective Go and the Google Go Style Guide. Names: MixedCaps; upper case only to export.
  A function that does work starts with a verb, even when it returns a value (`parseDay`,
  `SolvePart1`); only cheap accessors are nouns, with no `Get` (`days`, `Owner`).
- All Markdown passes markdownlint (`.markdownlint-cli2.jsonc`): lines up to 100 characters,
  blank lines around headings and lists, a `#` heading first. Fix warnings; never disable rules.

## Workflow

- `/aoc-bootstrap`: one-time system design and the `solve` CLI.
- `/aoc-day dayNN [part]`: po → tester → coder → reviewer, then run `solve`.
- Agents: `.claude/agents/`. Skills: `.claude/skills/`.
- Feedback goes into the instructions, not the output. When the user disagrees or wants a change,
  first find the instruction that caused it (CLAUDE.md, agents, skills, configs) and change that.
  The user rolls back the output and reruns the command. Edit output only when asked.
- When an agent falls short, first make its goal clear: what its output is for and who uses it.
  Add explicit lower-level rules only when a clear goal is not enough.

## Status

- Bootstrap done: architecture, ADRs and the `solve` CLI with injected `readFile`; CI runs all
  checks.
- `solve` gives each part a 10-second deadline, approved in `cmd/solve/review.md`.
- Days 1 to 4, parts 1 and 2, done and approved.
- Decisions: [decisions.md](decisions.md). To-dos: [todo.md](todo.md).
