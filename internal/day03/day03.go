// Package day03 solves Advent of Code 2026 day 3.
package day03

import (
	"aoc2026/internal/aocerr"
	"context"
	"fmt"
	"strconv"
	"strings"
)

const (
	tree   = '#'
	ground = '.'
)

// forestMap is the puzzle map: one string per row, each character a tree or ground.
type forestMap []string

// position is one cell of the map, by row and column from the top-left, starting at 0.
type position struct {
	row, column int
}

// square is a grid-aligned square given by its top-left corner and its size: the number of
// positions its side spans from one corner to the next.
type square struct {
	topLeft position
	size    int
}

// SolvePart1 returns the number of squares the map contains.
func SolvePart1(ctx context.Context, input string) (string, error) {
	forest, err := parseMap(input)
	if err != nil {
		return "", err
	}

	count, err := forest.countSquares(ctx)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

// SolvePart2 is not solved yet.
func SolvePart2(_ context.Context, _ string) (string, error) {
	return "", aocerr.ErrNotImplemented
}

func parseMap(input string) (forestMap, error) {
	rows := strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	for i, row := range rows {
		err := checkRow(row, len(rows[0]))
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, err)
		}
	}

	return forestMap(rows), nil
}

func checkRow(row string, width int) error {
	if len(row) != width {
		return fmt.Errorf("length %d, want %d: %w", len(row), width, aocerr.ErrInvalidInput)
	}
	if strings.ContainsFunc(row, isUnknownCell) {
		return fmt.Errorf("unknown character in %q: %w", row, aocerr.ErrInvalidInput)
	}

	return nil
}

func isUnknownCell(r rune) bool {
	return r != tree && r != ground
}

func (m forestMap) countSquares(ctx context.Context) (int, error) {
	count := 0
	for row := range m.height() {
		err := ctx.Err()
		if err != nil {
			return 0, fmt.Errorf("row %d: %w", row+1, err)
		}
		for column := range m.width() {
			count += m.countSquaresAt(position{row: row, column: column})
		}
	}

	return count, nil
}

// countSquaresAt returns the number of squares with their top-left corner at topLeft.
func (m forestMap) countSquaresAt(topLeft position) int {
	count := 0
	for s := (square{topLeft: topLeft, size: 1}); m.contains(s.bottomRight()); s.size++ {
		if m.hasTreesAt(s.corners()) {
			count++
		}
	}

	return count
}

func (m forestMap) hasTreesAt(positions []position) bool {
	for _, p := range positions {
		if m[p.row][p.column] != tree {
			return false
		}
	}

	return true
}

func (m forestMap) contains(p position) bool {
	return p.row < m.height() && p.column < m.width()
}

func (m forestMap) height() int {
	return len(m)
}

func (m forestMap) width() int {
	return len(m[0])
}

func (s square) corners() []position {
	return []position{
		s.topLeft,
		{row: s.topLeft.row, column: s.topLeft.column + s.size},
		{row: s.topLeft.row + s.size, column: s.topLeft.column},
		s.bottomRight(),
	}
}

func (s square) bottomRight() position {
	return position{row: s.topLeft.row + s.size, column: s.topLeft.column + s.size}
}
