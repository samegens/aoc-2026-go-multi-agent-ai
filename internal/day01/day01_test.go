package day01_test

import (
	"aoc2026/internal/aocerr"
	"aoc2026/internal/day01"
	"context"
	"errors"
	"testing"
)

const example = "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"

type solveCase struct {
	name    string
	input   string
	want    string
	wantErr error
}

type solver func(ctx context.Context, input string) (string, error)

func TestSolvePart1(t *testing.T) {
	t.Parallel()

	runSolveCases(t, day01.SolvePart1, []solveCase{
		{name: "example", input: example, want: "186276"},
		{name: "trailing newline absent", input: "2\n2\n2\n3\n3\n5", want: "30"},
		{name: "trailing newline present", input: "2\n2\n2\n3\n3\n5\n", want: "30"},
		{name: "tie among top three", input: "2\n2\n3\n3\n5\n7\n7\n7", want: "42"},
		{name: "non-numeric line", input: "1\nabc\n2", wantErr: aocerr.ErrInvalidInput},
		{name: "empty input", input: "", wantErr: aocerr.ErrInvalidInput},
		{name: "two distinct IDs", input: "1\n1\n2", wantErr: aocerr.ErrInvalidInput},
		{name: "tie for third place", input: "2\n2\n3\n3\n5\n7", wantErr: aocerr.ErrInvalidInput},
	})
}

func TestSolvePart2(t *testing.T) {
	t.Parallel()

	runSolveCases(t, day01.SolvePart2, []solveCase{
		{name: "example", input: example, want: "193050"},
		{name: "least common, not most", input: "2\n2\n2\n2\n3\n3\n3\n5\n5\n7", want: "105"},
		{name: "trailing newline present", input: "2\n2\n2\n2\n3\n3\n3\n5\n5\n7\n", want: "105"},
		{name: "tie among least three", input: "2\n3\n5\n5\n7\n7\n7", want: "30"},
		{name: "non-numeric line", input: "1\nabc\n2", wantErr: aocerr.ErrInvalidInput},
		{name: "empty input", input: "", wantErr: aocerr.ErrInvalidInput},
		{name: "two distinct IDs", input: "1\n1\n2", wantErr: aocerr.ErrInvalidInput},
		{
			name:    "tie for third-least place",
			input:   "2\n3\n3\n5\n5\n5\n7\n7\n7",
			wantErr: aocerr.ErrInvalidInput,
		},
	})
}

func runSolveCases(t *testing.T, solve solver, cases []solveCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := t.Context()

			// Act
			got, err := solve(ctx, tc.input)

			// Assert
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("solve() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("solve() = %q, want %q", got, tc.want)
			}
		})
	}
}
