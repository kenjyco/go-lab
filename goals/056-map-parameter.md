# 056 · Apply the same parameter rule to a map

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Trace shared map updates using the established value-passing rule.

**Prerequisites:** [047 · Trace assignment of a map value](047-map-sharing.md); [054 · Separate slice parameter rebinding from element mutation](054-slice-parameter.md); [055 · Separate pointer parameter rebinding from target mutation](055-pointer-parameter.md)

**Bounded scope:** No generic mutation helper. Explore additional concepts separately.

**Source paths:** `lessons/056-map-parameter/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/056-map-parameter/main.go
```

**Baseline prediction:** Caller a=map[string]int{"x":2}; function assigns m["x"]=9; caller prints a["x"]: `9\n`, exit 0.

**Controlled changed case:** Replace only the function statement with `m = map[string]int{"x":9}`: caller prints `2\n`, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The parameter receives the map value, including its reference to map data. There is no separate map argument-passing mechanism. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Calls; Representation of values; Map types. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
