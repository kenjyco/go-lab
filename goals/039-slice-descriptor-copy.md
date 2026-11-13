# 039 · Copy a slice descriptor independently

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict which slice lengths change when one copied descriptor is resliced.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [038 · Describe a slice’s length and capacity](038-slice-extent.md)

**Bounded scope:** No element mutation in this experiment. Explore additional concepts separately.

**Source paths:** `lessons/039-slice-descriptor-copy/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/039-slice-descriptor-copy/main.go
```

**Baseline prediction:** Use a three-element backing array, slice a covering it, and b=a. Shorten b to b[:2]; print len(a),len(b): `3 2\n`, exit 0.

**Controlled changed case:** Change only b’s upper bound to 1: `3 1\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Slice assignment copies a descriptor containing length, capacity, and a reference to backing storage. Updating b’s descriptor does not update a’s descriptor. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Representation of values; Slice types; Slice expressions. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
