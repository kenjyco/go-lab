# Chapter 15 — Select, closure, and channel states

[Course index](README.md) · Previous: [Channels, goroutines, and joins](14-channels-goroutines-and-joins.md) · Next: [Mutexes, races, and the detector](16-mutexes-races-and-the-detector.md)

## Prerequisites: separate readiness from completion

Last chapter, you used `Wait` to join a worker because receiving one value didn't tell you whether the worker had finished. Here the central question is: **given a channel's state, which operation can proceed now, and what does that operation tell you about the stream or the worker?** An operation is *ready* if it can proceed without waiting.

Bring the previous chapter's channel basics: variables can refer to the same channel, a buffer has a fixed capacity, and a goroutine can signal completion through a `sync.WaitGroup`. You should also be comfortable with zero values, `:=` and `=`, `for` loops, deferred calls, and reading a named `testing.T` test. We'll introduce the channel-specific forms of `select`, `range`, and two-result receive where they first appear.

Use installed **Go 1.27 or newer** and run commands from the repository root (the directory containing `go.mod`). Apply alternatives only in a [disposable practice copy](README.md#create-a-disposable-practice-checkout), run the same command from that copy's root, and restore the baseline before moving to another alternative. The quoted test selector works as written in a POSIX shell or PowerShell; for Windows `cmd`, see the [shell and test instructions](../OPERATORS-GUIDE.md#run-tests-that-actually-check-behavior).

The outputs and test excerpts below are historical observations from Go 1.27.3; compare them with what you see after making your predictions.

## 1. A select asks what can proceed now

A [`select` statement](https://go.dev/ref/spec#Select_statements) chooses one channel operation from its `case` clauses. A send case such as `case ch <- 8:` must be able to send before its body can run. If no communication can proceed, `select` takes `default` if present; without `default`, it waits. `default` is neither a timer nor a competing choice when a communication case is ready.

This program has just one goroutine accessing `ch`. `make(chan int, 1)` gives it one buffer slot, and the send of `7` happens before the `select` tries to send `8`.

[096-select-readiness/main.go](../lessons/096-select-readiness/main.go)

```go
func main() {
	ch := make(chan int, 1)
	ch <- 7

	// Default is eligible only when no communication case can proceed.
	select {
	case ch <- 8:
		fmt.Println("sent")
	default:
		fmt.Println("full")
	}
```

After the branch, the program drains the buffer without printing its contents. For a channel, [`len(ch)`](https://go.dev/ref/spec#Length_and_capacity) counts elements currently queued, not slots or future sends. A bare `<-ch` receives a value and discards it; the loop does that once for each element counted in `queued`.

[096-select-readiness/main.go](../lessons/096-select-readiness/main.go)

```go
	// len counts queued values. Only this goroutine accesses the channel,
	// so this snapshot bounds a stable drain for either capacity.
	queued := len(ch)
	for i := 0; i < queued; i++ {
		<-ch
	}
```

**Predict:** When the `select` is reached, is there room for `8`? Which branch will print, and what will the drain remove?

```sh
go run ./lessons/096-select-readiness/main.go
```

Observed program stdout:

```text
full
```

The send of `7` occupies the only slot. The send case can't proceed, so `default` runs without enqueuing `8`. The drain counts and removes just `7`.

Now give the same program one extra buffer slot, leaving the first send and the drain alone.

In [096-select-readiness/main.go](../lessons/096-select-readiness/main.go)

**Original region**

```go
	ch := make(chan int, 1)
```

**Replacement region**

```go
	ch := make(chan int, 2)
```

**Predict:** After the send of `7`, which case can run now? How many receives will the drain perform? Rerun the same command and compare.

Observed program stdout with the edit:

```text
sent
```

The second slot lets the send case enqueue `8`; the loop drains `7` and `8`. The length snapshot works here because nothing else accesses the channel. With concurrent senders or receivers, occupancy can change after a length check; `len` isn't a substitute for synchronization. This example has only one communication case. The spec says a choice among multiple ready communications is uniform pseudo-random, not ordered by source position. This run tells us nothing about scheduling or fairness over repeated choices.

## 2. Closure ends the stream, not necessarily the task

The next program has one producer and one consumer. `productionCount` is `2`, so the producer's loop sends `1` and then `2`. The buffer has two slots, enough to hold both even if the consumer hasn't started receiving. The function header names the two `int` results, `total` and `count`, which start at zero. `wg.Add(1)` registers one task before `go func() { ... }()` starts it, and `defer wg.Done()` registers a completion signal to run when that function returns.

The built-in [`close(values)`](https://go.dev/ref/spec#Close) marks the end of sends on `values`. The sole producer owns closure here: it knows its send loop is finished. The receiver doesn't close the channel. This arrangement doesn't tell you how to coordinate closing with multiple producers.

[097-producer-closure/main.go](../lessons/097-producer-closure/main.go)

```go
const productionCount = 2

func producerClosure() (total, count int) {
	values := make(chan int, 2)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for value := 1; value <= productionCount; value++ {
			values <- value
		}
		// The sole producer owns closure; the receiver never closes this channel.
		close(values)
	}()
```

[`for value := range values`](https://go.dev/ref/spec#For_range) receives successive elements from the channel and runs the loop body for each one. It can wait if the channel is open and no element is available; closure gives it a way to detect the end without reserving an integer as a stop signal. After the loop, [`wg.Wait()`](https://pkg.go.dev/sync#WaitGroup.Wait) waits for the registered task to signal completion.

[097-producer-closure/main.go](../lessons/097-producer-closure/main.go)

```go
	// Closing preserves buffered values; range ends only after closure and drain.
	for value := range values {
		total += value
		count++
	}
	// Range termination is not a join; Wait separately establishes task completion.
	wg.Wait()
	return total, count
}
```

The program's `main` calls the function and ignores its results; it prints nothing. The test calls the same function and checks both results. `t.Errorf` records a test failure if a result differs from its expected value, so a correct sum alone isn't enough.

[097-producer-closure/main_test.go](../lessons/097-producer-closure/main_test.go)

```go
package main

import "testing"

func TestProducerClosure(t *testing.T) {
	total, count := producerClosure()
	if total != 3 {
		t.Errorf("total mismatch: got %d", total)
	}
	if count != 2 {
		t.Errorf("count mismatch: got %d", count)
	}
}
```

The command selects just `TestProducerClosure` with the anchored `-run` pattern. `-v` shows the named test, `-count=1` runs it without reusing a cached result, and `-timeout=10s` bounds the test run.

**Predict:** Suppose the producer closes the channel before the consumer receives anything. What total and count should the function return? Does the range need another integer to tell it to stop?

```sh
go test -v -count=1 -timeout=10s -run '^TestProducerClosure$' ./lessons/097-producer-closure
```

Observed test-harness markers (the duration is omitted):

```text
=== RUN   TestProducerClosure
--- PASS: TestProducerClosure
```

The named test ran and both checks held: total `3`, count `2`. The consumer might receive `1` before `2` is sent, or both values might be queued at close. Either way, close preserves queued elements, and the consumer receives them in send order. The range ends when the channel is **closed and drained**—no queued elements remain. Closure isn't itself an element.

The producer closes before its deferred `Done` runs. The consumer can therefore leave the range before the completion signal. `Wait` supplies the separate join here: it confirms the signal has happened before returning the results. The test checks the results, not which goroutine ran first.

Try the same protocol with an empty stream. Apply both replacements together in the practice copy: the input changes in the producer and the corresponding expectations change in the test.

In [097-producer-closure/main.go](../lessons/097-producer-closure/main.go)

**Original region**

```go
const productionCount = 2
```

**Replacement region**

```go
const productionCount = 0
```

In [097-producer-closure/main_test.go](../lessons/097-producer-closure/main_test.go)

**Original region**

```go
	if total != 3 {
		t.Errorf("total mismatch: got %d", total)
	}
	if count != 2 {
```

**Replacement region**

```go
	if total != 0 {
		t.Errorf("total mismatch: got %d", total)
	}
	if count != 0 {
```

**Predict:** With no values to send, what lets the range stop? What results should the test see, and is the join still needed to establish task completion? Use the same bounded test command.

Observed test-harness markers (the duration is omitted):

```text
=== RUN   TestProducerClosure
--- PASS: TestProducerClosure
```

The send loop never runs. The producer still closes the channel, so the consumer's range executes zero iterations, leaving total and count at `0` and `0`. The consumer still joins through `Wait`. Editing only production would leave the old expectations and fail the assertions; that would not show that closing an empty stream blocks. Neither run is a blocking or panic experiment.

## 3. A zero payload is still a real element

Channel range handles the end-of-stream decision for you. A [two-result receive](https://go.dev/ref/spec#Receive_operator), `value, ok := <-ch`, exposes it: `value` is an `int` here, and the Boolean `ok` tells you whether you received an actual element. At the second receive, `value, ok = <-ch` assigns to the same variables instead of declaring new ones.

This program uses one goroutine and a one-slot buffer, so it can send `0` before it reaches either receive. It closes the channel between the send and the receives; there is no worker to join.

[098-closed-receive/main.go](../lessons/098-closed-receive/main.go)

```go
func main() {
	// Capacity one lets this goroutine send before receiving; no worker needs joining.
	ch := make(chan int, 1)
	ch <- 0
	close(ch)

	// Closing preserves buffered values: ok reports an actual element, even zero.
	value, ok := <-ch
	fmt.Println(value, ok)

	// Use ok to distinguish an element from the zero value returned after exhaustion.
	value, ok = <-ch
	fmt.Println(value, ok)
}
```

**Predict:** What pair will each `Println` print? Can the integer alone tell you which receive got the element the program sent?

```sh
go run ./lessons/098-closed-receive/main.go
```

Observed program stdout:

```text
0 true
0 false
```

The first receive takes the queued `0`, a real element even though the channel is already closed. For the second receive the channel is closed and empty, so the receive returns immediately with `0`, the zero value of `int`, and `false`. `ok` reports the presence of an element, not whether the channel is open. That's also why ranging over a channel doesn't mistake a sent zero for the end of the stream.

Now remove the initial send while keeping the close and both receives.

In [098-closed-receive/main.go](../lessons/098-closed-receive/main.go)

**Original region**

```go
	ch <- 0
	close(ch)
```

**Replacement region**

```go
	close(ch)
```

**Predict:** Will the second receive wait once the first has already observed exhaustion? What will the two pairs be? Rerun the same command.

Observed program stdout with the edit:

```text
0 false
0 false
```

Both receives find the same closed-and-drained state. Observing exhaustion doesn't consume it or make the next receive wait. Keep this a receive experiment: sending on a closed channel panics, and neither that panic nor recovery is part of this replay.

## 4. Nil disables communication; closed enables receive

`var ch chan int` declares a channel variable without allocating a channel. Its [zero value](https://go.dev/ref/spec#The_zero_value) is `nil`: there is no communication object for a send or receive to use. That isn't the same as using `make(chan int)` to allocate an open, unbuffered channel. The program puts the two-result receive directly in a `select` case; its `value` and `ok` are available inside that case's body.

[099-nil-channel/main.go](../lessons/099-nil-channel/main.go)

```go
func main() {
	// A channel's zero value is nil; neither send nor receive can proceed.
	var ch chan int

	select {
	case value, ok := <-ch:
		fmt.Println("received", value, ok)
	default:
		fmt.Println("default")
	}
}
```

**Predict:** Does the lack of a queued value here make the receive ready with `0 false`, or does the `select` take another branch?

```sh
go run ./lessons/099-nil-channel/main.go
```

Observed program stdout:

```text
default
```

A receive on a nil channel cannot proceed, so the only communication case is disabled and `default` runs. This is one decision, not repeated polling: there's no loop.

Now compare that nil channel with a newly allocated channel closed before any sends. Closing the allocated channel doesn't require a matching sender or receiver. Leave the `select` unchanged.

In [099-nil-channel/main.go](../lessons/099-nil-channel/main.go)

**Original region**

```go
	var ch chan int
```

**Replacement region**

```go
	ch := make(chan int)
	close(ch)
```

**Predict:** Both versions start the `select` with no queued elements. Does the receive become ready in this version, and which line should print? Rerun the same command and compare.

Observed program stdout with the edit:

```text
received 0 false
```

The channel now exists and is closed and drained. Its receive is ready, so `default` isn't eligible.

Compare the [nil-channel select](../lessons/099-nil-channel/main.go) with the [buffered receives](../lessons/098-closed-receive/main.go):

| State at receive | Can the receive proceed? | Result when it proceeds |
| --- | --- | --- |
| Nil | No | No value delivered |
| Open, empty, with no matching sender | No | A later send could enable it |
| Buffered element available | Yes | That element, `true` |
| Closed and drained | Yes | Element type's zero, `false` |

An open, empty channel can become ready when a sender participates. A nil channel has no object on which communication can take place. A closed-and-drained channel is ready to report exhaustion immediately. These are rules about channel state, not claims about which goroutine runs fastest. Keep the `default` in the nil replay; this chapter doesn't test direct nil blocking or closing a nil channel.

## Comprehension checks

1. In the send example, why does changing capacity but leaving the order of statements alone change the selected branch?
2. In the producer example, what guarantee would be lost if the consumer returned as soon as the range ended?
3. In the two-result receive example, does `0 true` prove that the channel is still open?
4. In the last example, neither version has a queued element. Why can only one version take the receive case?

**Answer 1.** The send of `7` occupies one slot in both versions. Only the capacity-two version has space left for `8`, so only there is the send case ready.

**Answer 2.** The consumer would no longer wait for the producer's `Done`. Closure can end the range before the producer's deferred completion signal runs.

**Answer 3.** No. The channel is already closed at both receives. `true` means the first receive took the actual buffered element, whose payload was `0`.

**Answer 4.** The nil channel cannot perform a receive at all. The allocated, closed-and-drained channel can immediately report exhaustion with `0 false`.

## Carry forward

Ask four separate questions: Which operation is ready? Did a receive deliver an element? Who knows when to close the stream? What establishes task completion? The [joined producer](../lessons/097-producer-closure/main.go) separates the last two: the end of a stream isn't a substitute for waiting on the work you need done. In [Mutexes, races, and the detector](16-mutexes-races-and-the-detector.md), you'll use that distinction again: protecting shared state and waiting for workers solve different problems. These runs explain channel readiness and termination, not race freedom, fairness, or priority among ready cases.
