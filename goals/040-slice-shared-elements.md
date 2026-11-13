# 040 · Observe shared elements through copied slices

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict a shared element write without changing either slice’s extent.

**Prerequisites:** [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md)

**Bounded scope:** No append. Explore additional concepts separately.

**Source paths:** `lessons/040-slice-shared-elements/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/040-slice-shared-elements/main.go
```

**Baseline prediction:** In a fresh example a views [2]int{2,3}, b=a; assign b[0]=9; print a[0],b[0]: `9 9\n`, exit 0.

**Controlled changed case:** Change only the assigned value to 8: `8 8\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The copied descriptors refer to the same backing array, so both observe the element write. Assignment has not acquired a different rule from scalar copying. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Representation of values; Slice types; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
