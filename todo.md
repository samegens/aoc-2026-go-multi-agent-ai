# To-do

- [x] Run `/aoc-bootstrap` (system design, `solve` CLI with injected `readFile`).
- [x] Re-enable golangci-lint and `go test -race` in `.github/workflows/ci.yml`.
- [ ] Decide: after the coder, send lint issues in `*_test.go` back to the tester (both skills
  and `tester.md`). Compile errors in red tests hide them from golangci-lint.
- [ ] Day 1 with `/aoc-day day01`.

## Later

- [ ] Fetch input with the user's session cookie.
- [ ] Benchmarks per day.
- [ ] Dependabot for Go modules and GitHub Actions.
- [ ] Generate the day scaffold from a template.
- [ ] Shared `internal/parse` package once two or more days need the same parsing.
