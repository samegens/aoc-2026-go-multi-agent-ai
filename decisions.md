# Decisions

- **Go 1.27, standard library first.** Latest stable; the stdlib covers what AoC needs.
- **One CLI binary `solve <day> <input-file>` that prints both parts.** Simplest way to run any day.
- **Day argument accepts `07` and `day07`; folders are `internal/dayNN/`.** Go package names can't
  start with a digit, and folder and package names should match.
- **A registry in `cmd/solve/days.go` maps day numbers to solvers.** Adding a day is one line.
- **Solver signature `func(ctx context.Context, input string) (string, error)`.** Uniform registry,
  cancellable with Ctrl+C via `signal.NotifyContext`, answers of any type as text.
- **`main` only wires a testable `run(ctx, args, stdout) error`.** The CLI is tested without a process.
- **Answers on stdout, errors on stderr, non-zero exit code on failure.** Plays well with scripts.
- **`input.txt` and `puzzle.md` are gitignored.** AoC asks not to redistribute them.
- **golangci-lint with `default: all` and a few documented disables.** Strict by default.
- **GitHub Actions CI: one job with lint, `go test -race` and build, on push to main and on PRs.**
  Go version comes from `go.mod` and golangci-lint matches the local version, so CI and local agree.
  Actions are pinned to major versions for readability; the token is read-only.
- **Doc comments only on a minimal exported surface, describing the contract.** Satisfies the linter
  without comments that explain what code does.
- **Agents hand off through files in the day folder.** Subagents don't share context.
- **Models: opus for architect, coder, reviewer; sonnet for po, tester.** Strongest reasoning where
  design, algorithms and review quality matter; a cheaper model for routine work.
- **No agent has the Agent tool.** The skills in the main session orchestrate the flow.
- **Safety rules enforced in `.claude/settings.json` deny rules.** sudo, git add/commit/push, adventofcode.com.
