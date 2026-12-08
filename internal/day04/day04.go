// Package day04 solves Advent of Code 2026 day 4.
package day04

import (
	"aoc2026/internal/aocerr"
	"context"
	"fmt"
	"strconv"
	"strings"
)

const (
	illegible = '?'
	colors    = "roygbv"
)

// barcode is one line of the list: a color letter, or illegible, per position.
type barcode string

// SolvePart1 returns the total number of required instructions to reprint every barcode.
func SolvePart1(ctx context.Context, input string) (string, error) {
	list, err := parseList(input)
	if err != nil {
		return "", err
	}

	total, err := sumRequiredInstructions(ctx, list)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(total), nil
}

// SolvePart2 returns the part 2 answer for the puzzle input.
func SolvePart2(_ context.Context, _ string) (string, error) {
	return "", aocerr.ErrNotImplemented
}

func parseList(input string) ([]barcode, error) {
	var list []barcode
	for line := range strings.SplitSeq(strings.TrimSuffix(input, "\n"), "\n") {
		err := checkBarcode(line)
		if err != nil {
			return nil, fmt.Errorf("barcode %d: %w", len(list)+1, err)
		}
		list = append(list, barcode(line))
	}

	return list, nil
}

func checkBarcode(line string) error {
	if line == "" {
		return fmt.Errorf("empty: %w", aocerr.ErrInvalidInput)
	}
	if strings.ContainsFunc(line, isUnknownCharacter) {
		return fmt.Errorf("unknown character in %q: %w", line, aocerr.ErrInvalidInput)
	}

	return nil
}

func isUnknownCharacter(r rune) bool {
	return r != illegible && !strings.ContainsRune(colors, r)
}

func sumRequiredInstructions(ctx context.Context, list []barcode) (int, error) {
	total := 0
	for i, b := range list {
		err := ctx.Err()
		if err != nil {
			return 0, fmt.Errorf("barcode %d: %w", i+1, err)
		}
		total += b.requiredInstructions()
	}

	return total, nil
}

// requiredInstructions returns the fewest instructions whose printed output matches the barcode.
func (b barcode) requiredInstructions() int {
	for count := 1; count < len(b); count++ {
		if b.isPrintedBy(count) {
			return count
		}
	}

	return len(b)
}

// isPrintedBy reports whether some instructions of the given count print a match: each
// instruction must print the same known color at every position it reaches.
func (b barcode) isPrintedBy(count int) bool {
	instructions := make(map[int]byte)
	for position, color := range []byte(b) {
		if color == illegible {
			continue
		}
		number := instructionNumber(position, count)
		if instruction, chosen := instructions[number]; chosen && instruction != color {
			return false
		}
		instructions[number] = color
	}

	return true
}

// instructionNumber returns which of count instructions prints the position, as the printer
// repeats the instructions from the start.
func instructionNumber(position, count int) int {
	return position % count
}
