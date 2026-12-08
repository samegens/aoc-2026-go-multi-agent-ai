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
	lines, err := parseLines(input)
	if err != nil {
		return "", err
	}

	total, err := sumRequiredInstructions(ctx, toBarcodes(lines))
	if err != nil {
		return "", err
	}

	return strconv.Itoa(total), nil
}

// SolvePart2 returns the required instructions to reprint the giant barcode in the document.
func SolvePart2(ctx context.Context, input string) (string, error) {
	document, err := parseLines(input)
	if err != nil {
		return "", err
	}

	required, err := joinGiantBarcode(document).requiredInstructions(ctx)
	if err != nil {
		return "", fmt.Errorf("giant barcode: %w", err)
	}

	return strconv.Itoa(required), nil
}

// parseLines returns the lines of the input, each a non-empty run of colors and illegibles.
func parseLines(input string) ([]string, error) {
	var lines []string
	for line := range strings.SplitSeq(strings.TrimSuffix(input, "\n"), "\n") {
		err := checkLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", len(lines)+1, err)
		}
		lines = append(lines, line)
	}

	return lines, nil
}

func checkLine(line string) error {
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

// toBarcodes reads each line of the list as one barcode.
func toBarcodes(list []string) []barcode {
	barcodes := make([]barcode, 0, len(list))
	for _, line := range list {
		barcodes = append(barcodes, barcode(line))
	}

	return barcodes
}

// joinGiantBarcode joins the lines of the document in order, as its newlines are random.
func joinGiantBarcode(document []string) barcode {
	return barcode(strings.Join(document, ""))
}

func sumRequiredInstructions(ctx context.Context, barcodes []barcode) (int, error) {
	total := 0
	for i, b := range barcodes {
		required, err := b.requiredInstructions(ctx)
		if err != nil {
			return 0, fmt.Errorf("barcode %d: %w", i+1, err)
		}
		total += required
	}

	return total, nil
}

// requiredInstructions returns the fewest instructions whose printed output matches the barcode.
func (b barcode) requiredInstructions(ctx context.Context) (int, error) {
	for count := 1; count < len(b); count++ {
		err := ctx.Err()
		if err != nil {
			return 0, fmt.Errorf("instruction count %d: %w", count, err)
		}
		if b.isPrintedBy(count) {
			return count, nil
		}
	}

	return len(b), nil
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
