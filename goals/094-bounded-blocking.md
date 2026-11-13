# 094 · Verify a blocked rendezvous within a process bound

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain why synchronous invocation cannot reach its matching receive.

**Prerequisites:** [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md)

**Bounded scope:** No unbounded go run and no sleep-based proof. Explore additional concepts separately.

**Source paths:** `lessons/094-bounded-blocking/main.go`, `lessons/094-bounded-blocking/main_test.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=2s -run '^TestRendezvous$' ./lessons/094-bounded-blocking
```

**Baseline prediction:** TestRendezvous launches the known unbuffered sender, receives 7, and joins with explicit Add/Done/Wait; passes within the 2s test bound, exit 0.

**Controlled changed case:** Remove only go from the worker invocation. The call blocks at the unbuffered send before the caller can reach its receive. The test process must terminate with a nonzero exit under the 2s test timeout; capture timeout and blocked-send stack evidence. A direct deadlock report, if emitted instead, must show the same blocked-send cause.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** Blocking is a reachability problem, not a slow schedule: the same goroutine cannot complete the send and advance to its own receive. A killed/timed-out process is an intentional failed variant, never a passing lesson run. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Send statements; Go statements. Tool: go help testflag, -timeout. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Specific boundary or evidence:** Use `-timeout=2s` for both replays. Separately bound build/command execution to 60s if necessary and preserve the termination reason; a build timeout does not prove this blocking case. Confirm the failed process is gone before continuing.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results. Confirm the named test/example/benchmark actually ran; a no-tests-matched exit 0 is not success.
