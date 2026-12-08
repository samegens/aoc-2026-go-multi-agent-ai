---
name: aoc-day
description: Solve one AoC day with TDD, po → tester → coder → reviewer, then run solve.
argument-hint: <dayNN> [part]
arguments: [day, part]
disable-model-invocation: true
---

# AoC day

Day: `$day`. Part: `$part` (default `1` if empty).
`NN` is the day number from `$day` with two digits (`day3`, `3`, `03` → `03`).
Folder: `internal/dayNN/`.
Run each step with the named subagent. Pass the day, part and file paths, not context.

0. Check that `internal/dayNN/puzzle.md` exists (with part 2 text for part 2). If it is missing
   and the part is 1, fetch it once:
   `python3 -I .claude/skills/aoc-day/fetch_puzzle.py 2026 <day number> internal/dayNN/puzzle.md`.
   If the part is 2 or the fetch fails, stop and ask the user.
1. **po**: write or extend `spec.md` for this part.
2. **tester**: write or extend `tests.md` for this part.
3. If `internal/dayNN/input.txt` is missing, ask the user for it and wait until it exists, so the
   coder can time its solution on the real input.
   **coder**: build this part with TDD from `tests.md`, one case at a time; register the day in
   `cmd/solve/days.go` if missing.
4. **reviewer** → save its output to `internal/dayNN/review.md`. If not `APPROVED`,
   send the findings to **coder**, then run **reviewer** again. Max 2 loops; then stop and report.
5. Run `go run ./cmd/solve NN internal/dayNN/input.txt` yourself. Each part must finish within
   10 seconds; if one doesn't, send it to **coder** for a faster algorithm.
6. Run `npx markdownlint-cli2@0.24.2 "**/*.md"` and fix any warnings in `internal/dayNN/*.md`.
7. Report the answer, the review result and the files changed. Update todo.md.

Never submit answers; fetch from adventofcode.com only in step 0. Never stage or commit.
