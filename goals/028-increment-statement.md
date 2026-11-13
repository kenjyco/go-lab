# 028 · Recognize an increment statement

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain the increment spelling in a familiar bounded loop.

**Prerequisites:** [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/028-increment-statement/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/028-increment-statement/main.go
```

**Baseline prediction:** Use `for i := 0; i < 3; i++` printing i: `0\n1\n2\n`, exit 0.

**Controlled changed case:** Replace only i++ with i=i+1: identical output, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Increment is a statement, not a value-producing expression. Its one-step update preserves this known loop trace. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: IncDec statements; For statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
