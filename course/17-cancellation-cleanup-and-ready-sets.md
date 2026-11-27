# Chapter 17 — Cancellation, cleanup, and ready sets

[Course index](README.md) · Previous: [Mutexes, races, and the detector](16-mutexes-races-and-the-detector.md)

## Prerequisites: four different lifecycle questions

A mutex orders competing accesses while workers run; a join lets the caller proceed after work is finished. This chapter asks: **After asking a worker to stop, what tells you that it could stop, that it cleaned up, and that its results are safe to read?**

You should be able to follow a goroutine, an unbuffered send and receive, a buffered channel with room for a value, a closed-channel receive, a nil channel in `select`, and `WaitGroup.Add`, `Done`, and `Wait`. You'll also use file-open errors and the rule that deferred calls run in reverse registration order. No prior knowledge of `context` is needed.

Keep four questions separate: Has the controller asked the worker to stop? Can the worker leave its current communication? Has the worker released its resources and closed its output? Has the controller joined before reading the results? We'll start with [the signal alone](#1-a-cancellation-signal-is-not-completion), then add [an exit path and join](#2-give-an-unmatched-send-an-exit-path-then-join), [file cleanup](#3-cleanup-is-work-that-must-precede-completion), and [a second ready case](#4-cancellation-does-not-outrank-another-ready-case).

### Replay discipline

