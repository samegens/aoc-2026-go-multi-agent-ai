# Decisions

- **Go 1.27, standard library first.** Latest stable; the stdlib covers what AoC needs.
- **One CLI binary `solve <day> <input-file>` that prints both parts.** Simplest way to run any day.
- **Day argument accepts `07` and `day07`; folders are `internal/dayNN/`.** Go package names can't
  start with a digit, and folder and package names should match.
- **A registry in `cmd/solve/days.go` maps day numbers to solvers.** Adding a day is one line.
- **Each day exports `SolvePart1` and `SolvePart2`:
  `func(ctx context.Context, input string) (string, error)`.**
  Uniform registry, cancellable with Ctrl+C via `signal.NotifyContext`, answers of any type as text.
- **`main` only wires a testable `run(ctx, args, stdout) error`.** The CLI is tested without a process.
- **Unit tests never touch the file system; I/O is injected.** `app` holds
  `readFile func(name string) ([]byte, error)`; `main` passes `os.ReadFile`, tests a fake, and
  one test covers `os.ReadFile` with a real file. Fast, isolated tests that state intent. A
  function beats `fs.FS`, which rejects absolute paths.
- **Days share their errors in `internal/aocerr` (`ErrInvalidInput`, `ErrNotImplemented`); a day
  adds one there when needed.** Black-box tests in `package dayNN_test` can match the exact error
  with `errors.Is` while days still export only `SolvePart1` and `SolvePart2`.
- **The tester names new errors in `tests.md` under `## New errors`; the coder adds them to
  `internal/aocerr`.** The tester decides what each case expects, including the error, so the
  tests stay independent of the coder.
- **Answers on stdout, errors on stderr, non-zero exit code on failure.** Plays well with scripts.
- **`input.txt` and `puzzle.md` are gitignored.** AoC asks not to redistribute them.
- **golangci-lint with `default: all` and a few documented disables.** Strict by default.
- **funlen skips `_test.go` files.** Table-driven tests are mandatory, and their case tables are
  data, not logic, so they routinely pass 40 lines.
- **The tester writes the test plan `tests.md`; the coder writes tests and code one case at a
  time.** Real red-green-refactor steps, and one agent owns, lints and refactors all Go code.
  Fixed inputs and expected results from `spec.md` keep the tests independent of the coder;
  the reviewer checks the tests against the plan.
- **GitHub Actions CI: one job with lint, `go test -race` and build, on push to main and on PRs.**
  Go version comes from `go.mod` and golangci-lint matches the local version, so CI and local agree.
  Actions are pinned to major versions for readability; the token is read-only.
- **Doc comments on a minimal exported surface, describing the contract.** Satisfies the linter
  without comments that explain what code does.
- **Puzzle concepts get named types; their doc comment says what a value means.** A name can't
  carry an encoding such as "a colour's place on the track, red = 0". A comment on one function
  covers only that function, while a type states the meaning once, shows it wherever the value is
  used, and is checked by the compiler. Comments may explain what a value means, never what code
  does.
- **The spec defines the puzzle's terms; code is named after them.** The po writes a Terms
  section in the puzzle's words, the coder names types after it and the reviewer checks that each
  value means what its name says. A spec that blurs a thing with its property leads to code whose
  names mislead, even when the answer is right.
- **Balance readability and speed: efficient idioms by default, tweaks only when measured.**
  An idiom that reads just as well (`strings.Builder`, a map lookup, a guard that skips work which
  cannot count) costs nothing, so it is the default. Tweaks that hide meaning (preset capacities,
  number encodings) pay off only when a timed run on the real input needs them; estimates proved
  wrong both ways. About a second per part keeps a safe margin under the 10-second limit.
- **The reviewer reads each function as someone new to the code.** Passing tests and lint say the
  code works, not that it reads well; a vague "clear names" check approved code that took working
  out.
- **Agents hand off through files in the day folder.** Subagents don't share context.
- **Models: opus for architect, coder, reviewer; sonnet for po, tester.** Strongest reasoning where
  design, algorithms and review quality matter; a cheaper model for routine work.
