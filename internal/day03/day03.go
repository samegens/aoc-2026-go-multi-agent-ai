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

// side is the step from one corner of a square to the next, in whole positions.
type side struct {
	rows, columns int
}

// square is four corners given by one corner and the side to the next corner; the following
// sides each turn a quarter in the same direction.
type square struct {
	corner position
	side   side
}

// SolvePart1 returns the number of grid-aligned squares the map contains.
func SolvePart1(ctx context.Context, input string) (string, error) {
	return solve(ctx, input, alignedSides)
}

// SolvePart2 returns the number of squares the map contains, of every rotation.
func SolvePart2(ctx context.Context, input string) (string, error) {
	return solve(ctx, input, sidesAtAnyRotation)
}

func solve(ctx context.Context, input string, sidesOf func(forestMap) []side) (string, error) {
	forest, err := parseMap(input)
	if err != nil {
		return "", err
	}

	count, err := forest.countSquares(ctx, sidesOf(forest))
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

// alignedSides returns the first side of every grid-aligned square that fits the map: the top
// side, from the top-left corner to the right.
func alignedSides(m forestMap) []side {
	var sides []side
	for size := 1; size < m.width(); size++ {
		sides = append(sides, side{rows: 0, columns: size})
	}

	return sides
}

// sidesAtAnyRotation returns, for every square that fits the map, the one side among its four
// that points right, or down and right. Starting a square only from that side counts it once.
func sidesAtAnyRotation(m forestMap) []side {
	var sides []side
	for rows := range m.height() {
		for columns := 1; columns < m.width(); columns++ {
			sides = append(sides, side{rows: rows, columns: columns})
		}
	}

	return sides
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

func (m forestMap) countSquares(ctx context.Context, sides []side) (int, error) {
	count := 0
	for row := range m.height() {
		err := ctx.Err()
		if err != nil {
			return 0, fmt.Errorf("row %d: %w", row+1, err)
		}
		for column := range m.width() {
			count += m.countSquaresAt(position{row: row, column: column}, sides)
		}
	}

	return count, nil
}

// countSquaresAt returns the number of squares that start at corner with one of the sides.
func (m forestMap) countSquaresAt(corner position, sides []side) int {
	if !m.hasTreeAt(corner) {
		return 0
	}

	count := 0
	for _, s := range sides {
		if m.hasTreesAt(square{corner: corner, side: s}.corners()) {
			count++
		}
	}

	return count
}

func (m forestMap) hasTreesAt(corners [4]position) bool {
	for _, p := range corners {
		if !m.hasTreeAt(p) {
			return false
		}
	}

	return true
}

func (m forestMap) hasTreeAt(p position) bool {
	return m.contains(p) && m[p.row][p.column] == tree
}

func (m forestMap) contains(p position) bool {
	return p.row >= 0 && p.row < m.height() && p.column >= 0 && p.column < m.width()
}

func (m forestMap) height() int {
	return len(m)
}

func (m forestMap) width() int {
	return len(m[0])
}

// corners returns the square's four corners in order around it.
func (s square) corners() [4]position {
	second := s.corner.step(s.side)
	third := second.step(s.side.quarterTurn())

	return [4]position{s.corner, second, third, s.corner.step(s.side.quarterTurn())}
}

func (p position) step(s side) position {
	return position{row: p.row + s.rows, column: p.column + s.columns}
}

// quarterTurn returns the next side of a square, turned a quarter clockwise on the map (right
// becomes down).
func (s side) quarterTurn() side {
	return side{rows: s.columns, columns: -s.rows}
}
