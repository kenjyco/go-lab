# 105 · Release a producer’s owned resource before completion

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Verify exactly-once resource release on the producer’s cancellation path.

**Prerequisites:** [075 · Give an acquired file one closer](075-owned-file-cleanup.md); [076 · Avoid cleanup when acquisition fails](076-failed-acquisition.md); [103 · Observe a cancellation request](103-cancellation-signal.md); [104 · Let cancellation release a blocked producer and join it](104-cancel-blocked-send.md)

**Bounded scope:** Preserve the full resource obligation after the communication mechanism is understood. Reuse concepts, not a new resource abstraction. Explore additional concepts separately.

**Source paths:** `lessons/105-cancel-owned-resource/main.go`, `lessons/105-cancel-owned-resource/main_test.go`, `lessons/105-cancel-owned-resource/fixture.txt`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCancelResource$' ./lessons/105-cancel-owned-resource
```

**Baseline prediction:** Extend only the known producer lifecycle with acquisition of this goal’s supplied read-only fixture. Producer is sole closer, records Close error and count, and signals completion only after cleanup. Controller receives one item, cancels, waits; assert received 1, closed output, successful single Close, and errors.Is on a subsequent read with os.ErrClosed. Test passes, exit 0. Keep the same finite two-item producer; do not replace it with an unbounded generator.

**Controlled changed case:** Change only receiveCount from 1 to 0; require the same closed channel, exactly one successful release, closed-file check, and join, with received 0; pass, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Ownership survives early cancellation. Place deferred completion before registering deferred resource cleanup so cleanup executes first; inspect acquisition failure too, using the already-known no-owned-resource rule. Read cleanup evidence only after joining. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: context.WithCancel; os.Open; (*os.File).Close; os.ErrClosed; sync.WaitGroup. Spec: Defer statements. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Include this lesson’s fixture.txt containing `sample`. Test paths are relative to the package directory where go test runs the test binary. Use the fixture only for reading; no arbitrary user resources.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
