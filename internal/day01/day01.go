// Package day01 solves Advent of Code 2026 day 1.
package day01

import (
	"aoc2026/internal/aocerr"
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const topCount = 3

type idCount struct {
	id, count int
}

// SolvePart1 returns the product of the three IDs that occur most often.
func SolvePart1(_ context.Context, input string) (string, error) {
	return multiplyTopIDs(input, mostFirst)
}

// SolvePart2 returns the product of the three IDs that occur least often.
func SolvePart2(_ context.Context, input string) (string, error) {
	return multiplyTopIDs(input, leastFirst)
}

func multiplyTopIDs(input string, order func(a, b idCount) int) (string, error) {
	ids, err := parseIDs(input)
	if err != nil {
		return "", err
	}

	top, err := selectTop(rankByCount(countIDs(ids), order), topCount)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(multiplyIDs(top)), nil
}

func mostFirst(a, b idCount) int {
	return cmp.Compare(b.count, a.count)
}

func leastFirst(a, b idCount) int {
	return cmp.Compare(a.count, b.count)
}

func parseIDs(input string) ([]int, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	ids := make([]int, 0, len(lines))
	for i, line := range lines {
		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, aocerr.ErrInvalidInput)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func countIDs(ids []int) map[int]int {
	counts := make(map[int]int)
	for _, id := range ids {
		counts[id]++
	}

	return counts
}

func rankByCount(counts map[int]int, order func(a, b idCount) int) []idCount {
	ranked := make([]idCount, 0, len(counts))
	for id, count := range counts {
		ranked = append(ranked, idCount{id: id, count: count})
	}
	slices.SortFunc(ranked, order)

	return ranked
}

func selectTop(ranked []idCount, n int) ([]idCount, error) {
	if len(ranked) < n {
		return nil, fmt.Errorf("need %d distinct IDs, got %d: %w",
			n, len(ranked), aocerr.ErrInvalidInput)
	}
	if isTiedAtCutoff(ranked, n) {
		return nil, fmt.Errorf("tie for place %d at count %d: %w",
			n, ranked[n-1].count, aocerr.ErrInvalidInput)
	}

	return ranked[:n], nil
}

func isTiedAtCutoff(ranked []idCount, n int) bool {
	return len(ranked) > n && ranked[n-1].count == ranked[n].count
}

func multiplyIDs(top []idCount) int {
	product := 1
	for _, entry := range top {
		product *= entry.id
	}

	return product
}
