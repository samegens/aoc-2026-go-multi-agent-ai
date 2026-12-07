// Package day02 solves Advent of Code 2026 day 2.
package day02

import (
	"aoc2026/internal/aocerr"
	"context"
	"fmt"
	"strconv"
	"strings"
)

// pattern holds the waypoint colors in the order they repeat, one letter per color.
const pattern = "roygbv"

// color is a waypoint color: its position in the pattern, red first.
type color int

const red color = 0

// program is the robot's instructions, in order: each the color of the next waypoint to go to.
type program []color

// SolvePart1 returns the total distance the robot travels following the program.
func SolvePart1(ctx context.Context, input string) (string, error) {
	instructions, err := parseProgram(input)
	if err != nil {
		return "", err
	}

	total, err := travel(ctx, instructions)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(total), nil
}

// SolvePart2 returns the part 2 answer for the puzzle input.
func SolvePart2(_ context.Context, _ string) (string, error) {
	return "", aocerr.ErrNotImplemented
}

func parseProgram(input string) (program, error) {
	letters := strings.TrimSuffix(input, "\n")
	var instructions program
	for i := range len(letters) {
		instruction, err := parseColor(letters[i])
		if err != nil {
			return nil, fmt.Errorf("position %d: %w", i+1, err)
		}
		instructions = append(instructions, instruction)
	}

	return instructions, nil
}

func parseColor(letter byte) (color, error) {
	index := strings.IndexByte(pattern, letter)
	if index < 0 {
		return 0, fmt.Errorf("unknown color %q: %w", letter, aocerr.ErrInvalidInput)
	}

	return color(index), nil
}

// travel returns the total distance of the program, starting at a red waypoint.
func travel(ctx context.Context, instructions program) (int, error) {
	current := red
	total := 0
	for i, instruction := range instructions {
		err := ctx.Err()
		if err != nil {
			return 0, fmt.Errorf("instruction %d: %w", i+1, err)
		}
		total += current.distanceTo(instruction)
		current = instruction
	}

	return total, nil
}

// distanceTo returns the number of waypoints from a waypoint of color c to the very next
// waypoint of color next.
func (c color) distanceTo(next color) int {
	distance := int(next) - int(c)
	if distance <= 0 {
		distance += len(pattern)
	}

	return distance
}
