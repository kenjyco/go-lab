# 069 · Interpret Println’s result values after errors

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain Println’s byte count and error result on a successful output stream.

**Prerequisites:** [021 · Receive multiple result positions](021-multiple-results.md); [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md); [023 · Mix existing and new names in a short declaration](023-mixed-short-declaration.md); [024 · Discard a result explicitly](024-discard-result.md); [032 · Distinguish byte and rune counts](032-byte-rune-counts.md); [064 · Read a variadic function’s slice parameter](064-variadic-parameter.md); [065 · Expand a slice into a variadic call](065-slice-expansion.md); [066 · Interpret mixed values in an any variadic parameter](066-any-arguments.md); [067 · Represent failure with an error value](067-error-values.md); [068 · Read a library’s value-and-error contract](068-parse-library-error.md)

**Bounded scope:** No broken-pipe experiment or new writer abstraction. The sample records the first call’s error explicitly; later reporting is observational. Explore additional concepts separately.

**Source paths:** `lessons/069-printing-results/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/069-printing-results/main.go
```

**Baseline prediction:** Assign n,err from fmt.Println("a"); handle non-nil err in a separate branch, otherwise print n,err==nil. Normal stdout is `a\n2 true\n`, exit 0.

**Controlled changed case:** Change only the first printed operand to "é": `é\n3 true\n`, exit 0 on the same working stdout.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Println returns bytes written and any write error. The byte count includes the newline and UTF-8 bytes. Earlier call statements were permitted to discard results; interpreting or handling the error belongs after error-values. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: fmt.Println; $GOROOT/src/fmt/print.go. Spec: Expression statements; Calls. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Prerequisite also includes the already-completed byte/rune-count goal; replay uses ordinary functioning stdout.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
