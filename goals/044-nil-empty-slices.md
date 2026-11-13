# 044 · Distinguish nil and empty slices

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why equal zero lengths do not imply equal nil state.

**Prerequisites:** [012 · Predict zero values](012-zero-values.md); [038 · Describe a slice’s length and capacity](038-slice-extent.md); [041 · Allocate slice storage with a chosen extent](041-make-slice.md); [042 · Append into existing backing storage](042-append-with-capacity.md); [043 · Observe append beyond capacity](043-append-new-storage.md)

**Bounded scope:** One observation of nil and initialized empty slices. Explore additional concepts separately.

**Source paths:** `lessons/044-nil-empty-slices/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/044-nil-empty-slices/main.go
```

**Baseline prediction:** Declare `var a []int`; b=make([]int,0); print len(a),len(b),a==nil,b==nil: `0 0 true false\n`, exit 0.

**Controlled changed case:** Change only a’s initializer/declaration to `a := make([]int,0)`: `0 0 false false\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The zero slice is nil; an initialized empty slice can have the same length without being nil. Compare each to nil, not slices to each other. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Slice types; The zero value; Comparison operators. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
