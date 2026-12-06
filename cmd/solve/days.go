package main

import "context"

type solverFunc func(ctx context.Context, input string) (string, error)

type day struct {
	part1, part2 solverFunc
}

func days() map[int]day {
	return map[int]day{}
}
