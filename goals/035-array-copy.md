# 035 · Copy a fixed-size array

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict independent element writes after array assignment.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [030 · Observe string length and indexing as bytes](030-string-bytes.md); [031 · Observe the string mutation boundary](031-immutable-string.md)

**Bounded scope:** No slices or address printing. Explore additional concepts separately.

**Source paths:** `lessons/035-array-copy/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/035-array-copy/main.go
```

**Baseline prediction:** a is [2]int{2,3}; b receives a; write b[0]=9 and print a[0],b[0]: `2 9\n`, exit 0.

**Controlled changed case:** Change only the write target from b[0] to a[0]: `9 2\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** An array value contains its elements, so assignment copies them. Its fixed length is part of its type, unlike the later slice descriptor. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Array types; Composite literals; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
