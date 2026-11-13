# 018 · Observe a newline that changes parsing

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why not every whitespace edit preserves a valid program.

**Prerequisites:** [017 · Observe standardized source layout](017-standard-layout.md)

**Bounded scope:** Inspect the supplied main envelope; function design remains in Goal 019. Explore additional concepts separately.

**Source paths:** `lessons/018-semicolon-boundary/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/018-semicolon-boundary/main.go
```

**Baseline prediction:** Keep the opening brace on the line `func main() {` in a program printing 5: run prints `5\n`, exit 0.

**Controlled changed case:** Move only that brace to the next line: compile failure, nonzero exit; semicolon insertion after the closing parenthesis prevents this function declaration from parsing.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Automatic semicolon insertion uses token and line boundaries. This is a parsing boundary of layout, not a second formatting convention. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Semicolons; Function declarations. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
