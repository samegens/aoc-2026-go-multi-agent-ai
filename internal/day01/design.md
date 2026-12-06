# Day 1 design

## Files

- `internal/day01/day01.go`: `package day01`, the solvers and unexported helpers.
- `internal/day01/day01_test.go`: `package day01_test`, black-box tests.

Standard library only (`context`, `fmt`, `slices`, `strconv`, `strings`, `cmp`) plus
`internal/aocerr`.

## Types and functions

```go
// SolvePart1 returns the product of the three IDs that occur most often.
func SolvePart1(ctx context.Context, input string) (string, error)

// SolvePart2 returns the part 2 answer for the puzzle input.
func SolvePart2(ctx context.Context, input string) (string, error) // aocerr.ErrNotImplemented

type idCount struct {
    id, count int
}

func parseIDs(input string) ([]int, error)
func countIDs(ids []int) map[int]int
func rankByCount(counts map[int]int) []idCount
func selectTop(ranked []idCount, n int) ([]idCount, error)
func multiplyIDs(top []idCount) int
```

- `SolvePart1` chains the helpers and formats the product with `strconv.Itoa`.
- `parseIDs`: `strings.TrimSpace` the input, split on `"\n"`, `strconv.Atoi` each line. A bad
  line returns `fmt.Errorf("line %d: %w", n, aocerr.ErrInvalidInput)`.
- `countIDs`: `map[int]int` from ID to occurrences.
- `rankByCount`: the map as a slice, sorted with `slices.SortFunc` by count, highest first.
- `selectTop`: the first `n` entries, or an error for the two edge cases below.
- `multiplyIDs`: the product of the IDs. The real input has IDs of at most five digits, so three
  of them fit an `int` (64-bit); no `math/big`.

## Edge cases

Both return a wrapped `aocerr.ErrInvalidInput`; no new error is needed.

- **Fewer than three distinct IDs** (including empty input):
  `fmt.Errorf("need 3 distinct IDs, got %d: %w", len(ranked), aocerr.ErrInvalidInput)`.
  The puzzle has no answer for that input.
- **Tie for third place**: the third and fourth entries have the same count, so the third ID is
  ambiguous and any pick could give a wrong answer. Return
  `fmt.Errorf("tie for place 3 at count %d: %w", count, aocerr.ErrInvalidInput)`.
  Ties among the top three are fine: the product does not depend on their order. Because the
  check covers every tie that matters, the sort needs no tie-breaker.

## Algorithm and complexity

One pass to parse and count, then a sort of the distinct IDs: O(n + k log k) time and O(k)
memory for n lines and k distinct IDs. Every step is linear or a sort on a few thousand
values, so the solver does not check `ctx`.

## Part 2

Part 2 likely changes how many IDs to pick, how to rank them (least common, a count threshold)
or how to combine them (sum instead of product). `parseIDs`, `countIDs` and `rankByCount` are
reusable as they are; `selectTop` already takes `n`. A different ranking adds a comparison
function parameter to `rankByCount` only once part 2 needs it.
