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

// SolvePart2 returns the product of the three IDs that occur least often.
func SolvePart2(ctx context.Context, input string) (string, error)

type idCount struct {
    id, count int
}

func multiplyTopIDs(input string, order func(a, b idCount) int) (string, error)
func mostFirst(a, b idCount) int
func leastFirst(a, b idCount) int

func parseIDs(input string) ([]int, error)
func countIDs(ids []int) map[int]int
func rankByCount(counts map[int]int, order func(a, b idCount) int) []idCount
func selectTop(ranked []idCount, n int) ([]idCount, error)
func isTiedAtCutoff(ranked []idCount, n int) bool
func multiplyIDs(top []idCount) int
```

- `SolvePart1` returns `multiplyTopIDs(input, mostFirst)`; `SolvePart2` returns
  `multiplyTopIDs(input, leastFirst)`. The parts differ only in the ranking order.
- `multiplyTopIDs` chains parse, count, rank, select and multiply, and formats the product with
  `strconv.Itoa`.
- `mostFirst`: `cmp.Compare(b.count, a.count)`. `leastFirst`: `cmp.Compare(a.count, b.count)`.
- `parseIDs`: `strings.TrimSpace` the input, split on `"\n"`, `strconv.Atoi` each line. A bad
  line returns `fmt.Errorf("line %d: %w", n, aocerr.ErrInvalidInput)`.
- `countIDs`: `map[int]int` from ID to occurrences.
- `rankByCount`: the map as a slice, sorted with `slices.SortFunc(ranked, order)`.
- `selectTop`: the first `n` entries of the ranking, or an error for the two edge cases below.
  "Top" means first in the given order, so it serves both parts unchanged.
- `multiplyIDs`: the product of the IDs. The real input has IDs of at most five digits, so three
  of them fit an `int` (64-bit); no `math/big`.

## Edge cases

Both parts share them. Both return a wrapped `aocerr.ErrInvalidInput`; no new error is needed.

- **Fewer than three distinct IDs** (including empty input):
  `fmt.Errorf("need 3 distinct IDs, got %d: %w", len(ranked), aocerr.ErrInvalidInput)`.
  The puzzle has no answer for that input.
- **Tie at the cutoff**: the third and fourth entries in ranking order have the same count, so
  the third ID is ambiguous and any pick could give a wrong answer. Return
  `fmt.Errorf("tie for place 3 at count %d: %w", count, aocerr.ErrInvalidInput)`.
  Ties within the selected three are fine: the product does not depend on their order. Because
  the check covers every tie that matters, neither order needs a tie-breaker.

For part 2 these cases mirror part 1 on the least common end: a tie for third-least place, and
a tie among the three least common IDs, which is fine.

## Algorithm and complexity

One pass to parse and count, then a sort of the distinct IDs: O(n + k log k) time and O(k)
memory for n lines and k distinct IDs, for both parts. Every step is linear or a sort on a few
thousand values, so the solvers do not check `ctx`.

## Part 2

Part 2 ranks least common first; parsing, counting, selecting and multiplying are unchanged.
Passing the order to `rankByCount` keeps one pipeline for both parts (DRY) and makes the
difference between the parts a single named comparator. Example: counts 55:1, 45:2, 78:3,
76:4, so the answer is 55 × 45 × 78 = `193050`.
