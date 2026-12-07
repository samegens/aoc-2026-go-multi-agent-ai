# Day 2 part 1 review

## Checks

- `go test ./...`: all packages pass.
- `go vet ./...`: no issues.
- `golangci-lint run ./...`: 0 issues.
- `npx markdownlint-cli2@0.24.2 "**/*.md"`: 0 issues in 27 files.
- `go run ./cmd/solve 02 internal/day02/input.txt`: `Part 1: 3564`. Part 2 returns
  `not implemented`, as expected.

## Notes

The "second line" test case (`internal/day02/day02_test.go:59`) uses `"r\ng"`, a real newline as
`tests.md` asks, so the single-line rule is tested. `travel` (`internal/day02/day02.go:68`) names
the robot's color `current`.

The names in the code match the spec's terms: pattern, color, program, instruction, distance and
total distance. `travel` checks `ctx.Err()` on each instruction. Errors are wrapped with `%w`
and come from `internal/aocerr`. The solver runs in linear time, and the case with 1,000,000
instructions passes. Only `SolvePart1` and `SolvePart2` are exported. `cmd/solve/days.go`
registers day 2. The tests are table-driven and use AAA comments. Every case in `tests.md` is
present with the same input and expected result. The plan covers all four acceptance criteria.

APPROVED
