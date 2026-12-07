# solve CLI tests

This plan covers the per-part deadline. The other CLI cases are listed in
`docs/architecture.md` (Testing strategy) and live in `run_test.go`.

## Part deadline

Tests are in `package main` through `app.run`, with the fake registry, a fake `readFile`, a
`bytes.Buffer` and `t.Context()` as for the other `app.run` tests.

Test seam: the field `app.partTimeout time.Duration`. Its zero value means the 10-second
default from `docs/architecture.md`, so the other tests and `main.go` leave it unset.
Tests that need expiry set a short value (20 ms). No test waits for 10 seconds, and none sleeps:
blocking stubs wait on `<-ctx.Done()`.

Stub solvers used below:

- `recorder`: stores `ctx.Deadline()` and `time.Now()` at the call, then returns `"ok"`.
- `blocker`: waits on `<-ctx.Done()` and returns `ctx.Err()`.
- `answerer`: returns its fixed answer at once.

### TestAppRunGivesEachPartDeadline

Calls `app.run(t.Context(), []string{"07", inputPath}, &stdout)` with `partTimeout` unset.
Checks the context each solver receives.

| case | input | expected | covers |
| --- | --- | --- | --- |
| part 1 has a deadline | `recorder` as part 1, `answerer` as part 2 | deadline set; remaining time at the call is more than 9s and at most 10s | each solver gets a 10-second deadline |
| part 2 has a deadline | `answerer` as part 1, `recorder` as part 2 | deadline set; remaining time at the call is more than 9s and at most 10s | each solver gets a 10-second deadline |
| part 2 deadline is fresh | `recorder` as both parts | part 2 deadline is after part 1 deadline | each part has its own 10 seconds |
| custom timeout is used | `partTimeout` 2h, `recorder` as part 1 | remaining time at the call is more than 1h59m | seam is honoured, so tests can shorten it |

### TestAppRunStopsSlowSolver

Calls `app.run` with `partTimeout` 20 ms and `t.Context()`. Expected errors are matched with
`errors.Is`; the output is `stdout.String()`.

| case | input | expected | covers |
| --- | --- | --- | --- |
| part 1 exceeds deadline | `blocker` as part 1, `answerer` as part 2 | error `context.DeadlineExceeded`; error text contains `part 1`; output `""` | the deadline stops a slow solver while it runs; nothing runs after it |
| part 2 exceeds deadline | `answerer("a")` as part 1, `blocker` as part 2 | error `context.DeadlineExceeded`; error text contains `part 2`; output `"Part 1: a\n"` | part 1 answer stays visible |
| part 2 is not started after part 1 timeout | `blocker` as part 1, `recorder` as part 2 | `recorder` was not called | nothing runs after an error |
| fast solvers are unaffected | `answerer("a")`, `answerer("b")` | no error; output `"Part 1: a\nPart 2: b\n"` | a deadline that is not reached changes nothing |

### TestAppRunKeepsCallerCancellation

Calls `app.run` with `partTimeout` unset and a parent context from the caller, either cancelled
before the call or with a 20 ms deadline, so Ctrl+C and shorter caller deadlines are still
honoured.

| case | input | expected | covers |
| --- | --- | --- | --- |
| caller cancels | cancelled parent context, `blocker` as part 1, `answerer` as part 2 | error `context.Canceled`, not `context.DeadlineExceeded`; error text contains `part 1`; output `""` | Ctrl+C stops a solver; exit code 1 on cancellation |
| caller deadline is earlier | parent context with 20 ms deadline, `partTimeout` unset, `blocker` as part 1 | error `context.DeadlineExceeded` returned within the test, not after 10s | the deadline never extends a shorter parent deadline |

## New errors

None.
