# 038 · Describe a slice’s length and capacity

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict a slice’s extent within its backing array.

**Prerequisites:** [035 · Copy a fixed-size array](035-array-copy.md); [036 · Check an array index at runtime](036-index-bounds.md); [037 · Observe copied range element values](037-range-element-copy.md)

**Bounded scope:** Stop before append, make, or full slice expressions. Explore additional concepts separately.

**Source paths:** `lessons/038-slice-extent/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/038-slice-extent/main.go
```

**Baseline prediction:** From a=[3]int{2,3,4}, form s=a[:2]; print len(s),cap(s): `2 3\n`, exit 0.

**Controlled changed case:** Change only the upper bound from 2 to 1: `1 3\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A slice describes an array segment; length bounds indexing, capacity limits extension. This view does not copy the array elements. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Slice types; Slice expressions; Length and capacity. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
