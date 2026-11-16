# Chapter 15 — Select, closure, and channel states

[Course index](README.md) · Previous: [Channels, goroutines, and joins](14-channels-goroutines-and-joins.md) · Next: [Mutexes, races, and the detector](16-mutexes-races-and-the-detector.md)

## Prerequisites: separate readiness from completion

Bring three ideas from the previous chapter: channel values can refer to one shared communication object; buffered communication depends on available space or queued values; and a receive is not a join. You also need zero values, two-result assignment, `range`, deferred calls, and named `testing.T` tests. Goals 096–099 now add a different question: **what state makes this particular operation ready?**

The conceptual path is deliberate. [Goal 096](../goals/096-select-readiness.md) uses a [single-goroutine program](../lessons/096-select-readiness/main.go) to isolate readiness from scheduling. [Goal 097](../goals/097-producer-closure.md) introduces [producer-owned closure and a finite range](../lessons/097-producer-closure/main.go). [Goal 098](../goals/098-closed-receive.md) exposes [the receive presence flag](../lessons/098-closed-receive/main.go), and [Goal 099](../goals/099-nil-channel.md) contrasts [nil and closed channels](../lessons/099-nil-channel/main.go). Closing, draining, and joining will turn out to be three distinct events.

Use installed **Go 1.27 or newer**. All commands below start at the **repository root**, including when working in a disposable copy. `GOTOOLCHAIN=local` selects the installed toolchain instead of downloading one. This prefix is POSIX shell syntax; other shells need their equivalent environment-variable syntax.

Before each replay, predict the outcome. All controlled variants below are **disposable hypothetical edits**, never changes to the baseline. Repeat the same command in the disposable copy, inspect its exit status directly, and then rerun the unchanged baseline. The successful replays described here exit 0 with empty stderr. The finite `go run` programs need no external timeout; the producer experiment uses its accepted bounded test command.

## 1. A select asks what can proceed now

Read [Goal 096](../goals/096-select-readiness.md) and the [complete source](../lessons/096-select-readiness/main.go). The program first creates a capacity-one channel and sends 7 into it. It then reaches this source extract:

```go
	select {
	case ch <- 8:
		fmt.Println("sent")
	default:
		fmt.Println("full")
	}
```

**Predict:** is the send chosen because it appears before `default`, or is the buffer already full?

```sh
GOTOOLCHAIN=local go run ./lessons/096-select-readiness/main.go
```

Exact stdout:

```text
full
```

Trace the states rather than reading `select` as an ordinary conditional chain:

1. `make` creates one empty slot.
2. Sending 7 occupies that slot.
3. The select's send of 8 requires another free slot. None exists.
4. No communication case can proceed, so `default` executes. The attempted send does not enqueue 8.
5. The final drain removes the one queued value, 7.

`default` is not a timer and does not wait for a future opportunity. It is selected when no communication case is ready. Conversely, when a communication case is ready, `default` is not an alternative selected merely because of where it appears. These are language rules; this sequential example makes their consequence deterministic.

For the **disposable hypothetical edit**, change only `make(chan int, 1)` to `make(chan int, 2)`. Predict before repeating the exact command. The first send now leaves one free slot, so the select sends 8 and prints exactly:

```text
sent
```

This replay also exits 0. The unchanged drain handles both versions. Source extract:

```go
	queued := len(ch)
	for i := 0; i < queued; i++ {
		<-ch
	}
```

In the baseline, `queued` is 1; in the variant, it is 2. `len(ch)` counts queued elements, not capacity or future sends. The snapshot is safe as a bound here because **only this goroutine accesses the channel**. A concurrent consumer could change occupancy after a length check; this program does not establish `len` as a concurrent synchronization technique.

