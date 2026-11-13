# 054 · Separate slice parameter rebinding from element mutation

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict which slice parameter operation changes the caller’s observed element.

**Prerequisites:** [020 · Trace value assignment into a parameter](020-parameter-copy.md); [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md); [040 · Observe shared elements through copied slices](040-slice-shared-elements.md); [047 · Trace assignment of a map value](047-map-sharing.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md)

**Bounded scope:** One comparison of slice parameter rebinding and element mutation. Explore additional concepts separately.

**Source paths:** `lessons/054-slice-parameter/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/054-slice-parameter/main.go
```

**Baseline prediction:** Caller has a=[]int{2}; function sets s[0]=9; caller prints a[0]: `9\n`, exit 0.

**Controlled changed case:** Replace only that function body statement with `s = []int{9}`: caller prints `2\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The parameter receives a copied descriptor. An element write follows its reference, whereas rebinding changes only parameter storage. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Calls; Slice types; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
