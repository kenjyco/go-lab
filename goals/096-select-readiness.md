# 096 · Determine which buffered operation can proceed

**Status:** Specification. Replay requires the listed source files.

**Learning outcome:** Predict a select default from channel readiness rather than source order.

**Prerequisites:** [025 · Choose a branch with a boolean condition](025-boolean-branch.md); [089 · Send and receive through a buffered channel](089-buffered-channel.md); [090 · Trace a copied channel value](090-channel-reference.md); [091 · Launch a goroutine using familiar buffered communication](091-goroutine-launch.md); [092 · Match an unbuffered send with a receive](092-unbuffered-rendezvous.md); [093 · Establish task completion with WaitGroup](093-explicit-completion.md); [094 · Verify a blocked rendezvous within a process bound](094-bounded-blocking.md); [095 · Read the available WaitGroup.Go simplification](095-waitgroup-go.md)

**Bounded scope:** No concurrent state, sleeps, or select loop. Explore additional concepts separately.

**Source paths:** `lessons/096-select-readiness/main.go`. Paths are relative to the repository root. Keep each example self-contained.

**Working directory:** The repository root (or the root of a disposable replay copy).

**Baseline replay — requires the listed sources:**

```sh
GOTOOLCHAIN=local go run ./lessons/096-select-readiness/main.go
```

**Baseline prediction:** Fill a capacity-one channel with 7. A select tries to send 8 with a default printing full: `full\n`, exit 0; drain the single buffered item before return.

**Controlled changed case:** Change only initial capacity to 2: the send case prints `sent\n`, exit 0; drain the two buffered items. A shared drain over the known len after the select handles both cases.

**Changed-case replay:** Repeat the exact baseline command(s) above in the disposable copy after the controlled edit. Source edits and deliberate failures belong only in disposable copies, not the unchanged baseline. Capture each command’s exit status directly; do not hide failures with a successful pipeline or a later command.

**Explanation to establish:** A buffered send requires space; a receive needs a value or closure; default runs only if no communication can proceed. Multiple ready cases do not imply source-order priority, which is observed later in Goal 106. Here len(channel) counts queued elements; only this goroutine accesses the buffer, so the finite drain is stable. Convenience statements are pedagogical inferences from the rule, not assertions about historical design motives.

**Documentation:** Spec: Select statements; Send statements; Receive operator. See the [reference guide](../.context/README.md) for installed documentation and source locations. Language guarantees, library contracts, installed implementation details, and single-run observations are different evidence.

**Verification:** Read the complete example and explain its behavior. Run the baseline and controlled variation from the stated working directory; compare exact stdout, stderr, and exit status with the predictions. For an expected failure, confirm the specified compile, runtime, blocking, or race cause rather than accepting any nonzero exit. Apply source changes only in a disposable copy, then rerun the unchanged baseline. Optional exercises can be explored independently; predictions are not substitutes for observed results.