Use an installed **Go 1.27 or newer** and run commands from the repository root containing `go.mod`, including in your [practice copy](README.md#create-a-disposable-practice-checkout). Make alternatives only in that copy, use the same command and conditions for each comparison, and reset to the baseline before trying another alternative. The single-quoted test selectors work in a POSIX shell or PowerShell; for `cmd.exe`, see the [shell and test instructions](../OPERATORS-GUIDE.md#run-tests-that-actually-check-behavior).

The observations below come from recorded runs with Go 1.27.3; compare them with your own runs after making each prediction.

## 1. A cancellation signal is not completion

[`context.Background`](https://pkg.go.dev/context#Background) gives this program a root context with no deadline, values, or cancellation signal of its own. [`context.WithCancel`](https://pkg.go.dev/context#WithCancel) returns a derived `Context` (`ctx`) and a function (`cancel`, of type [`context.CancelFunc`](https://pkg.go.dev/context#CancelFunc)). The controller can call `cancel()` to request that work using `ctx` stop. Calling it more than once is safe. `defer cancel()` registers a call for when `main` returns; it does not call the function now.

[`Context.Done`](https://pkg.go.dev/context#Context) returns a receive-only channel. The signal is **closure**, not a value sent to one receiver: after closure, any receive from `Done` can proceed. `select` uses `default` only if no communication can proceed. Once `Done` is closed, `ctx.Err()` gives the reason. [`errors.Is`](https://pkg.go.dev/errors#Is) checks for the error `context.Canceled`, not for particular message text. There is no worker in this example.

[103-cancellation-signal/main.go](../lessons/103-cancellation-signal/main.go)

```go
func main() {
	// Background is the root; no values or deadlines are introduced.
	ctx, cancel := context.WithCancel(context.Background())
	// This controller owns cancellation; repeated calls are safe.
	defer cancel()

	// Cancellation closes Done and records a reason; it does not join work.
	// There are no workers here: this select observes only the signal.
	cancel()
	select {
	case <-ctx.Done():
		fmt.Println("cancelled", errors.Is(ctx.Err(), context.Canceled))
	default:
		fmt.Println("pending")
	}
}
```

**Predict:** With the explicit `cancel()` before `select`, which branch do you expect this program to take? What has to be true about `Done` at that instant for `default` to be skipped?

```sh
go run ./lessons/103-cancellation-signal/main.go
```

Recorded program stdout:

```text
cancelled true
```

The program exited successfully. This `WithCancel(Background())` implementation closes `Done` before the explicit call returns, so the receive was ready and the error matched `context.Canceled`. The general `Context` contract allows `Done` to close asynchronously after the cancel function returns. A receive from a closed `Done` establishes that cancellation has occurred. A `select` with `default` checks whether the signal is ready at that instant. A context that can never be canceled may return a nil `Done` channel.

To see the difference between registering a deferred call and calling now, move the explicit call past the observation. Leave the deferred call in place.

In [103-cancellation-signal/main.go](../lessons/103-cancellation-signal/main.go)

**Original region**

```go
	cancel()
	select {
	case <-ctx.Done():
		fmt.Println("cancelled", errors.Is(ctx.Err(), context.Canceled))
	default:
		fmt.Println("pending")
	}
```

**Replacement region**

```go
	select {
	case <-ctx.Done():
		fmt.Println("cancelled", errors.Is(ctx.Err(), context.Canceled))
	default:
		fmt.Println("pending")
	}
	cancel()
```

**Predict:** When the changed program reaches `select`, has either call to `cancel` executed? What line do you expect on stdout?

Repeat the same command. Recorded program stdout:

```text
pending
```

The program again exited successfully. Neither call had happened at the `select`, so `default` ran. Neither the later explicit call nor the deferred call can change that earlier observation. A cancel function does not wait for a worker to exit or close the worker's files and output channels. The next example adds a way out of a send and an explicit join.

## 2. Give an unmatched send an exit path, then join

`cancelProducer` returns a `producerResult`: `received` counts items, `closed` records whether a receive after draining found the channel closed, and `finished` records a write by the worker. The controller starts with `receiveCount` set to `1`, an unbuffered `out`, and a `finished` flag initially `false`. The worker offers `1`, then `2`. With an unbuffered channel, each `out <- item` needs a matching receive. Putting the send and `<-ctx.Done()` in the same `select` means cancellation can let the worker leave even when nobody is receiving. An ordinary blocking send outside the `select` would not observe that signal.

[104-cancel-blocked-send/main.go](../lessons/104-cancel-blocked-send/main.go)

```go
const receiveCount = 1

type producerResult struct {
	received int
	closed   bool
	finished bool
}

func cancelProducer() producerResult {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan int)
	var wg sync.WaitGroup
	var finished bool
```

[104-cancel-blocked-send/main.go](../lessons/104-cancel-blocked-send/main.go)

```go
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			// Only the producer closes its output, on either return path.
			close(out)
			finished = true
		}()
		for item := 1; item <= 2; item++ {
			select {
			case out <- item:
			case <-ctx.Done():
				return
			}
		}
	}()
```

The controller cancels before calling [`WaitGroup.Wait`](https://pkg.go.dev/sync#WaitGroup). Here, *joining* means waiting for the one registered worker to call `Done`. After the join, `for range out` receives any remaining values until the channel is closed and drained. In `_, ok := <-out`, `_` discards the value and `ok` is false for a closed, drained channel. The test compares the count against the same constant that controls the initial receives, and checks both Boolean fields. The `main` wrapper discards the result, so running it alone would not check these conditions.

[104-cancel-blocked-send/main.go](../lessons/104-cancel-blocked-send/main.go)

```go
	var result producerResult
	for i := 0; i < receiveCount; i++ {
		<-out
		result.received++
	}
	// No further receiver exists before Wait; cancellation releases the send.
	cancel()
	// CancelFunc requests exit; Wait establishes completion and safe reads.
	wg.Wait()
	result.finished = finished

	// Drain only after joining, so draining cannot enable another send.
	for range out {
		result.received++
	}
	_, ok := <-out
	result.closed = !ok
	return result
}
```

[104-cancel-blocked-send/main_test.go](../lessons/104-cancel-blocked-send/main_test.go)

```go
func TestCancelProducer(t *testing.T) {
	got := cancelProducer()
	if got.received != receiveCount {
		t.Errorf("received count = %d, want %d", got.received, receiveCount)
	}
	if !got.closed {
		t.Error("output is not closed after drain")
	}
	if !got.finished {
		t.Error("worker did not complete")
	}
}
```

**Predict:** After the controller receives item `1`, can the send of item `2` complete before `Wait` returns? What would let the worker exit if it reaches that second `select` before cancellation?

```sh
go test -v -count=1 -timeout=10s -run '^TestCancelProducer$' ./lessons/104-cancel-blocked-send
```

Recorded test-harness excerpt (duration omitted):

```text
=== RUN   TestCancelProducer
--- PASS: TestCancelProducer
```

There is no more receiver before the join, so the second send cannot complete. Whether the worker reaches its second `select` before or after the call to `cancel`, the cancellation receive gives it a way to return. Its later-registered defer closes `out` and writes `finished = true` before the earlier-registered `Done` runs. `Done` synchronizes with the return from `Wait` that it unblocks, so the controller can safely read the flag. Draining after the join cannot enable another send, and there are no queued values on this unbuffered channel. The pass means the test ran and checked a count of one, closed output, and a finished worker; those fields aren't printed by the program.

Now try abandoning the work before taking any item. The count expectation follows the same constant, so this one edit changes both the controller's initial receive demand and what the test expects.

In [104-cancel-blocked-send/main.go](../lessons/104-cancel-blocked-send/main.go)

**Original region**

```go
const receiveCount = 1
```

**Replacement region**

```go
const receiveCount = 0
```

**Predict:** With no initial receive, can even item `1` get through? Which two checks besides the count must still succeed?

Repeat the same test. Recorded test-harness excerpt (duration omitted):

```text
=== RUN   TestCancelProducer
--- PASS: TestCancelProducer
```

The test now checked a count of zero, closed output, and a finished worker. With no receiver before the join, cancellation is the only way past the first `select`. The experiment changes when the controller abandons this finite producer, not the worker's cleanup obligations.

## 3. Cleanup is work that must precede completion

This worker also owns a file. [`os.Open`](https://pkg.go.dev/os#Open) opens the read-only [fixture](../lessons/105-cancel-owned-resource/fixture.txt), whose content is `sample`. The relative name `fixture.txt` resolves to `lessons/105-cancel-owned-resource/fixture.txt` because [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages) runs the test binary in the package directory even though you launch the command from the repository root. A root-level `go run` would not use that working directory or run the assertions.

The result records the acquisition error, item count, output closure, number of close attempts, close error, and post-close read error. Only a successful open creates an owned handle. The worker registers `Done` and output closure before the open, and registers file cleanup only after a successful open. [`File.Close`](https://pkg.go.dev/os#File.Close) returns an error; the cleanup saves that result, then uses [`File.Read`](https://pkg.go.dev/os#File.Read) to probe the same handle. `var buffer [1]byte` makes a one-byte array, and `buffer[:]` gives `Read` a slice over that array. The byte count is discarded; the error is kept. `errors.Is` tests whether it matches [`os.ErrClosed`](https://pkg.go.dev/os#ErrClosed), including through a wrapper.

[105-cancel-owned-resource/main.go](../lessons/105-cancel-owned-resource/main.go)

```go
const receiveCount = 1

type resourceResult struct {
	received     int
	outputClosed bool
	openErr      error
	closeCalls   int
	closeErr     error
	readErr      error
}
```

[105-cancel-owned-resource/main.go](../lessons/105-cancel-owned-resource/main.go)

```go
	wg.Add(1)
	go func() {
		// Defers run in reverse order: cleanup and output closure precede Done.
		defer wg.Done()
		defer close(out)
		file, err := os.Open("fixture.txt")
		result.openErr = err
		if err != nil {
			// Failed acquisition creates no owned handle to close.
			return
		}
		defer func() {
			// This producer is the sole closer; retain actual cleanup evidence.
			result.closeCalls++
			result.closeErr = file.Close()
			var buffer [1]byte
			_, result.readErr = file.Read(buffer[:])
		}()
```

After registering file cleanup, the worker offers `1` and `2` with the same cancellable-send loop as before. The controller checks `ok` on its initial receive so an early closure, such as after a failed open, doesn't count as a received item. It requests cancellation, joins, then checks for closed output and returns the result. If opening failed, the test stops with the acquisition error rather than interpreting missing cleanup evidence as a successful release.

[105-cancel-owned-resource/main.go](../lessons/105-cancel-owned-resource/main.go)

```go
	for i := 0; i < receiveCount; i++ {
		if _, ok := <-out; !ok {
			break
		}
		result.received++
	}
	// Cancellation releases an unmatched send; it does not join the producer.
	cancel()
	wg.Wait()
	// Only after Wait may the controller inspect cleanup evidence and closure.
	_, ok := <-out
	result.outputClosed = !ok
	return result
}
```

[105-cancel-owned-resource/main_test.go](../lessons/105-cancel-owned-resource/main_test.go)

```go
func TestCancelResource(t *testing.T) {
	result := cancelResource()
	if result.openErr != nil {
		t.Fatalf("acquisition failed: %v", result.openErr)
	}
	if result.received != receiveCount {
		t.Errorf("received = %d, want %d", result.received, receiveCount)
	}
	if !result.outputClosed {
		t.Error("output is not closed")
	}
	if result.closeCalls != 1 {
		t.Errorf("close calls = %d, want 1", result.closeCalls)
	}
	if result.closeErr != nil {
		t.Errorf("close failed: %v", result.closeErr)
	}
	if !errors.Is(result.readErr, os.ErrClosed) {
		t.Errorf("post-close read error = %v, want os.ErrClosed", result.readErr)
	}
}
```

**Predict:** With `receiveCount` equal to `1` and the fixture present, which defers run between the worker leaving its send loop and the controller reading the result? What can the test learn from the read after `Close` that it can't learn from the counter alone?

```sh
go test -v -count=1 -timeout=10s -run '^TestCancelResource$' ./lessons/105-cancel-owned-resource
```

Recorded test-harness excerpt (duration omitted):

```text
=== RUN   TestCancelResource
--- PASS: TestCancelResource
```

The test verified a successful open, one item received, closed output, one close attempt, a nil close error, and a read error matching `os.ErrClosed`. The counter alone would only show that it was incremented. The close result and probe give evidence about the actual handle without depending on the wording of an error. In [reverse defer order](https://go.dev/ref/spec#Defer_statements), the worker saves the file evidence first, closes `out` second, and calls `Done` last. The join puts all of that before the controller's post-join checks. On open failure, only the output closure and `Done` run: there is no handle to close.

Try removing the initial receive while keeping the same fixture and test. The test's count expectation follows the constant; its resource checks do not change.

In [105-cancel-owned-resource/main.go](../lessons/105-cancel-owned-resource/main.go)

**Original region**

```go
const receiveCount = 1
```

**Replacement region**

```go
const receiveCount = 0
```

**Predict:** If the controller can cancel without taking an item, can cancellation skip the open in this implementation? Which resource checks should remain the same?

Repeat the same test. Recorded test-harness excerpt (duration omitted):

```text
=== RUN   TestCancelResource
--- PASS: TestCancelResource
```

The test accepted zero items and still verified the successful open, single successful close, closed-read error, and output closure. The open occurs before the worker reaches any cancellation check. Early abandonment removes the demand for an item, not the obligation to release an acquired handle and join the worker.

## 4. Cancellation does not outrank another ready case

A *ready set* is the set of communications that can proceed when a `select` chooses a case. `readySet` cancels the same kind of derived context as in the first lesson, this time before launching the worker. It makes `out` with capacity one and no initial items. `sendCh := out` copies the channel value, so both variables refer to the same channel, not two buffers. The single worker performs one `select` and owns closure of `out`. After joining the worker, the controller ranges over the output and uses `append` to collect each remaining value into `drained`, an initially nil `[]int` (a slice of integers with length zero). The function also returns `sendWasNil`, a Boolean recording whether the send operand was nil; the test uses it to choose the applicable assertions.

[106-simultaneous-readiness/main.go](../lessons/106-simultaneous-readiness/main.go)

```go
func readySet() (sendWasNil bool, drained []int) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cancel()

	out := make(chan int, 1)
	sendCh := out
	sendWasNil = sendCh == nil

	var workers sync.WaitGroup
	workers.Add(1)
	go func() {
		defer workers.Done()
		// The worker alone closes the real output, even if the send operand is nil.
		defer close(out)
		select {
		case <-ctx.Done():
		case sendCh <- 7:
		}
	}()
```

[106-simultaneous-readiness/main.go](../lessons/106-simultaneous-readiness/main.go)

```go
	// Cancellation requests abandonment; Wait establishes completion after cleanup.
	workers.Wait()
	for value := range out {
		drained = append(drained, value)
	}
	return sendWasNil, drained
}
```

[106-simultaneous-readiness/main_test.go](../lessons/106-simultaneous-readiness/main_test.go)

```go
func TestReadySet(t *testing.T) {
	sendWasNil, drained := readySet()
	if sendWasNil {
		if len(drained) != 0 {
			t.Fatalf("nil send operand: unexpected drained values %v", drained)
		}
		return
	}

	// A single observation must belong to the legal set, not exhibit both outcomes.
	if len(drained) == 0 {
		return
	}
	if len(drained) != 1 || drained[0] != 7 {
		t.Fatalf("ready send operand: unexpected drained values %v", drained)
	}
}
```

Use the [race-detector setup from the previous chapter](16-mutexes-races-and-the-detector.md) and the official [race detector requirements](https://go.dev/doc/articles/race_detector#Requirements): a supported platform, enabled cgo, and the required C toolchain. A build failure under `-race` is not a test result; dropping `-race` does not reproduce the instrumented run.

**Predict:** When `Done` is already closed and the buffer is empty, which cases can proceed? Does putting cancellation first rule out a drained slice containing `7`?

```sh
go test -race -v -count=1 -timeout=10s -run '^TestReadySet$' ./lessons/106-simultaneous-readiness
```

Recorded test-harness excerpt (duration omitted):

```text
=== RUN   TestReadySet
--- PASS: TestReadySet
```

This instrumented run passed without a race report. Both cases are ready: the closed `Done` can be received from, and the buffer can accept `7` without a receiver. The [Go spec on select statements](https://go.dev/ref/spec#Select_statements) says one ready communication is chosen by uniform pseudo-random selection; source order does not give cancellation priority. If the cancellation receive is chosen, there is nothing to drain. If the send is chosen, closure leaves the buffered `7` available to drain. The test accepts exactly an empty sequence or `[7]`. It doesn't print which occurred, require both, or demonstrate fairness or a distribution across runs.

Now change only the operand used for sending. `var sendCh chan int = nil` gives it the nil channel value. Unlike a closed channel, which is ready for a receive, a nil channel is never ready for communication. The worker still has the real, non-nil `out` to close, and the test already has a separate assertion for a nil send operand.

In [106-simultaneous-readiness/main.go](../lessons/106-simultaneous-readiness/main.go)

**Original region**

```go
	sendCh := out
```

**Replacement region**

```go
	var sendCh chan int = nil
```

**Predict:** With the send operand nil but the real output still open at launch, which case can proceed? What must the controller drain after joining?

Repeat the same race-enabled command. Recorded test-harness excerpt (duration omitted):

```text
=== RUN   TestReadySet
--- PASS: TestReadySet
```

The run passed without a race report. The only ready case was cancellation, and the test required an empty sequence. The worker still closed the real output before calling `Done`; otherwise the drain could block. Disabling a send did not transfer or remove closure ownership.

## Comprehension checks

1. In [the producer](../lessons/104-cancel-blocked-send/main.go), why can't the controller read `finished` safely just because it called `cancel()`? What makes the actual read safe?
2. In [the file worker](../lessons/105-cancel-owned-resource/main.go), why is `Done` deferred before file cleanup is registered? Why does the test check more than the close count?
3. In [the one-select worker](../lessons/106-simultaneous-readiness/main.go), is `[7]` a failure after pre-launch cancellation? What changes when the send operand is nil?
4. If a named test command exits nonzero, does that alone tell you whether the worker blocked or raced? What evidence would you look for?

**Answer 1.** Cancellation requests exit; it does not wait for the write. The worker writes `finished` before `Done`, and the controller reads it after `Wait` returns.

**Answer 2.** Defers run in reverse registration order, so the file evidence is saved and the output is closed before `Done` notifies the joiner. A counter cannot establish that `Close` succeeded or that the same handle now rejects reads as closed.

**Answer 3.** No. In the baseline the empty buffer makes the send ready alongside cancellation, so `[7]` and an empty sequence are both legal. A nil send operand removes the send from consideration, leaving only the empty sequence.

**Answer 4.** No. A compiler or vet diagnostic can prevent the test from running. A named `RUN` and assertion failure identify a test that ran and rejected its result. A timeout with blocked goroutine stacks and a race report with conflicting accesses are different kinds of evidence; the exit code alone doesn't identify either.

## Closing boundary: define requirements before composing

The previous chapter separated locking from joining. Now you can also separate the stop request, the worker's way out of communication, resource release, and the join that makes cleanup results safe to read. If a design requires that no item be accepted once cancellation has been requested, write that requirement down: this ready-set example doesn't provide it merely by listing the cancellation case first.

Use the same habit when choosing what to build next. For ordinary first-match search, the [retained benchmark evidence](13-generics-library-choice-and-benchmarks.md#retained-observations-not-a-new-winner) supports using `slices.Index`; a new structure needs a reason and an experiment, and combining it with concurrent workers needs a separate protocol. For optional next topics, see the [advanced-core teaching companion](../extensions/advanced-core/course/README.md).
