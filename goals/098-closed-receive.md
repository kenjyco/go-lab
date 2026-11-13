# 098 · Distinguish a sent zero from closed-and-drained

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Interpret the presence flag of a two-result channel receive.

**Prerequisites:** [021 · Receive multiple result positions](021-multiple-results.md); [022 · Evaluate values before assigning multiple destinations](022-tuple-assignment.md); [023 · Mix existing and new names in a short declaration](023-mixed-short-declaration.md); [024 · Discard a result explicitly](024-discard-result.md); [097 · Let one producer close and a receiver drain](097-producer-closure.md)

**Bounded scope:** No sends on closed channels or recovery. Explore additional concepts separately.

**Source paths:** `lessons/098-closed-receive/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/098-closed-receive/main.go
```

**Baseline prediction:** In one goroutine send integer 0 into a capacity-one channel and close it. First receive prints `0 true\n`; second prints `0 false\n`; exit 0.

**Controlled changed case:** Remove only the initial send: both receives print `0 false\n`; exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The zero value alone cannot identify closure. ok remains true for an actual buffered element, then becomes false for a closed and drained channel. This specimen needs no worker to join. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Receive operator; Close. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
