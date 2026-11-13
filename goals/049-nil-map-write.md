# 049 · Observe a nil map’s insertion boundary

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Distinguish compile success from runtime failure when inserting into a nil map.

**Prerequisites:** [048 · Read from a nil map](048-nil-map-read.md)

**Bounded scope:** No recover. Explore additional concepts separately.

**Source paths:** `lessons/049-nil-map-write/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/049-nil-map-write/main.go
```

**Baseline prediction:** Initialize m=map[string]int{}; assign m["x"]=2 and print m["x"]: `2\n`, exit 0.

**Controlled changed case:** Change only initialization to `var m map[string]int`: runtime panic assigning an entry to a nil map; nonzero exit, no successful value line.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Insertion requires initialized map storage. This differs from the defined read and from a compile-time type rejection. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Map types; Index expressions; Run-time panics. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
