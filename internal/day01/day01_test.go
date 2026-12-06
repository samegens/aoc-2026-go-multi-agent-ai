package day01_test

import (
	"aoc2026/internal/aocerr"
	"aoc2026/internal/day01"
	"errors"
	"testing"
)

const example = "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"

func TestSolvePart1(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "example", input: example, want: "186276"},
		{name: "trailing newline absent", input: "2\n2\n2\n3\n3\n5", want: "30"},
		{name: "trailing newline present", input: "2\n2\n2\n3\n3\n5\n", want: "30"},
		{name: "tie among top three", input: "2\n2\n3\n3\n5\n7\n7\n7", want: "42"},
		{name: "non-numeric line", input: "1\nabc\n2", wantErr: aocerr.ErrInvalidInput},
		{name: "empty input", input: "", wantErr: aocerr.ErrInvalidInput},
		{name: "two distinct IDs", input: "1\n1\n2", wantErr: aocerr.ErrInvalidInput},
		{name: "tie for third place", input: "2\n2\n3\n3\n5\n7", wantErr: aocerr.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := t.Context()

			// Act
			got, err := day01.SolvePart1(ctx, tt.input)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("SolvePart1() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("SolvePart1() = %q, want %q", got, tt.want)
			}
		})
	}
}
