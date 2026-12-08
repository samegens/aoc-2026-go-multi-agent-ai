package main

import (
	"aoc2026/internal/day01"
	"aoc2026/internal/day02"
	"aoc2026/internal/day03"
	"aoc2026/internal/day04"
	"context"
)

type solverFunc func(ctx context.Context, input string) (string, error)

type day struct {
	part1, part2 solverFunc
}

func days() map[int]day {
	return map[int]day{
		1: {day01.SolvePart1, day01.SolvePart2},
		2: {day02.SolvePart1, day02.SolvePart2},
		3: {day03.SolvePart1, day03.SolvePart2},
		4: {day04.SolvePart1, day04.SolvePart2},
	}
}
