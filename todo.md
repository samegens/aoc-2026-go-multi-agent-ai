# To-do

- [x] Run `/aoc-bootstrap` (system design, `solve` CLI with injected `readFile`).
- [x] Re-enable golangci-lint and `go test -race` in `.github/workflows/ci.yml`.
- [x] Day 1 part 1 with `/aoc-day day01 part1`.
- [ ] Day 1 part 2 with `/aoc-day day01 part2` (add part 2 text to `puzzle.md` first).
- [ ] Fix `docs/architecture.md:44,46`: name `aocerr.ErrInvalidInput` and
  `aocerr.ErrNotImplemented`.

## Later

- [ ] Fetch input with the user's session cookie.
- [ ] Benchmarks per day.
- [ ] Dependabot for Go modules and GitHub Actions.
- [ ] Generate the day scaffold from a template.
- [ ] Shared `internal/parse` package once two or more days need the same parsing.
