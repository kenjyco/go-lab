# 106 · Accept the valid outcomes of simultaneous readiness

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why a cancellation case has no automatic select priority.

**Prerequisites:** [096 · Determine which buffered operation can proceed](096-select-readiness.md); [099 · Observe a nil channel’s disabled select case](099-nil-channel.md); [103 · Observe a cancellation request](103-cancellation-signal.md); [104 · Let cancellation release a blocked producer and join it](104-cancel-blocked-send.md); [105 · Release a producer’s owned resource before completion](105-cancel-owned-resource.md)

**Bounded scope:** One bounded select, no spin, no distribution/fairness claim. Retain sole closure ownership and explicit completion on every path. Explore additional concepts separately.

**Source paths:** `lessons/106-simultaneous-readiness/main.go`, `lessons/106-simultaneous-readiness/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestReadySet$' ./lessons/106-simultaneous-readiness
```

**Baseline prediction:** Cancel a context before launch; prepare a capacity-one output. One joined worker performs exactly one select between ctx.Done() and sending 7, then closes the owned output and returns. After joining, drain output: accepted sequence is either empty or [7]. Test accepts exactly this set, no race, pass, exit 0.

**Controlled changed case:** Change only the send operand variable sendCh from the owned output to nil; keep the real owned output for close/drain. Only cancellation is eligible, so the drained sequence must be empty; join and cleanup still complete, pass, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A ready cancellation case does not outrank another ready communication. One run need not exhibit both legal outcomes. A stronger admission/shutdown policy requires a separate, explicitly defined and reviewed investigation. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Select statements. Library: context.CancelFunc. Memory model: Channel communication. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
