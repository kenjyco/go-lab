# 042 · Append into existing backing storage

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict sharing and lengths when append has enough capacity.

**Prerequisites:** [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md); [040 · Observe shared elements through copied slices](040-slice-shared-elements.md); [041 · Allocate slice storage with a chosen extent](041-make-slice.md)

**Bounded scope:** No variadic function-signature explanation yet; built-in append syntax is introduced here. Explore additional concepts separately.

**Source paths:** `lessons/042-append-with-capacity/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/042-append-with-capacity/main.go
```

**Baseline prediction:** a=make([]int,1,2); b=append(a,7); print len(a),len(b),a[:2][1]: `1 2 7\n`, exit 0.

**Controlled changed case:** Change only the appended value from 7 to 8: `1 2 8\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Append reuses sufficient backing storage and returns the extended descriptor. The original variable’s length stays one; its explicitly extended view sees the new element. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Appending to and copying slices; Slice expressions. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
