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
