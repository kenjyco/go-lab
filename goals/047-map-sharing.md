# 047 · Trace assignment of a map value

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict when two map variables observe the same entry updates.

**Prerequisites:** [013 · Separate a copied value from its original binding](013-assign-copied-value.md); [046 · Distinguish a missing entry from a stored zero](046-map-presence.md)

**Bounded scope:** One small self-contained observation of the outcome above. Use already-established syntax; stop once this prediction and variation are explained. Explore additional concepts separately.

**Source paths:** `lessons/047-map-sharing/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/047-map-sharing/main.go
```

**Baseline prediction:** a=map[string]int{"x":2}; b=a; b["x"]=9; print a["x"],b["x"]: `9 9\n`, exit 0.

**Controlled changed case:** Replace only b’s initializer with `map[string]int{"x":2}`: `2 9\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Map assignment copies a reference to map data. Fresh initialization creates independent map data; neither gives deep-copy or synchronization guarantees. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Map types; Representation of values; Assignment statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
