# Day 3 tests

## Part 1

### TestSolvePart1

Calls `day03.SolvePart1(ctx, input)`. Expected is the answer string, or an error matched with
`errors.Is`.

| case | input | expected | covers |
| --- | --- | --- | --- |
| single large square | `corners` | `1` | example 1, rules 1-3 |
| square not at the map edge | `inner` | `1` | example 2 |
| size 1 square | `small` | `1` | example 3, size at least 1 |
| tilted square ignored | `tilted` | `1` | example 4, grid-aligned only |
| two squares share corners | `twoSquares` | `2` | example 5, rule 4 |
| nested squares of different size | `nested` | `2` | example 6, edge case |
| squares larger than 1 on a big map | `bigMap` | `2` | example 7 |
| overlapping squares | `overlap` | `2` | example 8, rule 4 |
| four small and one large | `grid3` | `5` | example 9, sizes nest |
| all trees | `full` | `30` | example 10, rule 5 |
| trailing newline allowed | `corners` plus `\n` | `1` | input format |
| unknown character | `invalidChar` | `aocerr.ErrInvalidInput` | input format |
| lines of unequal length | `ragged` | `aocerr.ErrInvalidInput` | input format |

#### corners

```text
#...#
.....
.....
.....
#...#
```

#### inner

```text
.#..#
.....
.....
.#..#
.....
```

#### small

```text
.....
.....
.##..
.##..
.....
```

#### tilted

```text
#.###
.##.#
##.##
.#.#.
.##.#
```

#### twoSquares

```text
#..#
.##.
.##.
#..#
```

#### nested

```text
#...#
.....
..#.#
.....
#.#.#
```

#### bigMap

```text
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
```

#### overlap

```text
.##..
.##.#
.....
#.##.
..##.
```

#### grid3

```text
#.#.#
.....
#.#.#
.....
#.#.#
```

#### full

```text
#####
#####
#####
#####
#####
```

#### invalidChar

```text
#.x#
....
```

#### ragged

```text
#..#
...
```
