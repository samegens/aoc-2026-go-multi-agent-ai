package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

const shortTimeout = 20 * time.Millisecond

type solverCall struct {
	deadline    time.Time
	hasDeadline bool
	at          time.Time
}

type recorder struct {
	calls []solverCall
}

func (r *recorder) solve(ctx context.Context, _ string) (string, error) {
	deadline, ok := ctx.Deadline()
	r.calls = append(r.calls, solverCall{deadline: deadline, hasDeadline: ok, at: time.Now()})
	return "ok", nil
}

func TestAppRunGivesEachPartDeadline(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		partTimeout   time.Duration
		part1, part2  func(*recorder) solverFunc
		wantCalls     int
		wantRemaining time.Duration
		wantAtMost    time.Duration
	}{
		{
			name:          "part 1 has a deadline",
			part1:         recorded,
			part2:         answered("b"),
			wantCalls:     1,
			wantRemaining: 9 * time.Second,
			wantAtMost:    10 * time.Second,
		},
		{
			name:          "part 2 has a deadline",
			part1:         answered("a"),
			part2:         recorded,
			wantCalls:     1,
			wantRemaining: 9 * time.Second,
			wantAtMost:    10 * time.Second,
		},
		{
			name:          "part 2 deadline is fresh",
			part1:         recorded,
			part2:         recorded,
			wantCalls:     2,
			wantRemaining: 9 * time.Second,
			wantAtMost:    10 * time.Second,
		},
		{
			name:          "custom timeout is used",
			partTimeout:   2 * time.Hour,
			part1:         recorded,
			part2:         answered("b"),
			wantCalls:     1,
			wantRemaining: 2*time.Hour - time.Minute,
			wantAtMost:    2 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			rec := &recorder{}
			a := app{
				days:        map[int]day{7: {part1: tt.part1(rec), part2: tt.part2(rec)}},
				readFile:    fakeReadFile(),
				partTimeout: tt.partTimeout,
			}

			// Act
			err := a.run(t.Context(), []string{"07", inputPath}, &bytes.Buffer{})
			// Assert
			if err != nil {
				t.Fatalf("run() error = %v", err)
			}
			if len(rec.calls) != tt.wantCalls {
				t.Fatalf("recorded calls = %d, want %d", len(rec.calls), tt.wantCalls)
			}
			for i, c := range rec.calls {
				assertRemaining(t, i, c, tt.wantRemaining, tt.wantAtMost)
			}
			for i := 1; i < len(rec.calls); i++ {
				if !rec.calls[i].deadline.After(rec.calls[i-1].deadline) {
					t.Errorf("call %d deadline %v is not after call %d deadline %v",
						i, rec.calls[i].deadline, i-1, rec.calls[i-1].deadline)
				}
			}
		})
	}
}

func recorded(r *recorder) solverFunc {
	return r.solve
}

func answered(answer string) func(*recorder) solverFunc {
	return func(*recorder) solverFunc {
		return stubSolver(answer)
	}
}

func assertRemaining(t *testing.T, i int, c solverCall, moreThan, atMost time.Duration) {
	t.Helper()
	if !c.hasDeadline {
		t.Errorf("call %d has no deadline", i)
		return
	}
	remaining := c.deadline.Sub(c.at)
	if remaining <= moreThan || remaining > atMost {
		t.Errorf("call %d remaining = %v, want more than %v and at most %v",
			i, remaining, moreThan, atMost)
	}
}

func blocker(ctx context.Context, _ string) (string, error) {
	<-ctx.Done()
	return "", fmt.Errorf("block: %w", ctx.Err())
}

func TestAppRunStopsSlowSolver(t *testing.T) {
	t.Parallel()

	spy := &recorder{}
	tests := []struct {
		name         string
		part1, part2 solverFunc
		spy          *recorder
		wantErr      error
		wantErrMsg   string
		wantStdout   string
	}{
		{
			name:       "part 1 exceeds deadline",
			part1:      blocker,
			part2:      stubSolver("b"),
			wantErr:    context.DeadlineExceeded,
			wantErrMsg: "part 1",
		},
		{
			name:       "part 2 exceeds deadline",
			part1:      stubSolver("a"),
			part2:      blocker,
			wantErr:    context.DeadlineExceeded,
			wantErrMsg: "part 2",
			wantStdout: "Part 1: a\n",
		},
		{
			name:    "part 2 is not started after part 1 timeout",
			part1:   blocker,
			part2:   spy.solve,
			spy:     spy,
			wantErr: context.DeadlineExceeded,
		},
		{
			name:       "fast solvers are unaffected",
			part1:      stubSolver("a"),
			part2:      stubSolver("b"),
			wantStdout: "Part 1: a\nPart 2: b\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			a := app{
				days:        map[int]day{7: {part1: tt.part1, part2: tt.part2}},
				readFile:    fakeReadFile(),
				partTimeout: shortTimeout,
			}
			var stdout bytes.Buffer

			// Act
			err := a.run(t.Context(), []string{"07", inputPath}, &stdout)

			// Assert
			assertErr(t, err, tt.wantErr, tt.wantErrMsg)
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			if tt.spy != nil && len(tt.spy.calls) != 0 {
				t.Errorf("spy calls = %d, want 0", len(tt.spy.calls))
			}
		})
	}
}

func assertErr(t *testing.T, err, want error, wantMsg string) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("run() error = %v, want %v", err, want)
	}
	if wantMsg != "" && !strings.Contains(err.Error(), wantMsg) {
		t.Errorf("run() error = %q, want it to contain %q", err, wantMsg)
	}
}

func TestAppRunKeepsCallerCancellation(t *testing.T) {
	t.Parallel()

	const maxElapsed = 5 * time.Second

	tests := []struct {
		name       string
		parent     func(t *testing.T) context.Context
		wantErr    error
		notWantErr error
		wantErrMsg string
	}{
		{
			name:       "caller cancels",
			parent:     cancelledContext,
			wantErr:    context.Canceled,
			notWantErr: context.DeadlineExceeded,
			wantErrMsg: "part 1",
		},
		{
			name:    "caller deadline is earlier",
			parent:  shortDeadlineContext,
			wantErr: context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			a := app{
				days:     map[int]day{7: {part1: blocker, part2: stubSolver("b")}},
				readFile: fakeReadFile(),
			}
			var stdout bytes.Buffer
			start := time.Now()

			// Act
			err := a.run(tt.parent(t), []string{"07", inputPath}, &stdout)

			// Assert
			assertErr(t, err, tt.wantErr, tt.wantErrMsg)
			if tt.notWantErr != nil && errors.Is(err, tt.notWantErr) {
				t.Errorf("run() error = %v, want it not to be %v", err, tt.notWantErr)
			}
			if elapsed := time.Since(start); elapsed > maxElapsed {
				t.Errorf("run() took %v, want at most %v", elapsed, maxElapsed)
			}
			if got := stdout.String(); got != "" {
				t.Errorf("stdout = %q, want empty", got)
			}
		})
	}
}

func cancelledContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func shortDeadlineContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), shortTimeout)
	t.Cleanup(cancel)
	return ctx
}
