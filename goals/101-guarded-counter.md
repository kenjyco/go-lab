# 101 · Protect a whole shared update with a mutex

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why locking the whole read-modify-write preserves the final count.

**Prerequisites:** [050 · Copy an integer struct field](050-struct-field-copy.md); [051 · Trace a copied slice field](051-struct-reference-field.md); [052 · Follow a copied pointer to a variable](052-pointer-copy.md); [053 · Observe the nil pointer boundary](053-nil-pointer.md); [058 · Receive a value in a method](058-value-receiver.md); [059 · Mutate through a pointer receiver](059-pointer-receiver.md); [074 · Order cleanup on ordinary returns](074-defer-return-order.md); [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md); [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md); [095 · Read the available WaitGroup.Go simplification](095-waitgroup-go.md); [100 · Verify local race-enabled execution](100-race-tool-smoke.md)

**Bounded scope:** No atomics or performance comparison. Explore additional concepts separately.

**Source paths:** `lessons/101-guarded-counter/main.go`, `lessons/101-guarded-counter/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestGuardedCounter$' ./lessons/101-guarded-counter
```

**Baseline prediction:** Two workers each call a small increment helper 1000 times; the helper locks one shared mutex and defers Unlock in that helper, not inside a long-lived loop. After joining assert count 2000; -race test passes without a report, exit 0.

**Controlled changed case:** Change only perWorker from 1000 to 1500; expected total is 2*perWorker, now 3000. Same synchronization and join; pass without a race report, exit 0.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** All accesses obey one locking protocol; whole updates are protected. Each helper return, including an early return if later introduced, releases the lock. Never copy an in-use mutex or WaitGroup. Joining and mutual exclusion solve different problems. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: sync.Mutex; sync.WaitGroup; $GOROOT/src/sync/mutex.go. Memory model: Locks. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
