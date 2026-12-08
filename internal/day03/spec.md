# Day 3: Foggy Forest

## Part 1

### Goal

Count the number of times that four trees occur exactly at the four corners of a grid-aligned
square on the map.

### Terms

- **Map** (the puzzle input): "a grid where each position either contains a tree (#) or just
  ground (.)".
- **Position**: one cell of the map, identified by its row and column.
- **Tree**: a position containing `#`.
- **Ground**: a position containing `.`.
- **Square**: four trees that "occur exactly at the four corners of a grid-aligned square".
- **Corner**: one of the four positions at the ends of a square's sides.
- **Grid-aligned**: the square's sides run along the map's rows and columns (not tilted).
- **Size**: the number of positions a square's side spans from one corner to the next; at least 1.

### Input format

Lines of equal length, each character `#` or `.`. A trailing newline is allowed.

### Rules

1. A square is given by a top-left corner at row `r`, column `c` and a size `s` of at least 1.
   Its corners are the positions (`r`, `c`), (`r`, `c+s`), (`r+s`, `c`) and (`r+s`, `c+s`).
2. All four corners must lie on the map and all four must be trees.
3. Only the corners matter: positions between or inside the corners may be trees or ground.
4. Squares may overlap and share trees; each distinct square counts once.
5. The answer is the number of squares the map contains.

### Acceptance criteria

Input:

```text
#...#
.....
.....
.....
#...#
```

Expected answer: `1`

Input:

```text
.#..#
.....
.....
.#..#
.....
```

Expected answer: `1`

Input:

```text
.....
.....
.##..
.##..
.....
```

Expected answer: `1`

Input:

```text
#.###
.##.#
##.##
.#.#.
.##.#
```

Expected answer: `1`

Input:

```text
#..#
.##.
.##.
#..#
```

Expected answer: `2`

Input:

```text
#...#
.....
..#.#
.....
#.#.#
```

Expected answer: `2`

Input:

```text
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
```

Expected answer: `2`

Input:

```text
.##..
.##.#
.....
#.##.
..##.
```

Expected answer: `2`

Input:

```text
#.#.#
.....
#.#.#
.....
#.#.#
```

Expected answer: `5` (four small and one large)

Input:

```text
#####
#####
#####
#####
#####
```

Expected answer: `30`

### Edge cases

- Tilted squares do not count, even when four trees form one (fourth example).
- Squares of different sizes share corners and nest (the last two examples).
- The map is much larger than the examples.

## Part 2

### Part 2 goal

Count squares again, but now "include squares at any rotation": four trees at the four corners
of a square whose sides may be tilted.

### Part 2 terms

Part 1 terms apply, except that a square need not be grid-aligned.

- **Square**: four trees at the four corners of a square "at any rotation".
- **Rotation**: the tilt of a square's sides relative to the map's rows and columns; a
  grid-aligned square is a square with no rotation.
- **Side**: the step from one corner to the next, given as a row offset and a column offset in
  whole positions, not both 0.

### Part 2 input format

Same as part 1.

### Part 2 rules

1. A square is given by one corner at row `r`, column `c` and a side with row offset `dr` and
   column offset `dc`. Its corners are, in order around the square, (`r`, `c`),
   (`r+dr`, `c+dc`), (`r+dr+dc`, `c+dc-dr`) and (`r+dc`, `c-dr`).
2. All four corners must lie on the map and all four must be trees.
3. Only the corners matter: positions between or inside the corners may be trees or ground.
4. A square is identified by its set of four corners: the same four corners reached from another
   starting corner or side are the same square and count once.
5. Squares may overlap and share trees; each distinct square counts once.
6. The answer is the number of squares the map contains, of every rotation.

### Part 2 acceptance criteria

Input:

```text
#...#
.....
.....
.....
#...#
```

Expected answer: `1`

Input:

```text
.#...
....#
.....
#....
...#.
```

Expected answer: `1`

Input:

```text
..#..
.....
#...#
.....
..#..
```

Expected answer: `1`

Input:

```text
....#..
.......
#......
.......
......#
.......
..#....
```

Expected answer: `1`

Input:

```text
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
```

Expected answer: `6` (four small squares, a medium square and a large square)

Input:

```text
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
```

Expected answer: `6` (four small squares, a medium square and a large square)

Input:

```text
#.###
.##.#
##.##
.#.#.
.##.#
```

Expected answer: `5`

Input:

```text
#######
#######
#######
#######
#######
#######
#######
```

Expected answer: `196`

### Part 2 edge cases

- Grid-aligned squares still count (first example).
- The same map as part 1's fourth example gives `5` instead of `1`: tilted squares now count.
- The map is much larger than the examples.
