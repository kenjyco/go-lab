# 095 · Read the available WaitGroup.Go simplification

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Relate the installed helper to already-understood task registration and completion.

**Prerequisites:** [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md); [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md)

**Bounded scope:** A separate bounded comparison after explicit task registration and completion; no panic experiment. Explore additional concepts separately.

**Source paths:** `lessons/095-waitgroup-go/main.go`, `lessons/095-waitgroup-go/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestWaitGroupGo$' ./lessons/095-waitgroup-go
```

**Baseline prediction:** Use explicit Add-before-launch, deferred Done, and Wait for a task that sets result=7; assert only after Wait. Test passes, exit 0.

**Controlled changed case:** Replace only that registration/launch/deferred-Done arrangement with wg.Go wrapping the same task; keep Wait and the assertion. Same result, pass, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The installed helper combines starting and tracking a task; its function must not panic. Read the version-matched contract before using it. It simplifies the known lifecycle rather than teaching a second completion mechanism. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: sync.WaitGroup.Go; $GOROOT/src/sync/waitgroup.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
