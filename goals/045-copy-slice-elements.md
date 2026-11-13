# 045 · Construct independent slice element storage

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict a destination write after explicitly copying elements.

**Prerequisites:** [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md); [040 · Observe shared elements through copied slices](040-slice-shared-elements.md); [043 · Observe append beyond capacity](043-append-new-storage.md); [044 · Distinguish nil and empty slices](044-nil-empty-slices.md)

**Bounded scope:** Integer elements only. Explore additional concepts separately.

**Source paths:** `lessons/045-copy-slice-elements/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/045-copy-slice-elements/main.go
```

**Baseline prediction:** Source a is []int{2,3}; b=make([]int,len(a)); copy(b,a); write b[0]=9; print a[0],b[0]: `2 9\n`, exit 0.

**Controlled changed case:** Replace only the allocation-and-copy arrangement with `b := a`: `9 9\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** copy transfers elements into already-existing destination storage. It is not a recursive clone of storage referenced by those elements. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Appending to and copying slices; Representation of values. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
