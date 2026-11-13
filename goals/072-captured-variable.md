# 072 · Observe a closure’s access to its enclosing variable

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict a captured variable’s value at call time.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [071 · Call a function stored in a variable](071-function-value.md)

**Bounded scope:** No goroutines or loop-variable capture puzzle. Explore additional concepts separately.

**Source paths:** `lessons/072-captured-variable/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/072-captured-variable/main.go
```

**Baseline prediction:** n=2; f is a function literal returning n; assign n=5, then print f(): `5\n`, exit 0.

**Controlled changed case:** Change only the later assignment to n=9: `9\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A closure retains access to the enclosing variable rather than necessarily taking a snapshot. This supplies the known function body form for later deferred and concurrent work. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Function literals; Declarations and scope. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