- **No agent has the Agent tool.** The skills in the main session orchestrate the flow.
- **Safety rules enforced in `.claude/settings.json` deny rules.** sudo, git add/commit/push, adventofcode.com.
- **Follow Effective Go and the Google Go Style Guide, including naming.** Established Go idiom
  over personal preference: a verb for any function that does work, so solvers are `SolvePart1`
  and `SolvePart2`; nouns only for cheap accessors, never a `Get` prefix.
- **markdownlint in CI and VS Code, sharing `.markdownlint-cli2.jsonc`.** Every Markdown file is
  free of warnings in the editor and in CI. Lines may be 100 characters, which suits prose and
  side-by-side diffs. Warnings get fixed rather than rules disabled. The local command pins the
  markdownlint-cli2 version that the CI action uses, so both agree.
- **Feedback improves the instructions, not the output.** Output is rolled back and regenerated, so
  every agent picks up a correction on every later run.
- **The po, architect and tester run markdownlint on the files they write, before handing off.**
  The writer fixes its own warnings, so the reviewer doesn't spend a loop on them. They get the
  Bash tool for this; their instructions limit it to that one command.
- **No upfront day design; it emerges through TDD. The architect only designs the system.**
  Prescribed helpers and signatures leave the refactor step nothing to decide, and let cases pass
  without ever failing. A too-slow algorithm shows up in the 10-second run on the real input.
- **Each part must finish within 10 seconds; the CLI enforces it with a context deadline.**
  Solvers check `ctx.Err()` in their loops, so a slow solution fails while it runs instead of
  after it finishes, and the coder switches to a faster algorithm.
- **The no-history rule lives in the project CLAUDE.md.** Every agent reads it first, so the rule
  holds for all output, not only for sessions that load the user's own instructions.
- **`/aoc-day` fetches a missing part 1 puzzle text with `fetch_puzzle.py`; part 2 and the input
  come from the user.** Part 1 is public; part 2 needs a login. A script keeps the examples
  verbatim, which a summarising web fetch doesn't. It fetches once and never overwrites
  `puzzle.md`, and its User-Agent names the tool without personal details.
- **The po runs on Opus at medium effort, and is told why its Terms matter.** The coder and
  reviewer name code after the Terms, so a missing or loosely worded term becomes a guessed name.
  Stating that purpose, plus a self-check that every noun in the Rules is a defined term, guides
  the po better than more rules would.
- **When an agent falls short, fix its goal before adding rules.** An agent that knows what its
  output is for and who uses it fills gaps the right way on days nobody foresaw. Lower-level rules
  only cover the cases they name, so they come second, and only when a clear goal is not enough.
- **Day 1 keeps its solver loops without `ctx.Err()` checks.** Its puzzle is simple enough to
  finish far within the 10-second deadline, so the checks would add code without value.
- **Command-query separation is a code convention in CLAUDE.md, not in the agent files.** Both
  the coder and the reviewer read CLAUDE.md's conventions, so one line covers both without copies
  that drift. A function that must report and change state says so in its name (`tryPrint`).
- **Empty input is an error (`aocerr.ErrInvalidInput`) in every part.** A puzzle input is never
  empty, so an empty one is most likely a user mistake, such as the wrong file; an answer like
  `0` would hide it.
- **The linter wins over the readability rule on tweaks.** When a check such as `prealloc` asks
  for a preset capacity, the code follows it: linter issues get fixed, never suppressed, and the
  CI runs the same checks.
- **The po decides per puzzle whether a blank line is an error or valid input.** It depends on
  the puzzle: a blank line can separate sections, or carry no meaning, or point to a broken file.
  The spec states it in its input format, so the tester and coder don't guess.
- **The coder always times its solution on the real input.** `/aoc-day` asks the user for a
  missing `input.txt` and waits before it starts the coder, and the coder stops if the file is
  still missing. Only the real input shows whether an algorithm is fast enough, so the coder must
  not hand off code it never ran on it.
