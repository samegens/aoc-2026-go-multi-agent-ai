# Day 4 review, part 1

Files reviewed: `internal/day04/day04.go`, `internal/day04/day04_test.go` and the day 4 entry in
`cmd/solve/days.go`. I checked them against `spec.md` and `tests.md`.

## Checks

- `go test ./...`: all packages pass.
- `golangci-lint run ./...`: 0 issues.
- `npx markdownlint-cli2@0.24.2 "**/*.md"`: 0 issues in 33 files.
- `go run ./cmd/solve 04 internal/day04/input.txt`: prints `Part 1: 8157` right away. Part 2
  returns `aocerr.ErrNotImplemented` as expected.
- Tests: all 12 cases in `tests.md` are present, with the same inputs and expected results. They
  are table-driven, use AAA comments and live in `package day04_test`. They cover the acceptance
  criterion (`16`) and every per-barcode row of the table.
- Registration: `4: {day04.SolvePart1, day04.SolvePart2}` is correct.
- Context: `sumRequiredInstructions` checks `ctx.Err()` for each barcode and wraps the error with
  `%w`.
- Terms: `barcode`, `illegible`, `requiredInstructions`, `isPrintedBy` and `instructionNumber`
  each mean what the matching term in `spec.md` means. `isPrintedBy` keeps `instructions` as a
  map from instruction number to the color it must print; a missing key means the instruction is
  free.

APPROVED
