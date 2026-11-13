# 005 · Distinguish integer and floating division

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict division from the kinds of its numeric operands.

**Prerequisites:** [001 · Read a file and observe an expression](001-read-expression.md); [002 · Give a value a name](002-name-value.md); [003 · Combine string literals](003-concatenate-strings.md); [004 · Observe a boolean comparison](004-compare-values.md)

**Bounded scope:** No explicit conversions or machine overflow experiments. Explore additional concepts separately.

**Source paths:** `lessons/005-divide-literals/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/005-divide-literals/main.go
```

**Baseline prediction:** Print `5 / 2`: `2\n`, exit 0.

**Controlled changed case:** Change only `5` to `5.0`: `2.5\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Integer division truncates toward zero; this floating constant expression retains a fractional result. Operator spelling alone does not determine the operation. Do not claim all numeric types mix automatically. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Integer literals; Floating-point literals; Arithmetic operators; Constants. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
