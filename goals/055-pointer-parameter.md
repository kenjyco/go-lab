# 055 · Separate pointer parameter rebinding from target mutation

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict the difference between assigning through a pointer and replacing the parameter.

**Prerequisites:** [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [054 · Separate slice parameter rebinding from element mutation](054-slice-parameter.md)

**Bounded scope:** One body replacement. Explore additional concepts separately.

**Source paths:** `lessons/055-pointer-parameter/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/055-pointer-parameter/main.go
```

**Baseline prediction:** Caller n=2 passes &n; function sets *p=9; caller prints n: `9\n`, exit 0.

**Controlled changed case:** Replace only the function body with `other := 9; p = &other`: caller prints `2\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The pointer value is assigned to parameter storage. Rebinding that storage does not replace the caller’s variable or modify the old target. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Calls; Pointer types; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
