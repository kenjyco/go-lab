# 021 · Receive multiple result positions

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Match each returned value with its receiving variable.

**Prerequisites:** [014 · Distinguish short declaration from assignment](014-short-declarations.md); [019 · Define a function with an input and result](019-function-result.md); [020 · Trace value assignment into a parameter](020-parameter-copy.md)

**Bounded scope:** No errors, mixed redeclaration, or blank identifier yet. Explore additional concepts separately.

**Source paths:** `lessons/021-multiple-results/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/021-multiple-results/main.go
```

**Baseline prediction:** pair(n int) (int, int) returns n,n+1; receive pair(2) into a,b and print them: `2 3\n`, exit 0.

**Controlled changed case:** Change only +1 to +2 in pair: `2 4\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The two result positions initialize the two receiving variables in order. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Function types; Return statements; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
