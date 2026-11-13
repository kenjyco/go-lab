# 043 · Observe append beyond capacity

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict when append separates the old and new backing storage.

**Prerequisites:** [041 · Allocate slice storage with a chosen extent](041-make-slice.md); [042 · Append into existing backing storage](042-append-with-capacity.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/043-append-new-storage/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/043-append-new-storage/main.go
```

**Baseline prediction:** a=make([]int,1,1), a[0]=2; b=append(a,7); b[0]=9; print a[0],b[0]: `2 9\n`, exit 0.

**Controlled changed case:** Change only a’s initial capacity from 1 to 2: `9 9\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Insufficient capacity forces append to allocate new backing storage. Sufficient capacity permits the specified reuse. Do not predict an exact growth factor or excess capacity. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Appending to and copying slices; Slice types. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
