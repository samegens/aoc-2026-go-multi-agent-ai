---
name: aoc-day
description: Solve one AoC day with TDD, po → architect → tester → coder → reviewer, then run solve.
argument-hint: <dayNN> [part]
arguments: [day, part]
disable-model-invocation: true
---

# AoC day

Day: `$day`. Part: `$part` (default `1` if empty). Folder: `internal/$day/`.
Run each step with the named subagent. Pass the day, part and file paths, not context.

0. Check that `internal/$day/puzzle.md` exists (with part 2 text for part 2).
   If not, stop and ask the user.
1. **po**: write or extend `spec.md` for this part.
2. **architect**: write or extend `design.md`.
3. **tester**: write or extend `tests.md` for this part.
4. **coder**: build this part with TDD from `tests.md`, one case at a time; register the day in
   `cmd/solve/days.go` if missing.
5. **reviewer** → save its output to `internal/$day/review.md`. If not `APPROVED`,
   send the findings to **coder**, then run **reviewer** again. Max 2 loops; then stop and report.
6. If `internal/$day/input.txt` is missing, stop and ask the user. Otherwise run
   `go run ./cmd/solve $day internal/$day/input.txt` yourself.
7. Run `npx markdownlint-cli2@0.24.2 "**/*.md"` and fix any warnings in `internal/$day/*.md`.
8. Report the answer, the review result and the files changed. Update todo.md.

Never submit answers or fetch anything from adventofcode.com. Never stage or commit.
