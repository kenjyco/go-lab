# 097 · Let one producer close and a receiver drain

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict finite channel range termination and identify the owner of closure.

**Prerequisites:** [026 · Trace a condition-only bounded loop](026-bounded-loop.md); [027 · Read the three-clause loop form](027-three-clause-loop.md); [028 · Recognize an increment statement](028-increment-statement.md); [074 · Order cleanup on ordinary returns](074-defer-return-order.md); [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md); [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md); [095 · Read the available WaitGroup.Go simplification](095-waitgroup-go.md); [096 · Determine which buffered operation can proceed](096-select-readiness.md)

**Bounded scope:** No multiple-producer closing policy. Explore additional concepts separately.

**Source paths:** `lessons/097-producer-closure/main.go`, `lessons/097-producer-closure/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestProducerClosure$' ./lessons/097-producer-closure
```

**Baseline prediction:** One joined producer sends 1 and 2 into a capacity-two channel, then closes its channel and returns. Receiver ranges to termination; assert total 3 and item count 2 after joining. Test passes, exit 0.

**Controlled changed case:** Change only production count from 2 to 0, with expected total/count both 0. Range still terminates, producer is joined, test passes, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The sole producer closes; the receiver does not close the producer’s channel. Closing preserves buffered items for draining. Range ends after closure and drain; join separately establishes producer completion. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Close; For statements; Receive operator. Library: sync.WaitGroup. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
