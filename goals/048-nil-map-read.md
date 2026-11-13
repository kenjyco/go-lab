# 048 · Read from a nil map

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict a missing lookup on the zero map value.

**Prerequisites:** [012 · Predict zero values](012-zero-values.md); [046 · Distinguish a missing entry from a stored zero](046-map-presence.md); [047 · Trace assignment of a map value](047-map-sharing.md)

**Bounded scope:** Split the defined read from the failing write. Explore additional concepts separately.

**Source paths:** `lessons/048-nil-map-read/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/048-nil-map-read/main.go
```

**Baseline prediction:** Declare `var m map[string]int`; lookup "x" and print value,ok: `0 false\n`, exit 0.

**Controlled changed case:** Replace only the declaration with `m := map[string]int{"x":0}`: `0 true\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Nil-map reads are defined and report absence. A readable zero map is not initialized insertion storage. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Map types; Index expressions; The zero value. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
