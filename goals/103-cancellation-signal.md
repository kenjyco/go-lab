# 103 · Observe a cancellation request

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Explain a context cancellation signal without equating it with task completion.

**Prerequisites:** [067 · Represent failure with an error value](067-error-values.md); [068 · Read a library’s value-and-error contract](068-parse-library-error.md); [069 · Interpret Println’s result values after errors](069-printing-results.md); [071 · Call a function stored in a variable](071-function-value.md); [072 · Observe a closure’s access to its enclosing variable](072-captured-variable.md); [073 · Predict when deferred arguments are evaluated](073-deferred-arguments.md); [074 · Order cleanup on ordinary returns](074-defer-return-order.md); [075 · Give an acquired file one closer](075-owned-file-cleanup.md); [076 · Avoid cleanup when acquisition fails](076-failed-acquisition.md); [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md); [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md); [095 · Read the available WaitGroup.Go simplification](095-waitgroup-go.md); [096 · Determine which buffered operation can proceed](096-select-readiness.md); [097 · Let one producer close and a receiver drain](097-producer-closure.md); [098 · Distinguish a sent zero from closed-and-drained](098-closed-receive.md); [099 · Observe a nil channel’s disabled select case](099-nil-channel.md); [100 · Verify local race-enabled execution](100-race-tool-smoke.md); [101 · Protect a whole shared update with a mutex](101-guarded-counter.md); [102 · Observe an unsynchronized update under the race detector](102-race-negative.md)

**Bounded scope:** Preparation for escaping blocked communication; no workers in this signal-only goal. Explore additional concepts separately.

**Source paths:** `lessons/103-cancellation-signal/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/103-cancellation-signal/main.go
```

**Baseline prediction:** Create context.WithCancel(context.Background()), arrange cancel cleanup, then call cancel before one select on ctx.Done() with default. Print `cancelled true\n` after errors.Is(ctx.Err(),context.Canceled); exit 0.

**Controlled changed case:** Move only the explicit cancel call to after that select, retaining deferred cleanup: the select prints `pending\n`, exit 0, then cancellation occurs.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** The controller owns the CancelFunc; cancellation closes Done and records a reason. CancelFunc requests abandonment but does not wait for any worker. Background is supplied as the root context; no values or deadlines are introduced. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Library: context.Background; context.WithCancel; context.CancelFunc; context.Canceled; $GOROOT/src/context/context.go. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
