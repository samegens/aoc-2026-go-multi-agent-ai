# Day 1 tests

## Part 1

### TestSolvePart1

Calls `SolvePart1(ctx context.Context, input string) (string, error)` with `t.Context()`.
Errors are matched with `errors.Is`.

| case | input | expected | covers |
| --- | --- | --- | --- |
| example | `example` | `"186276"` | acceptance criterion |
| trailing newline absent | `"2\n2\n2\n3\n3\n5"` | `"30"` | input format, product of top three |
| trailing newline present | `"2\n2\n2\n3\n3\n5\n"` | `"30"` | trailing newline may be present |
| tie among top three | `"2\n2\n3\n3\n5\n7\n7\n7"` | `"42"` | ties in the top three are fine |
| non-numeric line | `"1\nabc\n2"` | `aocerr.ErrInvalidInput` | rule 1, malformed input |
| empty input | `""` | `aocerr.ErrInvalidInput` | fewer than three distinct IDs |
| two distinct IDs | `"1\n1\n2"` | `aocerr.ErrInvalidInput` | fewer than three distinct IDs |
| tie for third place | `"2\n2\n3\n3\n5\n7"` | `aocerr.ErrInvalidInput` | tie for place 3 is ambiguous |

Input `example`:

```text
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
```

## New errors

None.
