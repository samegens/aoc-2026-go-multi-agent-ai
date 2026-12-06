# 4. Errors and exit codes

## Context

`solve` runs from a shell and from agents that read its output. Callers need answers they can
parse, errors they can read and a status they can check. The linter rejects dynamic errors
(`err113`) and unchecked error comparisons (`errorlint`).

## Decision

- Errors are unexported package-level sentinels, such as `errUsage`, `errUnknownDay`,
  `errInvalidInput` and `errNotImplemented`, wrapped with `fmt.Errorf("...: %w", err)` to add
  the day, path or offending line.
- Answers go to stdout. Errors go to stderr as `solve: <error>`; a usage error also prints
  `usage: solve <day> <input-file>`.
- Exit code `0` on success and `1` on any error, including Ctrl+C.

## Consequences

- Tests check errors with `errors.Is`, independent of message text.
- Scripts can pipe stdout and test `$?` without parsing stderr.
- One failure exit code keeps `main` simple; finer codes can be added when a caller needs them.