The important limit of [096's source](../lessons/096-select-readiness/main.go) and [specification](../goals/096-select-readiness.md) is that there is only one communication case. It does not experimentally compare two ready cases. Multiple ready cases do **not** acquire source-order priority, and this example supplies no fairness or scheduling evidence. Reason about readiness first, not textual position.

## 2. Closure ends the stream, not necessarily the task

[Goal 097](../goals/097-producer-closure.md), its [implementation](../lessons/097-producer-closure/main.go), and [TestProducerClosure](../lessons/097-producer-closure/main_test.go) add one producer. The capacity-two channel can hold its entire production of 1 and 2. Producer extract:

```go
	go func() {
		defer wg.Done()
		for value := 1; value <= productionCount; value++ {
			values <- value
		}
		// The sole producer owns closure; the receiver never closes this channel.
		close(values)
	}()
```

Closure is a statement about the stream: the producer has finished sending. The sole producer can establish that fact because its loop is finished before it closes the channel. The receiver does not own the production schedule and does not close this channel. This is the ownership arrangement of this program, not a multiple-producer closing policy.

**Predict:** will closing discard buffered values? Will a receiver's range need a separate sentinel integer to stop?

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestProducerClosure$' ./lessons/097-producer-closure
```

The test passes, asserting total 3 and count 2. Its harness includes this marker excerpt:

```text
=== RUN   TestProducerClosure
```

Confirm that the named test actually ran. A no-tests-matched success establishes nothing, and test durations are not portable expected output. `main` prints nothing; this test, rather than terminal output from `main`, observes the returned results.

Consider two legal traces. The producer might enqueue both values and close before the receiver runs. Alternatively, the receiver might consume 1 before the producer sends 2. In both traces, closing preserves every queued element. The receiver obtains 1 and 2 in send order; its next iteration ends the range once the channel is closed **and drained**. Closure is not an extra integer and does not contribute to the count.

Receiver and join extract:

```go
	for value := range values {
		total += value
		count++
	}
	// Range termination is not a join; Wait separately establishes task completion.
	wg.Wait()
	return total, count
```

The ordering matters. The producer closes before leaving its function; deferred `Done` runs on departure. The receiver can observe closure and finish its range before that deferred completion has occurred. `Wait` separately establishes the tracked task's completion. Stream exhaustion and task completion may be close together here, but they are not interchangeable contracts.

For the **disposable hypothetical edit**, change `productionCount` from 2 to 0 and change the test's expected total and count from 3 and 2 to 0 and 0. Keep the capacity, close, range, and join unchanged. Repeat the same bounded test command. It passes: the loop sends nothing, the producer still closes, the range executes zero iterations, and `Wait` still joins the producer.

Those paired expectation changes describe a new valid input case. Changing production alone would leave stale assertions; that would be an assertion failure, not evidence that closing an empty stream blocks. The baseline and controlled variant actually exercised here both pass. Neither requires a blocking experiment or a panic experiment.

## 3. A zero payload is still a real element

A range hides the receive's presence decision. [Goal 098](../goals/098-closed-receive.md) and its [program](../lessons/098-closed-receive/main.go) make it explicit. In a single goroutine, the program creates a capacity-one channel, sends integer 0, and closes it. First receive extract:

```go
	value, ok := <-ch
	fmt.Println(value, ok)
```

**Predict both lines before running:** if the integer is zero, how can the receiver distinguish the sent element from exhaustion?

```sh
GOTOOLCHAIN=local go run ./lessons/098-closed-receive/main.go
```

Exact stdout:

```text
0 true
0 false
```

At the first receive the channel is already closed, but still contains the sent 0. Receiving that actual element gives `ok == true`. At the second receive it is closed and empty, so the receive proceeds immediately with the element type's zero value and `ok == false`.

Thus `ok` does **not** simply answer “is this channel currently open?” It distinguishes an actual received element from a zero returned because the channel is closed and drained. Looking only at the integer loses that distinction. This also explains 097's range: buffered elements remain available after close, and exhaustion is not confused with receiving an integer zero.

For the **disposable hypothetical edit**, remove only the initial `ch <- 0`. Keep allocation, close, and both receives. Repeat the same command. Exact stdout becomes:

```text
0 false
0 false
```

Both receives now encounter the closed-and-drained state. The second receive does not block just because the first one already observed exhaustion. No worker exists in this specimen, so there is no separate task to join. Sends on closed channels and recovery are outside [098's scope](../goals/098-closed-receive.md); do not turn this receive experiment into a different failure experiment.

## 4. Nil disables communication; closed enables receive

[Goal 099](../goals/099-nil-channel.md) and its [source](../lessons/099-nil-channel/main.go) start with the channel type's zero value. Source extract:

```go
	var ch chan int
```

This declares a nil channel; it does not allocate an open channel or close one. Select extract:

```go
	select {
	case value, ok := <-ch:
		fmt.Println("received", value, ok)
	default:
		// With no ready communication, default runs: no blocking or spin loop.
		fmt.Println("default")
	}
```

**Predict:** does “no values available” mean an immediate `0 false`, or an operation that cannot proceed?

```sh
GOTOOLCHAIN=local go run ./lessons/099-nil-channel/main.go
```

Exact stdout:

```text
default
```

A nil channel's send and receive operations cannot proceed. Here its receive case is disabled, so `default` runs. Nothing is polled repeatedly: there is one select, no loop, and no waiting.

For the **disposable hypothetical edit**, replace only `var ch chan int` with a newly made channel followed immediately by closing it: use `ch := make(chan int)` and then `close(ch)`. Leave the select unchanged. Repeat the command; exact stdout is:

```text
received 0 false
```

The initialized, closed-and-drained channel has a ready receive. Therefore the communication case executes and `default` does not.

Use this comparison to consolidate [099's state distinction](../goals/099-nil-channel.md), illustrated by [its select](../lessons/099-nil-channel/main.go) and [098's buffered receives](../lessons/098-closed-receive/main.go):

| State at receive | Can the receive proceed? | Result when it proceeds |
| --- | --- | --- |
| Nil | No | No value delivered |
| Open, empty, with no matching sender | No | A later send could enable it |
| Buffered element available | Yes | That element, `true` |
| Closed and drained | Yes | Element type's zero, `false` |

Open-empty and nil can both leave a receive unready at this moment, but for different reasons. An open channel can subsequently accept communication. A nil channel has no communication object. Closed-and-drained is different again: it is ready, not disabled. These are semantic distinctions, not observations about which goroutine happens to run fastest. This chapter does not run direct nil blocking or nil-close experiments.

## Comprehension checks

1. **Why does increasing capacity in 096 change the printed branch?** In [the program](../lessons/096-select-readiness/main.go), the initial send occupies one slot. [Goal 096](../goals/096-select-readiness.md) changes only total space: capacity two leaves room for 8. Source order never supplies that space.
2. **Can 097 return immediately after range without its explicit join?** That would remove a separate guarantee. [The producer](../lessons/097-producer-closure/main.go) closes before deferred `Done`; range can finish in between. [Goal 097](../goals/097-producer-closure.md) deliberately requires joining as well as draining.
3. **Does `0 true` prove the channel is still open?** No. [098 closes before either receive](../lessons/098-closed-receive/main.go). [Goal 098](../goals/098-closed-receive.md) establishes that `true` identifies a real buffered element, even when its value is zero and the channel is already closed.
4. **Why doesn't 099's closed variant select `default`?** [Its receive case](../lessons/099-nil-channel/main.go) becomes ready after the controlled initialization change. Under [Goal 099's rule](../goals/099-nil-channel.md), closed-and-drained yields zero and false immediately; only the nil baseline disables that case.

## Carry forward

Keep four questions separate: which operation is ready, whether a payload was actually received, who owns stream closure, and whether the producing task has completed. The [joined producer](../lessons/097-producer-closure/main.go) and [Goal 097](../goals/097-producer-closure.md) are the bridge to the next chapter: observing a stream event is not a substitute for the synchronization contract needed before reading shared state. These successful replays establish readiness and termination behavior—not a race diagnosis, a fairness guarantee, or source-order priority among multiple ready cases.
