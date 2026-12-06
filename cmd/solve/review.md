# Review: cmd/solve

## Checks run

- `go vet ./...`: no issues.
- `go test -race -count=1 ./...`: passed (`ok aoc2026/cmd/solve`).
- `golangci-lint run ./...`: 0 issues.
- `npx markdownlint-cli2@0.24.2 "**/*.md"`: 0 issues.
- `go build ./...`: succeeded.

## Conformance

- The code matches `docs/architecture.md` and ADRs 0001 to 0005:
  - `app{days, readFile}.run(ctx, args, stdout)` is in place.
  - `run` follows the documented steps: argument count, `parseDay`, lookup, `readInput`, then
    `solveParts`.
  - `parseDay` accepts `07`, `7` and `day07` and rejects signs with `errUsage`.
  - Part 1 prints before part 2 runs.
  - Errors are sentinels wrapped with `%w`.
  - `main` and `runMain` are split, with `signal.NotifyContext` and a deferred `stop`.
  - Errors go to stderr as `solve: <error>`, and a usage error also prints the usage line. Any
    error exits with 1.
  - The registry in `days.go` is empty.
- The tests cover everything step 3 of the skill lists:
  - both parts printed
  - `07`, `7` and `day07`; `-7` and `+7` rejected
  - unknown day
  - missing file, with the path in the error message
  - no, too few and too many arguments
  - solver errors in part 1 and in part 2
  - the input and path passed through to the solvers
  - `ctx` passed to both solvers
- The tests use a fake registry and a fake `readFile`, plus one separate real-file test through
  `os.ReadFile` in `t.TempDir()`. They are table-driven, call `t.Parallel()`, have AAA comments
  and match errors with `errors.Is`. gofumpt sets the blank lines around `// Assert`.
- It follows the CLAUDE.md conventions: functions are small, function names start with verbs,
  no comments explain *what* the code does, and only the standard library is used.

APPROVED
