# 023 · Mix existing and new names in a short declaration

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Recognize which same-scope variable is reused by a multi-value :=.

**Prerequisites:** [014 · Distinguish short declaration from assignment](014-short-declarations.md); [015 · Locate a binding’s lexical scope](015-lexical-scope.md); [021 · Receive multiple result positions](021-multiple-results.md); [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md)

**Bounded scope:** No additional scope puzzle. Explore additional concepts separately.

**Source paths:** `lessons/023-mixed-short-declaration/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/023-mixed-short-declaration/main.go
```

**Baseline prediction:** Declare a=1, then `a, b := pair(2)` in the same block using the known pair function; print `2 3\n`, exit 0.

**Controlled changed case:** Add `var b int` immediately before that short declaration: compile failure, nonzero exit because neither name is new.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** At least one non-blank variable must be new; same-block variables of the same types may be reassigned by this syntax. This is not the inner-block shadowing case. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Short variable declarations. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
