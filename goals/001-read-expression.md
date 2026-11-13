# 001 · Read a file and observe an expression

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Locate an expression in a source file and predict its printed value.

**Prerequisites:** Locate a text file, run the stated terminal command, and distinguish source text from printed output; no earlier Go goal.

**Bounded scope:** One source file. No package design, signatures, argument-passing lesson, module, input handling, or test harness. Prerequisite outside Go: locate a text file, run a terminal command, distinguish source from output. Explore additional concepts separately.

**Source paths:** `lessons/001-read-expression/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/001-read-expression/main.go
```

**Baseline prediction:** Use only the familiar envelope with `fmt.Println(2 + 3)` in `main`. Standard output is exactly `5\n`; exit status 0.

**Controlled changed case:** Replace only the operand `3` with `4`. Standard output becomes exactly `6\n`; exit status 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** `2 + 3` is evaluated before its value is printed; Println adds a newline. After initialization execution enters main. Locate that entry point and the expression. The shell prefix selects the installed toolchain and is not Go syntax. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Program execution; Arithmetic operators. Library: fmt.Println; $GOROOT/src/fmt/print.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Keep `package main`, `import "fmt"`, and `func main() { ... }` legible as the execution envelope. Verify both exit statuses and explain the observed results.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
