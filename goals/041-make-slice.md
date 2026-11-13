# 041 · Allocate slice storage with a chosen extent

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict the zeroed storage and extent created by make for a slice.

**Prerequisites:** [038 · Describe a slice’s length and capacity](038-slice-extent.md); [039 · Copy a slice descriptor independently](039-slice-descriptor-copy.md); [040 · Observe shared elements through copied slices](040-slice-shared-elements.md)

**Bounded scope:** Preparation split from append; no other make forms yet. Explore additional concepts separately.

**Source paths:** `lessons/041-make-slice/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/041-make-slice/main.go
```

**Baseline prediction:** s=make([]int,1,2); print len(s),cap(s),s[0]: `1 2 0\n`, exit 0.

**Controlled changed case:** Change only length from 1 to 2: `2 2 0\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** make initializes slice storage with zeroed elements and returns a slice with the requested length and capacity. Length and capacity are separate inputs. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Making slices, maps and channels; Slice types; The zero value. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
