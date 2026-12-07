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

// instructionsLeft counts, per color, the instructions of the original program not yet used in
// the rearranged program.
type instructionsLeft map[color]int

// program is the robot's instructions, in order: each the color of the next waypoint to go to.
type program []color

// SolvePart1 returns the total distance the robot travels following the program.
func SolvePart1(ctx context.Context, input string) (string, error) {
	instructions, err := parseProgram(input)
	if err != nil {
		return "", err
	}

	return answerTotalDistance(ctx, instructions)
}

// SolvePart2 returns the total distance the robot travels following the program rearranged
// with the Elves' trick.
func SolvePart2(ctx context.Context, input string) (string, error) {
	instructions, err := parseProgram(input)
	if err != nil {
		return "", err
	}

	rearranged, err := rearrange(ctx, instructions)
	if err != nil {
		return "", err
	}

	return answerTotalDistance(ctx, rearranged)
}

func answerTotalDistance(ctx context.Context, instructions program) (string, error) {
	total, err := travel(ctx, instructions)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(total), nil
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

// rearrange returns the program reordered with the Elves' trick, starting at a red waypoint.
func rearrange(ctx context.Context, instructions program) (program, error) {
	left := countInstructions(instructions)
	current := red
	var rearranged program
	for {
		err := ctx.Err()
		if err != nil {
			return nil, fmt.Errorf("rearranging instruction %d: %w", len(rearranged)+1, err)
		}
		next, found := left.furthestFrom(current)
		if !found {
			return rearranged, nil
		}
		left.use(next)
		rearranged = append(rearranged, next)
		current = next
	}
}

func countInstructions(instructions program) instructionsLeft {
	left := instructionsLeft{}
	for _, instruction := range instructions {
		left[instruction]++
	}

	return left
}

// furthestFrom returns the color among the instructions left with the largest distance from a
// waypoint of color current, and false when no instructions are left.
func (left instructionsLeft) furthestFrom(current color) (color, bool) {
	for distance := len(pattern); distance >= 1; distance-- {
		candidate := current.advance(distance)
		if left[candidate] > 0 {
			return candidate, true
		}
	}

	return red, false
}

// use marks one instruction of color instruction as used in the rearranged program.
func (left instructionsLeft) use(instruction color) {
	left[instruction]--
}

// advance returns the color of the waypoint distance waypoints after a waypoint of color c.
func (c color) advance(distance int) color {
	return color((int(c) + distance) % len(pattern))
}
