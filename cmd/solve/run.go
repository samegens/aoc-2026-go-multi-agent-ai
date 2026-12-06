package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var (
	errUsage      = errors.New("invalid arguments")
	errUnknownDay = errors.New("unknown day")
)

type app struct {
	days     map[int]day
	readFile func(name string) ([]byte, error)
}

func (a app) run(ctx context.Context, args []string, stdout io.Writer) error {
	const wantArgs = 2
	if len(args) != wantArgs {
		return fmt.Errorf("got %d arguments: %w", len(args), errUsage)
	}
	d, err := a.findDay(args[0])
	if err != nil {
		return err
	}
	input, err := a.readInput(args[1])
	if err != nil {
		return err
	}
	return solveParts(ctx, d, input, stdout)
}

func (a app) findDay(arg string) (day, error) {
	n, err := parseDay(arg)
	if err != nil {
		return day{}, err
	}
	d, ok := a.days[n]
	if !ok {
		return day{}, fmt.Errorf("day %d: %w", n, errUnknownDay)
	}
	return d, nil
}

func parseDay(arg string) (int, error) {
	const decimal, dayBits = 10, 8
	n, err := strconv.ParseUint(strings.TrimPrefix(arg, "day"), decimal, dayBits)
	if err != nil {
		return 0, fmt.Errorf("day %q: %w", arg, errUsage)
	}
	return int(n), nil
}

func (a app) readInput(path string) (string, error) {
	content, err := a.readFile(path)
	if err != nil {
		return "", fmt.Errorf("read input %s: %w", path, err)
	}
	return string(content), nil
}

func solveParts(ctx context.Context, d day, input string, stdout io.Writer) error {
	for i, solve := range []solverFunc{d.part1, d.part2} {
		part := i + 1
		answer, err := solvePart(ctx, part, solve, input)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "Part %d: %s\n", part, answer)
		if err != nil {
			return fmt.Errorf("write part %d: %w", part, err)
		}
	}
	return nil
}

func solvePart(ctx context.Context, part int, solve solverFunc, input string) (string, error) {
	answer, err := solve(ctx, input)
	if err != nil {
		return "", fmt.Errorf("part %d: %w", part, err)
	}
	return answer, nil
}
