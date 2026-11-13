# 065 · Expand a slice into a variadic call

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict why a slice needs expansion when passed to an int variadic parameter.

**Prerequisites:** [064 · Read a variadic function’s slice parameter](064-variadic-parameter.md)

**Bounded scope:** One observation of slice expansion into a variadic call. Explore additional concepts separately.

**Source paths:** `lessons/065-slice-expansion/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/065-slice-expansion/main.go
```

**Baseline prediction:** Use the familiar total and s=[]int{2,3}; print total(s...): `5\n`, exit 0.

**Controlled changed case:** Remove only ... at the call: compile failure, nonzero exit because []int cannot serve as one int argument.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** s... supplies a slice as the variadic argument list. The parameter remains a slice; expansion does not convert the slice into one element. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Passing arguments to ... parameters. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
