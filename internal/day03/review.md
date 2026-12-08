# Review: day 03 part 2

Files reviewed: `internal/day03/day03.go` and `internal/day03/day03_test.go`, checked against
`spec.md` and `tests.md` in the same folder.

## Checks

- **Tools:** `go test ./...` passes and `go vet ./...` is clean. `golangci-lint run ./...`
  reports 0 issues. `npx markdownlint-cli2@0.24.2 "**/*.md"` reports 0 issues in 30 files.
- **Spec:** `square.corners()` gives exactly the corners in part 2 rule 1: (r, c),
  (r+dr, c+dc), (r+dr+dc, c+dc-dr) and (r+dc, c-dr). `corners()` always turns clockwise, so a
  square's four directed sides are the four quarter turns of one side. Exactly one of them has
  `rows >= 0` and `columns >= 1`, so `sidesAtAnyRotation` reaches each set of corners from one
  corner and one side only (rule 4). For part 1, `alignedSides` gives (0, size), whose corners
  are the same as in part 1 rule 1.
- **Terms:** `forestMap`, `position`, `side`, `square`, `corner` and `quarterTurn` each mean
  what the matching term in `spec.md` means. `quarterTurn` says it turns clockwise on the map
  (right becomes down), and the code matches: `(rows, columns)` becomes `(columns, -rows)`.
- **Tests:** all 13 part 1 cases and all 12 part 2 cases from `tests.md` are in the tables, with
  the same inputs and expected results. Together they cover all acceptance examples of both
  parts. The tests are table-driven, have AAA comments and live in `package day03_test`.
- **Speed:** `ctx.Err()` is checked once per row. `countSquaresAt` skips a corner that is not a
  tree before the loop over sides, a guard CLAUDE.md allows. On the real 140x141 input, a built
  `solve 03` takes 0.42 s of wall time for both parts.
- **Go practices:** errors are wrapped with `%w`, only the standard library is used, and the
  exported surface is just `SolvePart1` and `SolvePart2`.

## Findings

None.

## Verdict

APPROVED
