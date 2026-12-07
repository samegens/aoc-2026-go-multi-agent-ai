# Day 2 part 2 review

## Checks

- `go test ./...`, `go vet ./...` and `golangci-lint run ./...`: all pass, 0 issues.
- `npx markdownlint-cli2@0.24.2 "**/*.md"`: 0 issues in 27 files.
- `TestSolvePart2` has all 7 cases and `TestSolvePart2InvalidInput` all 4 from `tests.md`, with
  the same inputs and expected results. Both are table-driven and use AAA comments. The plan
  covers all 4 part 2 acceptance criteria and both edge cases.

## Notes

`rearrange` follows part 2 rules 1–3: `furthestFrom` (`internal/day02/day02.go:143`) tries
every distance from 6 down to 1 the same way, so distance 6 (the current color) comes first. It
reports `false` only when no instructions are left. `instructionsLeft.use`
(`internal/day02/day02.go:155`) owns the count of each color. The names match the spec's terms:
instructions left, rearranged program, distance. `rearrange` and `travel` check `ctx.Err()` in
their loops and wrap it with `%w`. Time is O(6n) and memory O(n), fast enough for the
1,000,000-instruction cases.

APPROVED
