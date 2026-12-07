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
