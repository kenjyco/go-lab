# 020 · Trace value assignment into a parameter

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict why assigning an integer parameter leaves its caller’s variable unchanged.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [019 · Define a function with an input and result](019-function-result.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/020-parameter-copy/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/020-parameter-copy/main.go
```

**Baseline prediction:** Caller n is 2; a function assigns 5 to its integer parameter and prints it; caller prints n afterward: `5\n2\n`, exit 0.

**Controlled changed case:** Change only the function’s assignment from 5 to 9: `9\n2\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Calls allocate parameter storage and assign argument values to it. Passed by value does not imply all storage reachable from a value is independent. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Calls; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
