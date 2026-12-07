# Day 2 tests

## Part 1

### TestSolvePart1

Calls `day02.SolvePart1(ctx, input)`.

| case | input | expected | covers |
| --- | --- | --- | --- |
| next color | `o` | `1` | rule 2, 3: distance 1 |
| current color | `r` | `6` | rule 3, edge case: full 6 |
| full cycle | `roygbv` | `11` | acceptance example 2 |
| spec example | `obbvb` | `16` | acceptance example 1 |
| reverse order | `vbgyor` | `30` | acceptance example 3 |
| same color repeated | `vvvvvv` | `35` | acceptance example 4, edge case: 5 then 6 each |
| trailing newline | `roygbv` plus `\n` | `11` | input format: trailing newline allowed |
| long program | `v` repeated 1000000 times | `5999999` | edge case: much longer program (5 + 6 * 999999) |

### TestSolvePart1InvalidInput

Calls `day02.SolvePart1(ctx, input)`. Expected: `aocerr.ErrInvalidInput`, matched with
`errors.Is`.

| case | input | expected | covers |
| --- | --- | --- | --- |
| unknown letter | `rxg` | `aocerr.ErrInvalidInput` | input format: only `roygbv` |
| upper case letter | `R` | `aocerr.ErrInvalidInput` | input format: lower case only |
| space inside | `r g` | `aocerr.ErrInvalidInput` | input format: single line of letters |
| second line | `r` plus `\n` plus `g` | `aocerr.ErrInvalidInput` | input format: single line |

## Part 2

### TestSolvePart2

Calls `day02.SolvePart2(ctx, input)`.

| case | input | expected | covers |
| --- | --- | --- | --- |
| single instruction | `o` | `1` | rule 2: only one left, distance 1 |
| current color first | `rybryb` | `32` | acceptance example 1, rule 3: `rrbbyy` |
| repeated color | `vrvbvg` | `33` | acceptance example 2: `rvvvbg` |
| mixed counts | `groovyyoyo` | `55` | acceptance example 3 |
| full cycles | `roygbvroygbvroygbv` | `103` | acceptance example 4 |
| trailing newline | `rybryb` plus `\n` | `32` | input format: trailing newline allowed |
| long program | `r` repeated 1000000 times | `6000000` | edge case: much longer program (6 each) |

### TestSolvePart2InvalidInput

Calls `day02.SolvePart2(ctx, input)`. Expected: `aocerr.ErrInvalidInput`, matched with
`errors.Is`.

| case | input | expected | covers |
| --- | --- | --- | --- |
| unknown letter | `rxg` | `aocerr.ErrInvalidInput` | input format: only `roygbv` |
| upper case letter | `R` | `aocerr.ErrInvalidInput` | input format: lower case only |
| space inside | `r g` | `aocerr.ErrInvalidInput` | input format: single line of letters |
| second line | `r` plus `\n` plus `g` | `aocerr.ErrInvalidInput` | input format: single line |

## New errors

None.
