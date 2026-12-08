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

## Part 2

### TestSolvePart2

Calls `day03.SolvePart2(ctx, input)`. Expected is the answer string, or an error matched with
`errors.Is`.

| case | input | expected | covers |
| --- | --- | --- | --- |
| grid-aligned square still counts | `p2Aligned` | `1` | example 1, edge case |
| tilted square | `p2Tilted` | `1` | example 2, rules 1-2 |
| diamond square | `p2Diamond` | `1` | example 3, rule 1 |
| square with offsets (2, 4) | `p2Skewed` | `1` | example 4, any side offsets |
| same square counts once | `p2Aligned` | `1` | rule 4 |
| grid with aligned squares | `p2Grid` | `6` | example 5, rule 5 |
| tilted squares nest | `p2Nested` | `6` | example 6, rule 5 |
| part 1 map with tilted squares | `p2Part1Tilted` | `5` | example 7, edge case |
| all trees | `p2Full` | `196` | example 8, rule 6 |
| trailing newline allowed | `p2Aligned` plus `\n` | `1` | input format |
| unknown character | `p2InvalidChar` | `aocerr.ErrInvalidInput` | input format |
| lines of unequal length | `p2Ragged` | `aocerr.ErrInvalidInput` | input format |

#### p2Aligned

```text
#...#
.....
.....
.....
#...#
```

#### p2Tilted

```text
.#...
....#
.....
#....
...#.
```

#### p2Diamond

```text
..#..
.....
#...#
.....
..#..
```

#### p2Skewed

```text
....#..
.......
#......
.......
......#
.......
..#....
```

#### p2Grid

```text
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
```

#### p2Nested

```text
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
```

#### p2Part1Tilted

```text
#.###
.##.#
##.##
.#.#.
.##.#
```

#### p2Full

```text
#######
#######
#######
#######
#######
#######
#######
```

#### p2InvalidChar

```text
#.x#
....
```

#### p2Ragged

```text
#..#
...
```
