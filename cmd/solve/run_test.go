package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ctxKey struct{}

var errSolver = errors.New("solver failed")

const (
	inputPath = "in.txt"
	bothParts = "Part 1: 1234\nPart 2: 5678\n"
)

func stubSolver(answer string) solverFunc {
	return func(context.Context, string) (string, error) {
		return answer, nil
	}
}

func failingSolver() solverFunc {
	return func(context.Context, string) (string, error) {
		return "", errSolver
	}
}

func fakeReadFile() func(string) ([]byte, error) {
	return func(string) ([]byte, error) {
		return []byte("input"), nil
	}
}

func TestAppRun(t *testing.T) {
	t.Parallel()

	missingFile := func(name string) ([]byte, error) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	okDays := map[int]day{7: {part1: stubSolver("1234"), part2: stubSolver("5678")}}

	tests := []struct {
		name       string
		days       map[int]day
		readFile   func(string) ([]byte, error)
		args       []string
		wantStdout string
		wantErr    error
		wantErrMsg string
	}{
		{
			name:       "prints both parts",
			days:       okDays,
			readFile:   fakeReadFile(),
			args:       []string{"7", inputPath},
			wantStdout: bothParts,
		},
		{
			name:       "accepts zero padded day",
			days:       okDays,
			readFile:   fakeReadFile(),
			args:       []string{"07", inputPath},
			wantStdout: bothParts,
		},
		{
			name:       "accepts day prefix",
			days:       okDays,
			readFile:   fakeReadFile(),
			args:       []string{"day07", inputPath},
			wantStdout: bothParts,
		},
		{
			name:     "unknown day",
			days:     okDays,
			readFile: fakeReadFile(),
			args:     []string{"08", inputPath},
			wantErr:  errUnknownDay,
		},
		{
			name:     "day is not a number",
			days:     okDays,
			readFile: fakeReadFile(),
			args:     []string{"dayx", inputPath},
			wantErr:  errUsage,
		},
		{
			name:     "negative day",
			days:     okDays,
			readFile: fakeReadFile(),
			args:     []string{"-7", inputPath},
			wantErr:  errUsage,
		},
		{
			name:     "explicit plus sign day",
			days:     okDays,
			readFile: fakeReadFile(),
			args:     []string{"+7", inputPath},
			wantErr:  errUsage,
		},
		{
			name:       "missing file",
			days:       okDays,
			readFile:   missingFile,
			args:       []string{"07", "missing.txt"},
			wantErr:    fs.ErrNotExist,
			wantErrMsg: "missing.txt",
		},
		{
			name:     "no arguments",
			days:     okDays,
			readFile: fakeReadFile(),
			args:     nil,
			wantErr:  errUsage,
		},
		{
			name:     "too few arguments",
			days:     okDays,
			readFile: fakeReadFile(),
			args:     []string{"07"},
			wantErr:  errUsage,
		},
		{
			name:     "too many arguments",
			days:     okDays,
			readFile: fakeReadFile(),
			args:     []string{"07", inputPath, "extra"},
			wantErr:  errUsage,
		},
		{
			name: "part 1 error stops before part 2",
			days: map[int]day{
				7: {part1: failingSolver(), part2: stubSolver("5678")},
			},
			readFile: fakeReadFile(),
			args:     []string{"07", inputPath},
			wantErr:  errSolver,
		},
		{
			name: "part 2 error keeps part 1 output",
			days: map[int]day{
				7: {part1: stubSolver("1234"), part2: failingSolver()},
			},
			readFile:   fakeReadFile(),
			args:       []string{"07", inputPath},
			wantStdout: "Part 1: 1234\n",
			wantErr:    errSolver,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			a := app{days: tt.days, readFile: tt.readFile}
			var stdout bytes.Buffer

			// Act
			err := a.run(t.Context(), tt.args, &stdout)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("run() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErrMsg != "" && !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Errorf("run() error = %q, want it to contain %q", err, tt.wantErrMsg)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
		})
	}
}

func TestAppRunPassesInputAndPathToSolvers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		content  string
		wantPath string
	}{
		{name: "file content and path", content: "line1\nline2\n", wantPath: inputPath},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			var gotPath string
			var gotInput1, gotInput2 string
			readFile := func(name string) ([]byte, error) {
				gotPath = name
				return []byte(tt.content), nil
			}
			a := app{
				days: map[int]day{1: {
					part1: func(_ context.Context, in string) (string, error) {
						gotInput1 = in
						return "a", nil
					},
					part2: func(_ context.Context, in string) (string, error) {
						gotInput2 = in
						return "b", nil
					},
				}},
				readFile: readFile,
			}

			// Act
			err := a.run(t.Context(), []string{"01", tt.wantPath}, &bytes.Buffer{})
			// Assert
			if err != nil {
				t.Fatalf("run() error = %v", err)
			}
			if gotPath != tt.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tt.wantPath)
			}
			if gotInput1 != tt.content || gotInput2 != tt.content {
				t.Errorf("inputs = %q, %q, want %q", gotInput1, gotInput2, tt.content)
			}
		})
	}
}

func TestAppRunPassesContextToSolvers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
	}{
		{name: "both solvers get the caller context", value: "marker"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			var got []any
			record := func(ctx context.Context, _ string) (string, error) {
				got = append(got, ctx.Value(ctxKey{}))
				return "x", nil
			}
			a := app{
				days:     map[int]day{1: {part1: record, part2: record}},
				readFile: fakeReadFile(),
			}
			ctx := context.WithValue(t.Context(), ctxKey{}, tt.value)

			// Act
			err := a.run(ctx, []string{"01", inputPath}, &bytes.Buffer{})
			// Assert
			if err != nil {
				t.Fatalf("run() error = %v", err)
			}
			if len(got) != 2 || got[0] != tt.value || got[1] != tt.value {
				t.Errorf("solver contexts = %v, want both %q", got, tt.value)
			}
		})
	}
}

func TestAppRunReadsRealFile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
	}{
		{name: "file from temp dir", content: "real content\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			path := filepath.Join(t.TempDir(), "input.txt")
			writeErr := os.WriteFile(path, []byte(tt.content), 0o600)
			if writeErr != nil {
				t.Fatalf("write file: %v", writeErr)
			}
			var gotInput string
			solver := func(_ context.Context, in string) (string, error) {
				gotInput = in
				return "ok", nil
			}
			a := app{
				days:     map[int]day{1: {part1: solver, part2: solver}},
				readFile: os.ReadFile,
			}

			// Act
			err := a.run(t.Context(), []string{"01", path}, &bytes.Buffer{})
			// Assert
			if err != nil {
				t.Fatalf("run() error = %v", err)
			}
			if gotInput != tt.content {
				t.Errorf("input = %q, want %q", gotInput, tt.content)
			}
		})
	}
}
