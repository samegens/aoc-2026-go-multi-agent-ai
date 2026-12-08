# Day 4 review, part 2

Files reviewed: `internal/day04/day04.go` and `internal/day04/day04_test.go`, checked against
`spec.md` and `tests.md` for both parts.

## Checks

- `go test ./...` passes. `go vet ./internal/day04/` is clean.
- `golangci-lint run ./...` reports 0 issues.
- `npx markdownlint-cli2@0.24.2 "**/*.md"` reports 0 issues in 33 files.
- Terms: each value has the type and name of its spec term (list, document, barcode, giant
  barcode).
  - `parseLines` validates each line of the input and returns `[]string`, with "line N" errors.
  - Part 1 makes its barcodes with `toBarcodes(list)`.
  - Part 2 builds its one barcode with `joinGiantBarcode(document)`, which is
    `barcode(strings.Join(document, ""))`.
- Part 1: rules 1 to 6 hold. `requiredInstructions` checks `ctx.Err()` in its loop and wraps the
  error with `%w`. `sumRequiredInstructions` adds the barcode number when it wraps an error.
- Part 2: it follows rules 1 and 2. `SolvePart2` wraps the solver's error with "giant barcode".
- Tests: all 12 part 1 cases and all 7 part 2 cases in `tests.md` are in the test file, with the
  same input and expected result. They are table-driven and have AAA comments. Every acceptance
  criterion is covered: the example list (`16`) and the example document (`16`).
- Speed: both parts take 0.03 s on the real input. The work is O(answer × length) on a
  24,007-character giant barcode, which fits the input.

## Findings

None.

APPROVED
