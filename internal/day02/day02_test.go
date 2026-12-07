package day02_test

import (
	"aoc2026/internal/aocerr"
	"aoc2026/internal/day02"
	"errors"
	"strings"
	"testing"
)

func TestSolvePart1(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "next color", input: "o", want: "1"},
		{name: "current color", input: "r", want: "6"},
		{name: "full cycle", input: "roygbv", want: "11"},
		{name: "spec example", input: "obbvb", want: "16"},
		{name: "reverse order", input: "vbgyor", want: "30"},
		{name: "same color repeated", input: "vvvvvv", want: "35"},
		{name: "trailing newline", input: "roygbv\n", want: "11"},
		{name: "long program", input: strings.Repeat("v", 1000000), want: "5999999"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := t.Context()

			// Act
			got, err := day02.SolvePart1(ctx, tc.input)
			// Assert
			if err != nil {
				t.Fatalf("SolvePart1() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("SolvePart1() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolvePart1InvalidInput(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		input string
	}{
		{name: "unknown letter", input: "rxg"},
		{name: "upper case letter", input: "R"},
		{name: "space inside", input: "r g"},
		{name: "second line", input: "r\ng"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := t.Context()

			// Act
			_, err := day02.SolvePart1(ctx, tc.input)

			// Assert
			if !errors.Is(err, aocerr.ErrInvalidInput) {
				t.Errorf("SolvePart1() error = %v, want %v", err, aocerr.ErrInvalidInput)
			}
		})
	}
}
