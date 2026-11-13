# 104 · Let cancellation release a blocked producer and join it

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict completion when a producer can select cancellation instead of an unbuffered send.

**Prerequisites:** [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md); [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md); [095 · Read the available WaitGroup.Go simplification](095-waitgroup-go.md); [097 · Let one producer close and a receiver drain](097-producer-closure.md); [098 · Distinguish a sent zero from closed-and-drained](098-closed-receive.md); [103 · Observe a cancellation request](103-cancellation-signal.md)

**Bounded scope:** Cancellation during communication; every launched worker has a visible termination path. No external resources yet. Explore additional concepts separately.

**Source paths:** `lessons/104-cancel-blocked-send/main.go`, `lessons/104-cancel-blocked-send/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCancelProducer$' ./lessons/104-cancel-blocked-send
```

**Baseline prediction:** A producer selects between sending the next integer and ctx.Done(), owns output closure, and is tracked by WaitGroup. Controller receives exactly one item, calls cancel, then waits. Test asserts received count 1, output closed after drain, and worker completion; pass, exit 0. Use the already-known finite loop over exactly two proposed items; return from the cancellation branch. After the controller’s one receive, the second send cannot complete without another receiver, so cancellation must make that path escapable.

**Controlled changed case:** Change only receiveCount from 1 to 0; cancel without receiving, then wait. Require count 0, closed output and joined worker; pass, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Cancellation gives the blocked send an exit path. Controller cancellation must occur before waiting on early exit. The producer owns channel closure; Wait establishes completion rather than relying on CancelFunc. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: context.WithCancel; sync.WaitGroup. Spec: Select statements; Close. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
