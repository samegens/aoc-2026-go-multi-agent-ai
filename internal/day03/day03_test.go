package day03_test

import (
	"aoc2026/internal/aocerr"
	"aoc2026/internal/day03"
	"errors"
	"strings"
	"testing"
)

const corners = `
#...#
.....
.....
.....
#...#`

const inner = `
.#..#
.....
.....
.#..#
.....`

const small = `
.....
.....
.##..
.##..
.....`

const tilted = `
#.###
.##.#
##.##
.#.#.
.##.#`

const twoSquares = `
#..#
.##.
.##.
#..#`

const nested = `
#...#
.....
..#.#
.....
#.#.#`

const bigMap = `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`

const overlap = `
.##..
.##.#
.....
#.##.
..##.`

const grid3 = `
#.#.#
.....
#.#.#
.....
#.#.#`

const full = `
#####
#####
#####
#####
#####`

const invalidChar = `
#.x#
....`

const ragged = `
#..#
...`

func TestSolvePart1(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "single large square", input: corners, want: "1"},
		{name: "square not at the map edge", input: inner, want: "1"},
		{name: "size 1 square", input: small, want: "1"},
		{name: "tilted square ignored", input: tilted, want: "1"},
		{name: "two squares share corners", input: twoSquares, want: "2"},
		{name: "nested squares of different size", input: nested, want: "2"},
		{name: "squares larger than 1 on a big map", input: bigMap, want: "2"},
		{name: "overlapping squares", input: overlap, want: "2"},
		{name: "four small and one large", input: grid3, want: "5"},
		{name: "all trees", input: full, want: "30"},
		{name: "trailing newline allowed", input: corners + "\n", want: "1"},
		{name: "unknown character", input: invalidChar, wantErr: aocerr.ErrInvalidInput},
		{name: "lines of unequal length", input: ragged, wantErr: aocerr.ErrInvalidInput},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := t.Context()
			input := strings.TrimPrefix(tc.input, "\n")

			// Act
			got, err := day03.SolvePart1(ctx, input)

			// Assert
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SolvePart1() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("SolvePart1() = %q, want %q", got, tc.want)
			}
		})
	}
}

const p2Aligned = `
#...#
.....
.....
.....
#...#`

const p2Tilted = `
.#...
....#
.....
#....
...#.`

const p2Diamond = `
..#..
.....
#...#
.....
..#..`

const p2Skewed = `
....#..
.......
#......
.......
......#
.......
..#....`

const p2Grid = `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

const p2Nested = `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

const p2Part1Tilted = `
#.###
.##.#
##.##
.#.#.
.##.#`

const p2Full = `
#######
#######
#######
#######
#######
#######
#######`

const p2InvalidChar = `
#.x#
....`

const p2Ragged = `
#..#
...`

func TestSolvePart2(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "grid-aligned square still counts", input: p2Aligned, want: "1"},
		{name: "tilted square", input: p2Tilted, want: "1"},
		{name: "diamond square", input: p2Diamond, want: "1"},
		{name: "square with offsets (2, 4)", input: p2Skewed, want: "1"},
		{name: "same square counts once", input: p2Aligned, want: "1"},
		{name: "grid with aligned squares", input: p2Grid, want: "6"},
		{name: "tilted squares nest", input: p2Nested, want: "6"},
		{name: "part 1 map with tilted squares", input: p2Part1Tilted, want: "5"},
		{name: "all trees", input: p2Full, want: "196"},
		{name: "trailing newline allowed", input: p2Aligned + "\n", want: "1"},
		{name: "unknown character", input: p2InvalidChar, wantErr: aocerr.ErrInvalidInput},
		{name: "lines of unequal length", input: p2Ragged, wantErr: aocerr.ErrInvalidInput},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := t.Context()
			input := strings.TrimPrefix(tc.input, "\n")

			// Act
			got, err := day03.SolvePart2(ctx, input)

			// Assert
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SolvePart2() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("SolvePart2() = %q, want %q", got, tc.want)
			}
		})
	}
}
