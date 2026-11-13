# 025 · Choose a branch with a boolean condition

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict which branch executes at a boundary value.

**Prerequisites:** [003 · Combine string literals](003-concatenate-strings.md); [004 · Observe a boolean comparison](004-compare-values.md); [005 · Distinguish integer and floating division](005-divide-literals.md); [015 · Locate a binding’s lexical scope](015-lexical-scope.md); [019 · Define a function with an input and result](019-function-result.md)

**Bounded scope:** No initializer clauses or switch. Explore additional concepts separately.

**Source paths:** `lessons/025-boolean-branch/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/025-boolean-branch/main.go
```

**Baseline prediction:** At n=0, `if n > 0` selects an else branch printing `nonpositive\n`, exit 0.

**Controlled changed case:** Change only > to >=: the first branch prints `nonnegative\n`, exit 0; use this label in the first branch in both variants.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A boolean condition selects executed statements without changing lexical scope. The two labels identify paths; the comparison determines the boundary. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: If statements; Comparison operators. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
