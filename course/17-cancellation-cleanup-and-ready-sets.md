# Chapter 17 — Cancellation, cleanup, and ready sets

[Course index](README.md) · Previous: [Mutexes, races, and the detector](16-mutexes-races-and-the-detector.md)

## Prerequisites: four different lifecycle questions

The previous chapter distinguished synchronization during work from joining after work. This chapter adds a request to stop, without confusing it with completion or cleanup. You need unbuffered rendezvous, buffered-channel readiness, closed-channel receives, nil channel operands, `select`, deferred calls in reverse registration order, file acquisition errors, and `WaitGroup.Add`/`Done`/`Wait`. Review the previous chapter's race-instrumentation prerequisites before the final test.

Keep four questions separate: Has abandonment been requested? Can the worker escape its communication? Has the owner released resources and closed output? Has the controller joined before reading results?

[Goal 103](../goals/103-cancellation-signal.md) starts with [only a signal](../lessons/103-cancellation-signal/main.go). [Goal 104](../goals/104-cancel-blocked-send.md) adds [an escapable send and join](../lessons/104-cancel-blocked-send/main.go). [Goal 105](../goals/105-cancel-owned-resource.md) preserves [file ownership during cancellation](../lessons/105-cancel-owned-resource/main.go). [Goal 106](../goals/106-simultaneous-readiness.md) tests [the legal ready set](../lessons/106-simultaneous-readiness/main_test.go), not presumed cancellation priority.

### Replay discipline

Use installed **Go 1.27 or newer**. Commands start at the repository root, including in a disposable copy. `GOTOOLCHAIN=local` selects the installed toolchain; this prefix is POSIX shell syntax. Other shells need equivalent environment-variable syntax.

Predict before each command. All controlled variants below are **disposable hypothetical edits**, made only in a disposable copy; leave the baseline unchanged. Repeat the exact command after the edit, capture output and exit status directly, then rerun the unchanged baseline. Do not hide failure behind a successful pipeline. The finite signal program needs no external timeout; worker experiments use the accepted bounded tests.

## 1. A cancellation signal is not completion

