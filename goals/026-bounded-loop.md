# 026 · Trace a condition-only bounded loop

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Trace initialization, condition, body, and progress through a finite loop.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [014 · Distinguish short declaration from assignment](014-short-declarations.md); [025 · Choose a branch with a boolean condition](025-boolean-branch.md)

**Bounded scope:** No range or unbounded loops. Explore additional concepts separately.

**Source paths:** `lessons/026-bounded-loop/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/026-bounded-loop/main.go
```

**Baseline prediction:** Start i=0; `for i < 3` prints i then assigns i=i+1: `0\n1\n2\n`, exit 0.

**Controlled changed case:** Change only < to <=: `0\n1\n2\n3\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Rechecking a condition and updating i explains termination; the inclusive bound admits one additional iteration. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: For statements; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
