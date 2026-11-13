# 022 · Evaluate values before assigning multiple destinations

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict a two-variable swap without overwriting an input too soon.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [021 · Receive multiple result positions](021-multiple-results.md)

**Bounded scope:** One tuple assignment rule. Explore additional concepts separately.

**Source paths:** `lessons/022-tuple-assignment/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/022-tuple-assignment/main.go
```

**Baseline prediction:** Start a=2,b=3; use `a, b = b, a`; print: `3 2\n`, exit 0.

**Controlled changed case:** Replace the one tuple assignment with `a = b` followed by `b = a`: `3 3\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Tuple assignment evaluates right-hand values before storing them in destinations. Sequential assignments expose an already-replaced value. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