Read [103's source](../lessons/103-cancellation-signal/main.go) alongside [its specification](../goals/103-cancellation-signal.md). `context.Background()` supplies a root context. `context.WithCancel` derives a context and returns its `CancelFunc`. No values, deadline, or worker are involved. The controller retains cancellation ownership and defers cleanup; repeated calls are safe.

**Predict:** if explicit cancellation occurs before select, can `default` still report pending?

Source extract:

```go
	cancel()
	select {
	case <-ctx.Done():
		fmt.Println("cancelled", errors.Is(ctx.Err(), context.Canceled))
	default:
		fmt.Println("pending")
	}
```

```sh
GOTOOLCHAIN=local go run ./lessons/103-cancellation-signal/main.go
```

Expected stdout is exactly:

```text
cancelled true
```

The accepted replay exits 0 with empty stderr. Cancellation closes this context's `Done` channel and records the reason. Receiving from a closed channel can proceed, so default is ineligible. `errors.Is(ctx.Err(), context.Canceled)` checks the reason rather than an error's printed text. These are library contracts exercised by [103](../goals/103-cancellation-signal.md), not a scheduler-speed observation.

For the **disposable hypothetical edit**, move only the explicit `cancel()` from before select to immediately after it; retain `defer cancel()`. Predict again, then repeat the command. Stdout becomes exactly:

```text
pending
```

It also exits 0 with empty stderr. At select, neither explicit nor deferred cancellation has happened. No communication is ready, so default executes. Later cancellation does not revise an earlier observation. Deferred cancellation is cleanup on return, not an earlier signal.

There is no worker here to finish. More generally, `CancelFunc` does not wait for work to stop or close arbitrary channels and files. That limitation motivates [104's lifecycle](../lessons/104-cancel-blocked-send/main.go) and [goal](../goals/104-cancel-blocked-send.md).

## 2. Give an unmatched send an exit path, then join

[104's producer](../lessons/104-cancel-blocked-send/main.go) proposes exactly two integers on an unbuffered channel. Its controller receives `receiveCount` items, cancels, and waits. [TestCancelProducer](../lessons/104-cancel-blocked-send/main_test.go) checks the count, closure, and completion under [Goal 104](../goals/104-cancel-blocked-send.md).

Source extract:

```go
		for item := 1; item <= 2; item++ {
			select {
			case out <- item:
			case <-ctx.Done():
				return
			}
		}
```

**Predict:** baseline `receiveCount` is 1. Can item 2 be sent before `Wait` returns? Would waiting itself release the worker?

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCancelProducer$' ./lessons/104-cancel-blocked-send
```

The accepted baseline passes, exit 0, empty stderr. Confirm the test-run marker excerpt, rather than accepting a no-tests-matched success:

```text
=== RUN   TestCancelProducer
```

Durations vary. The silent `main` is not a substitute for these assertions.

Trace the baseline:

1. The controller's one receive pairs with the first send.
2. The producer can reach its second proposal, but no further receiver exists before `Wait`. That send cannot complete.
3. The controller cancels before waiting. The producer either observes cancellation on reaching select or is released from a select already waiting for an eligible case.
4. Returning runs deferred output closure and writes `finished = true`, then runs deferred `wg.Done()`.
5. `wg.Wait()` returns; only now does the controller read `finished` and drain output.

Draining **after joining** cannot accidentally enable a second send. The unbuffered channel has no queued item to discover. An extra receive confirms closed-and-drained status. Completion synchronization also orders the worker's `finished` write before the controller's read; cancellation alone would not justify that read. This is checked by [104's test](../lessons/104-cancel-blocked-send/main_test.go) and required by [its specification](../goals/104-cancel-blocked-send.md).

For the **disposable hypothetical edit**, change only `const receiveCount = 1` to `const receiveCount = 0`. The expectation already uses that constant. With no initial receive, even the first send cannot proceed; cancellation still permits return, closure, and joining. Repeat the same command: the accepted changed replay passes with count 0, closed output, and finished worker, exit 0. This tests earlier abandonment, not an infinite generator or a new shutdown policy.

## 3. Cleanup is work that must precede completion

[Goal 105](../goals/105-cancel-owned-resource.md) extends the same finite lifecycle with a read-only [fixture](../lessons/105-cancel-owned-resource/fixture.txt). Inspect [the implementation](../lessons/105-cancel-owned-resource/main.go) and [TestCancelResource](../lessons/105-cancel-owned-resource/main_test.go). The producer opens `"fixture.txt"`, records the acquisition error, and registers file cleanup only after successful acquisition.

**Predict:** what evidence distinguishes an actual close from merely claiming cleanup happened?

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCancelResource$' ./lessons/105-cancel-owned-resource
```

Start at the repository root. **The test binary runs with the lesson package directory as its working directory**, so the relative fixture path resolves there. Do not substitute root-level `go run`: it would not have the same fixture working directory or execute the assertions.

The accepted baseline passes, exit 0, empty stderr. Test-run marker excerpt:

```text
=== RUN   TestCancelResource
```

The ordering begins with these source extracts (separate portions of the worker):

```go
		defer wg.Done()
		defer close(out)
```

After successful acquisition, it registers:

```go
		defer func() {
			// This producer is the sole closer; retain actual cleanup evidence.
			result.closeCalls++
			result.closeErr = file.Close()
			var buffer [1]byte
			_, result.readErr = file.Read(buffer[:])
		}()
```

Reverse defer order yields this trace on cancellation: increment the close count, perform actual `file.Close()`, retain its error, attempt a read on the closed file, close output, then call `Done`. Only afterward can the controller's `Wait` return. The close result/count **and closed-read evidence precede both completion notification and the controller's post-join checks**.

[The test](../lessons/105-cancel-owned-resource/main_test.go) checks successful acquisition, received count 1, closed output, exactly one close call, nil close error, and `errors.Is(result.readErr, os.ErrClosed)`. A count alone establishes only that the counter changed. Keeping the actual error and checking the subsequent read gives concrete release evidence without treating platform-dependent error formatting as a contract. This is the ownership claim in [Goal 105](../goals/105-cancel-owned-resource.md).

If opening fails, there is no owned handle to close, so file cleanup is never registered. Output closure and `Done` still run. The controller's receive checks `ok` and can stop on closure; the test reports acquisition failure instead of pretending resource release was verified. Cancellation does not bypass acquisition: even when requested early, this source reaches its open before the communication select. Inspect these boundaries in [105's source](../lessons/105-cancel-owned-resource/main.go) against [the goal](../goals/105-cancel-owned-resource.md).

For the **disposable hypothetical edit**, change only `const receiveCount = 1` to `const receiveCount = 0`. Repeat the exact test. The accepted changed replay passes, exit 0: no item is received, but acquisition, single successful close, closed-read evidence, output closure, and joining remain required. Early abandonment removes communication demand, not ownership obligations.

## 4. Cancellation does not outrank another ready case

[106's source](../lessons/106-simultaneous-readiness/main.go) cancels **before launch** and creates capacity-one output. A single joined worker performs one select. [Goal 106](../goals/106-simultaneous-readiness.md) deliberately asks for an allowed result set.

Source extract:

```go
		select {
		case <-ctx.Done():
		case sendCh <- 7:
		}
```

**Predict:** with closed `Done` and empty capacity-one output, is sending 7 illegal because cancellation appears first?

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestReadySet$' ./lessons/106-simultaneous-readiness
```

This requires locally supported race instrumentation, including the platform/CGO/C compiler prerequisites established in the previous chapter. An instrumentation build failure is not an equivalent successful uninstrumented replay. The accepted run passes, exit 0, empty stderr, no race report. Test-run marker excerpt:

```text
=== RUN   TestReadySet
```

Both communications are ready: cancellation is receivable, and the buffer has space for 7 without a receiver. Select chooses among ready communications; case order gives no priority. Choosing cancellation leaves output empty after deferred closure. Choosing send leaves one buffered value; draining after joining yields `[7]`. [TestReadySet](../lessons/106-simultaneous-readiness/main_test.go) accepts **exactly empty or `[7]`**, as [106](../goals/106-simultaneous-readiness.md) requires. It does not print which occurred, require both in one run, or establish fairness or a distribution.

For the **disposable hypothetical edit**, replace only `sendCh := out` with `var sendCh chan int = nil`. Keep real `out` for closure and draining. Repeat the same race-enabled command. A nil send operand disables that case; cancellation is the only eligible communication, so the sequence must be empty. The accepted changed run passes without a race report, exit 0. The worker still closes its non-nil output before `Done`. Disabling a communication operand does not relinquish closure ownership.

## Comprehension checks

1. **Does `cancel()` make cleanup results safe to read immediately?** No. [104](../goals/104-cancel-blocked-send.md) uses [Wait after cancel](../lessons/104-cancel-blocked-send/main.go) to establish completion and order result reads. A request is not a join.
2. **Why register `Done` before file cleanup?** Defers execute in reverse order. [105's worker](../lessons/105-cancel-owned-resource/main.go) must retain close and closed-read evidence before notifying completion, as [Goal 105](../goals/105-cancel-owned-resource.md) requires.
3. **Is `[7]` a failure after pre-launch cancellation?** No. Both cases in [106's select](../lessons/106-simultaneous-readiness/main.go) are ready. [Its goal](../goals/106-simultaneous-readiness.md) permits empty or `[7]`; only the nil-send variant requires empty.
4. **Does any nonzero exit prove blocking or a race?** No. [104's assertions](../lessons/104-cancel-blocked-send/main_test.go) and [106's race-enabled specification](../goals/106-simultaneous-readiness.md) require interpreting the cause: compile failure or vet rejection can prevent tests running; assertion failure means an expectation failed; panic, timeout/blocking, and race reports are different evidence. None is interchangeable. These accepted baseline and changed replays all pass.

## Closing boundary: define requirements before composing

Cancellation, closure, cleanup, and joining have separate jobs. The next topic to consider is evidence-based structure choice and composition—not an automatic new implementation. [Goal 107](../goals/107-structure-evaluation.md) remains conditional and unimplemented: no justified structure experiment has been selected. [Goal 108](../goals/108-component-composition.md) also remains conditional and unimplemented; it requires an accepted 107 result and a separately reviewed composition protocol. Neither supplies a runnable continuation here. In particular, 106's ready set does not invent stricter admission or shutdown policy. First state the required contract; only then ask whether a new abstraction is warranted.
