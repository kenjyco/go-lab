# 024 · Discard a result explicitly

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain what the blank identifier discards while preserving result positions.

**Prerequisites:** [021 · Receive multiple result positions](021-multiple-results.md); [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md); [023 · Mix existing and new names in a short declaration](023-mixed-short-declaration.md)

**Bounded scope:** Error checking is still deferred. Explore additional concepts separately.

**Source paths:** `lessons/024-discard-result/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/024-discard-result/main.go
```

**Baseline prediction:** Receive `a, _ := pair(2)` and print a: `2\n`, exit 0.

**Controlled changed case:** Change only the receiving declaration to `_, a := pair(2)`: `3\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** _ discards the corresponding result and introduces no readable variable. It makes the deliberate omission visible. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Blank identifier; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
