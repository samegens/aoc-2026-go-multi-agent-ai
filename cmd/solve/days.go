package main

import (
	"aoc2026/internal/day01"
	"context"
)

type solverFunc func(ctx context.Context, input string) (string, error)

type day struct {
	part1, part2 solverFunc
}

func days() map[int]day {
	return map[int]day{
		1: {day01.SolvePart1, day01.SolvePart2},
	}
}
