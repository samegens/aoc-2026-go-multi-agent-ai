package day04_test

import (
	"aoc2026/internal/aocerr"
	"aoc2026/internal/day04"
	"errors"
	"strings"
	"testing"
)

const example = `
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

// blankLine is joined from its rows: as one raw literal, dupword reads the two rows as a
// repeated word.
const blankLine = "rgb\n" +
	"\n" +
	"rgb"

const giantExample = `
rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`

// spanLines is a document whose giant barcode is rgbrgb. It is joined from its rows: as one raw
// literal, dupword reads the two rows as a repeated word.
const spanLines = "rgb\n" +
	"rgb"

func TestSolvePart1(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "all illegible", input: "???", want: "1"},
		{name: "mostly illegible", input: "??b?????", want: "1"},
		{name: "partial last repetition", input: "rgbrgbrgbr", want: "3"},
		{name: "illegible fills a gap", input: "?rv", want: "2"},
		{name: "sparse known colors", input: "??bg?v??", want: "4"},
		{name: "conflicting colors", input: "o??v???y", want: "5"},
		{name: "example list", input: example, want: "16"},
		{name: "example with final newline", input: example + "\n", want: "16"},
		{name: "unknown character", input: "rgx", wantErr: aocerr.ErrInvalidInput},
		{name: "upper case color", input: "RGB", wantErr: aocerr.ErrInvalidInput},
		{name: "empty line between barcodes", input: blankLine, wantErr: aocerr.ErrInvalidInput},
		{name: "space inside barcode", input: "rg b", wantErr: aocerr.ErrInvalidInput},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := t.Context()
			input := strings.TrimPrefix(tc.input, "\n")

			// Act
			got, err := day04.SolvePart1(ctx, input)

			// Assert
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SolvePart1() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("SolvePart1() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolvePart2(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "all illegible", input: "???", want: "1"},
		{name: "single line", input: "rgbrgbrgbr", want: "3"},
		{name: "repetition spans lines", input: spanLines, want: "3"},
		{name: "example document", input: giantExample, want: "16"},
		{name: "example with final newline", input: giantExample + "\n", want: "16"},
		{name: "unknown character", input: "rgx", wantErr: aocerr.ErrInvalidInput},
		{name: "upper case color", input: "RGB", wantErr: aocerr.ErrInvalidInput},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := t.Context()
			input := strings.TrimPrefix(tc.input, "\n")

			// Act
			got, err := day04.SolvePart2(ctx, input)

			// Assert
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SolvePart2() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("SolvePart2() = %q, want %q", got, tc.want)
			}
		})
	}
}
