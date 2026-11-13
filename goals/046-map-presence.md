# 046 · Distinguish a missing entry from a stored zero

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Use a map lookup’s presence result to distinguish two zero results.

**Prerequisites:** [012 · Predict zero values](012-zero-values.md); [021 · Receive multiple result positions](021-multiple-results.md); [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md); [023 · Mix existing and new names in a short declaration](023-mixed-short-declaration.md); [024 · Discard a result explicitly](024-discard-result.md); [030 · Observe string length and indexing as bytes](030-string-bytes.md); [031 · Observe the string mutation boundary](031-immutable-string.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/046-map-presence/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/046-map-presence/main.go
```

**Baseline prediction:** m=map[string]int{"x":0}; lookup "x" into value,ok; print: `0 true\n`, exit 0.

**Controlled changed case:** Change only the lookup key to "y": `0 false\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Missing entries yield the element zero value; the second result reports presence. String keys are comparable. Do not infer iteration order or a sorting operation. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Map types; Index expressions; Composite literals. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
