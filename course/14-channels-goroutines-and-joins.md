# Chapter 14 — Channels, goroutines, and joins

[Course index](README.md) · Previous: [Generics, library choice, and benchmarks](13-generics-library-choice-and-benchmarks.md) · Next: [Select, closure, and channel states](15-select-closure-and-channel-states.md)

## Prerequisites and the central distinction

**Central question: When a receive succeeds, what do you know happened, and what work might still be unfinished?** To answer it, separate three things: whether a send or receive can proceed, which channel it uses, and whether the task has finished. The previous chapter established what a search should return before measuring it. Here, establish what each test can prove before reading its result.

You should know assignment and value copying, `make`, function literals that capture surrounding variables, ordinary and deferred calls, and the difference between an `Example` output check and a `testing.T` assertion. You don't need generics or prior experience with concurrency.

Use installed **Go 1.27 or newer** and run commands from the repository root (the directory containing `go.mod`). Apply alternatives only in a [practice copy](README.md#create-a-disposable-practice-checkout), repeat the same command under the same conditions, and reset to the baseline between alternatives; when an alternative changes both code and its expectation, change them together in that copy and leave the baseline directives as written. Selector quotes work in POSIX shells and PowerShell; for `cmd.exe` see the [shell and test instructions](../OPERATORS-GUIDE.md#run-tests-that-actually-check-behavior).

The observations below were recorded with Go 1.27.3; compare your run with the relevant lines rather than the elapsed times.

## 1. Start with a channel, not concurrency

A **channel** carries values from a send to a receive. In the [Go specification's channel types](https://go.dev/ref/spec#Channel_types), `chan int` means a channel whose elements are integers. Here `make(chan int, 1)` creates an empty channel with a **buffer** that can hold one integer. In `ch <- 7`, the arrow points toward the channel: send `7`. In `n := <-ch`, the arrow points away from it: receive an integer and assign it to `n`. To **block** is to wait at an operation that cannot yet proceed.

[089-buffered-channel/main.go](../lessons/089-buffered-channel/main.go)

```go
func main() {
	// chan int carries integers; make creates a channel with one buffer slot.
	ch := make(chan int, 1)
	// The empty buffer lets this send complete before any receive.
	// An unbuffered channel would require a receiver ready to communicate.
	ch <- 7
	n := <-ch
	fmt.Println(n)
}
```

**Predict:** With nobody else receiving, can the send finish before the next line runs? What will `Println` receive?

```sh
go run ./lessons/089-buffered-channel/main.go
```

Observed program stdout:

```text
7
```

The send fills the empty slot and completes. The receive takes the `7` out, leaving the buffer empty, and `Println` gets the integer, not the channel. All of this runs in `main`'s single sequence of execution. See the spec's [send statements](https://go.dev/ref/spec#Send_statements) and [receive operator](https://go.dev/ref/spec#Receive_operator).

Now change the payload without changing the capacity:

In [089-buffered-channel/main.go](../lessons/089-buffered-channel/main.go)

**Original region**

```go
	ch <- 7
```

**Replacement region**

```go
	ch <- 8
```

**Predict:** Does the new integer change when either operation can proceed, or only what gets printed?

The same command exited successfully and printed:

```text
8
```

Only the payload changed. This order works because there is a free slot at the send; it doesn't show that a channel without storage would allow the same order.

## 2. Copying a channel value does not copy its buffer

`b := a` copies the channel value, not the underlying channel. Compare it with `make`, which creates a new channel. For a channel, the built-in [`len`](https://pkg.go.dev/builtin#len) counts elements currently queued, not the total number of slots. Here it is called after a send and before a receive, with no other activity on either channel.

[090-channel-reference/main.go](../lessons/090-channel-reference/main.go)

```go
func main() {
	// Copying a channel value preserves its identity. Each make(chan int, 1) creates a new channel.
	a := make(chan int, 1)
	b := a

	// The capacity-one buffer has room, so this send does not block.
	b <- 7
	// With no concurrent sends or receives, each len reports a stable queue length.
	fmt.Println(len(a), len(b))
	fmt.Println(<-b)
}
```

**Predict:** After sending through `b`, what lengths will the two names report, and what will the receive from `b` return?

```sh
go run ./lessons/090-channel-reference/main.go
```

Observed program stdout:

```text
1 1
7
```

The `1`s count the same queued integer. Assignment gave the program two names for values that refer to one channel, not two buffers.

Try allocating a channel for `b` instead:

In [090-channel-reference/main.go](../lessons/090-channel-reference/main.go)

**Original region**

```go
	b := a
```

**Replacement region**

```go
	b := make(chan int, 1)
```

**Predict:** Which counts change, if any? Does the receive still have an integer available?

The same command exited successfully and printed:

```text
0 1
7
```

This time `a` stays empty. Both the send and receive still use `b`, whose one slot is enough. These length checks explain a sequential trace; when other code can send or receive concurrently, a length is only a snapshot, not a promise that the next operation can proceed.

## 3. Launching is not waiting

A **goroutine** is an independently executing sequence of Go code. The [Go spec's `go` statement](https://go.dev/ref/spec#Go_statements) starts a function call in a new goroutine without waiting for the call to return. Here `func() { ... }` is a function literal; it captures the surrounding `ch`, so it uses the channel that `main` created. The final `()` supplies an empty argument list. With `go` in front, the call runs in a separate goroutine, which we'll call the **worker**. Concurrency lets the caller and worker make progress independently; it promises neither a particular execution order nor physical simultaneity.

[091-goroutine-launch/main.go](../lessons/091-goroutine-launch/main.go)

```go
func main() {
	ch := make(chan int, 1)
	// go starts the call concurrently; the worker only sends, then returns.
	go func() {
		ch <- 7
	}()

	// Receiving proves communication, not that the worker has returned.
	fmt.Println(<-ch)
}
```

The [`testing` package's Examples](https://pkg.go.dev/testing#hdr-Examples) treat the `Output:` comment as an expectation, not a note for the reader: the harness calls `Example`, captures what `main` prints, and compares it with the directive. In the test command, `-v` shows named test events, `-count=1` runs the check once without using a cached result, and `-timeout` bounds the test process. `-run '^Example$'` selects the exact name: `^` and `$` anchor the pattern at both ends. This command names the two files to test together. See [`go test` flags](https://pkg.go.dev/cmd/go#hdr-Testing_flags).

[091-goroutine-launch/main_test.go](../lessons/091-goroutine-launch/main_test.go)

```go
package main

func Example() {
	main()
	// Output:
	// 7
}
```

**Predict:** What value can `main` print whether it reaches the receive before or after the send? Does a matching output check require the worker to have returned?

```sh
go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/091-goroutine-launch/main.go ./lessons/091-goroutine-launch/main_test.go
```

Observed test-harness excerpt:

```text
=== RUN   Example
--- PASS: Example (0.00s)
```

The harness checked the captured line containing `7`; it didn't echo that line as standalone program output. If the worker sends first, the buffer holds the integer until `main` receives. If `main` reaches the empty receive first, it waits for the send. Neither path requires the worker to execute its return before `main` continues.

Try a different payload. In the practice copy, change the worker's send and the Example's corresponding expectation together:

In [091-goroutine-launch/main.go](../lessons/091-goroutine-launch/main.go)

**Original region**

```go
		ch <- 7
```

**Replacement region**

```go
		ch <- 8
```

In [091-goroutine-launch/main_test.go](../lessons/091-goroutine-launch/main_test.go)

**Original region**

```go
	// Output:
	// 7
```

**Replacement region**

```go
	// Output:
	// 8
```

**Predict:** What line will the same Example now check, and does changing that line give the test any new evidence about when the worker returns?

Observed test-harness excerpt on the same command:

```text
=== RUN   Example
--- PASS: Example (0.00s)
```

The checked line now contains `8`. The change tests the new payload, not the worker's return. The test timeout limits unexpected waiting; it doesn't serve as a completion check.

## 4. Remove storage: communication becomes a rendezvous

Omitting the capacity in `make(chan int)` gives an **unbuffered** channel: there is no slot where `7` can wait for a future receive. The transfer takes place when a sender and receiver can both participate. That meeting is a **rendezvous**. The worker still runs in a separate goroutine. The Example uses the one-line form of the same `Output:` directive.

[092-unbuffered-rendezvous/main.go](../lessons/092-unbuffered-rendezvous/main.go)

```go
func main() {
	// An unbuffered send needs a matching receiver for the transfer.
	values := make(chan int)
	go func() {
		values <- 7
	}()

	// Receipt establishes communication, not the worker's subsequent return.
	// The printed value alone reveals no scheduling order.
	fmt.Println(<-values)
}
```

[092-unbuffered-rendezvous/main_test.go](../lessons/092-unbuffered-rendezvous/main_test.go)

```go
package main

func Example() {
	main()
	// Output: 7
}
```

**Predict:** If the sender arrives first, where must it wait? If the receiver arrives first, where must it wait? Can either arrival order satisfy the Example?

```sh
go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/092-unbuffered-rendezvous/main.go ./lessons/092-unbuffered-rendezvous/main_test.go
```

Observed test-harness excerpt:

```text
=== RUN   Example
--- PASS: Example (0.00s)
```

In either order, the first goroutine to reach the channel operation waits until the other is ready. Once `7` transfers, both can continue, and the Example checks the captured line containing `7`. That line does not identify which arrived first or establish when the worker returned.

Give the channel one slot again, leaving the worker launch and Example unchanged:

In [092-unbuffered-rendezvous/main.go](../lessons/092-unbuffered-rendezvous/main.go)

**Original region**

```go
	values := make(chan int)
```

**Replacement region**

```go
	values := make(chan int, 1)
```

**Predict:** Can the send now complete before `main` reaches the receive? Would the Example detect that difference?

Observed test-harness excerpt on the same command:

```text
=== RUN   Example
--- PASS: Example (0.00s)
```

A free slot now suffices for the send, but the checked value is unchanged. Equal output doesn't mean the channel operations have the same conditions for proceeding. Keep the launch in both versions; you'll try the synchronous contrast in a bounded test below.

## 5. Join the task's remaining work

To **join** a task is to wait for its completion before proceeding. A [`sync.WaitGroup`](https://pkg.go.dev/sync#WaitGroup) counts outstanding tasks, starting at zero when declared with `var`. `Add(1)` registers one task *before* launch, so `Wait` can't mistake an unregistered task for no work. `Done()` subtracts one. The worker registers `defer wg.Done()` when it enters; the call to `Done` runs as the worker leaves the function, not when the `defer` is registered. The closure shares the same `wg` and `finished` variables as the caller. A WaitGroup must not be copied after first use.

Here `finished` starts at `0`, and the worker writes to it **after** sending. `Wait` blocks until the count is zero, or returns immediately if the task has already signaled completion. `completion` returns two integers, and `value, finished := completion()` binds those two results in the test. The omitted `main` just calls `completion` and discards its results; it prints nothing. This command tests the package directory rather than listing files.

[093-explicit-completion/main.go](../lessons/093-explicit-completion/main.go)

```go
func completion() (int, int) {
	values := make(chan int)
	finished := 0
	// A used WaitGroup must not be copied; the closure shares this one.
	var wg sync.WaitGroup
	// Register the task before launching it.
	wg.Add(1)
	go func() {
		defer wg.Done()
		values <- 7
		finished = 1
	}()

	// Receiving proves communication, not completion of post-send work.
	value := <-values
	// Done synchronizes before the Wait return it unblocks.
	wg.Wait()
	// Read shared state only after that completion boundary.
	return value, finished
}
```

[093-explicit-completion/main_test.go](../lessons/093-explicit-completion/main_test.go)

```go
package main

import "testing"

func TestCompletion(t *testing.T) {
	// completion waits before reading and returning the worker's state.
	value, finished := completion()
	if value != 7 {
		t.Fatalf("received value mismatch: got %d", value)
	}
	if finished != 1 {
		t.Fatalf("finished value mismatch: got %d", finished)
	}
}
```

**Predict:** If the caller reaches `Wait` before the worker changes `finished`, can the test still see the initial `0`? Which two values should its assertions observe?

```sh
go test -v -count=1 -timeout=10s -run '^TestCompletion$' ./lessons/093-explicit-completion
```

Observed test-harness excerpt:

```text
=== RUN   TestCompletion
--- PASS: TestCompletion (0.00s)
```

The assertions check the returned `7` and `1` separately. The send and receive match first. The caller may reach `Wait` before the assignment, but the worker assigns `1` before its deferred `Done`. The [contract for `Done`](https://pkg.go.dev/sync#WaitGroup.Done) says it synchronizes before the return of any `Wait` it unblocks. In terms of the [Go memory model](https://go.dev/ref/mem), that ordering is what lets the caller safely observe the write after `Wait`, regardless of which goroutine gets to its next line first.

Change the post-send assignment and its paired assertion together in the practice copy:

In [093-explicit-completion/main.go](../lessons/093-explicit-completion/main.go)

**Original region**

```go
		finished = 1
```

**Replacement region**

```go
		finished = 2
```

In [093-explicit-completion/main_test.go](../lessons/093-explicit-completion/main_test.go)

**Original region**

```go
	if finished != 1 {
```

**Replacement region**

```go
	if finished != 2 {
```

**Predict:** Which returned integer changes, and what keeps the caller from reading the old state?

Observed test-harness excerpt on the same command:

```text
=== RUN   TestCompletion
--- PASS: TestCompletion (0.00s)
```

The received integer stays `7`; the joined state is now `2`. Keep the read after `Wait`: receiving `7` doesn't order the worker's later write before that read. The join establishes that the tracked work has reached its completion signal, not the precise instant the runtime tears down the goroutine.

## 6. A blocked rendezvous is a reachability problem

This worker has no assignment after its send, but the caller still waits for its deferred `Done`. The test calls `rendezvous` directly and compares its return value with `want`; the omitted `main` would print that return value, but the test doesn't call it.

[094-bounded-blocking/main.go](../lessons/094-bounded-blocking/main.go)

```go
func rendezvous() int {
	values := make(chan int)
	var workers sync.WaitGroup
	// Register before launch; keep the used WaitGroup in place, not copied.
	workers.Add(1)
	go func() {
		defer workers.Done()
		values <- 7
	}()

	// An unbuffered transfer needs both participants; receipt is not a join.
	value := <-values
	workers.Wait() // Wait joins task completion signaled by the deferred Done.
	return value
}
```

[094-bounded-blocking/main_test.go](../lessons/094-bounded-blocking/main_test.go)

```go
package main

import "testing"

func TestRendezvous(t *testing.T) {
	got := rendezvous()
	want := 7
	if got != want {
		t.Fatalf("rendezvous() = %d, want %d", got, want)
	}
}
```

**Predict:** Where is the matching receive, and can the caller reach it even if the worker arrives at the send first? What must happen before the test can compare `got` and `want`?

```sh
go test -v -count=1 -timeout=2s -run '^TestRendezvous$' ./lessons/094-bounded-blocking
```

Observed test-harness excerpt:

```text
=== RUN   TestRendezvous
--- PASS: TestRendezvous (0.00s)
```

The caller and worker can reach their channel operations independently. The transfer lets the worker finish and signal `Done`; `Wait` can then return, and the test's equality check sees `7`.

Now remove only the separate launch. Without `go`, the function literal and its trailing `()` form an ordinary synchronous call: the caller enters the function and cannot reach the next statement until it returns. **Run this alternative only with the exact `TestRendezvous` command above, keeping `-timeout=2s`; do not substitute `go run`.** If needed, use a separate 60-second outer limit for the whole command, including the build. That outer limit alone tells you nothing about where the program blocked.

In [094-bounded-blocking/main.go](../lessons/094-bounded-blocking/main.go)

**Original region**

```go
	go func() {
```

**Replacement region**

```go
	func() {
```

**Predict:** Which operation must finish for the synchronous call to return? Can this same caller reach the operation that would let it finish? Will it get as far as `Wait` or the value assertion?

The recorded command exited 1. Its harness output included:

```text
=== RUN   TestRendezvous
panic: test timed out after 2s
```

The report listed `TestRendezvous` under `running tests:`. There was no `--- PASS: TestRendezvous` or `--- FAIL: TestRendezvous` completion marker; the output ended with the overall `FAIL`. In the stack, the goroutine marked `[chan send]` was in `rendezvous.func1`, called by `rendezvous`, called by `TestRendezvous`. Look for that relationship rather than matching goroutine numbers or file locations.

The test began executing, but the synchronous call stopped at `values <- 7`. The matching receive is *after* the call, so neither it nor `Wait` is reachable. The test harness's timeout panic ended the run; this wasn't a compile or vet failure, a failed value assertion, or a race diagnosis. If a replay reports a deadlock instead, look for the same blocked-send cause. After the failed process terminates, restore the baseline and rerun the bounded command. More time cannot make the receive reachable in the edited version.

## 7. Simplify task tracking, not its contract

This task needs no channel: it writes a shared integer, and the caller needs that value only after joining. `var result int` starts at zero. The baseline registers one task, launches it, and waits for its deferred `Done` before reading `result`. The omitted `main` discards the returned integer, so the evidence comes from the test's comparison, not from `main` printing anything.

[095-waitgroup-go/main.go](../lessons/095-waitgroup-go/main.go)

```go
func waitGroupResult() int {
	var wg sync.WaitGroup // A WaitGroup must not be copied after first use.
	var result int

	// Register before launch, so Wait cannot miss the task.
	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 7
	}()

	// Wait orders the caller's read after the tracked task's write.
	wg.Wait()
	return result
}
```

[095-waitgroup-go/main_test.go](../lessons/095-waitgroup-go/main_test.go)

```go
package main

import "testing"

func TestWaitGroupGo(t *testing.T) {
	// The computation waits before returning the shared result.
	got := waitGroupResult()
	want := 7
	if got != want {
		t.Fatalf("result = %d, want %d", got, want)
	}
}
```

**Predict:** If the caller gets to `Wait` before the worker assigns `result`, can it return the initial zero? What will the test check?

```sh
go test -v -count=1 -timeout=10s -run '^TestWaitGroupGo$' ./lessons/095-waitgroup-go
```

Observed test-harness excerpt:

```text
=== RUN   TestWaitGroupGo
--- PASS: TestWaitGroupGo (0.00s)
```

The test compares the joined result with `7`. The `Done`/`Wait` boundary is what allows the caller to read it after the assignment.

Now use [`WaitGroup.Go`](https://pkg.go.dev/sync#WaitGroup.Go). Unlike the `go` keyword, this is a method call: you pass it a function value, and the method starts that function in a new goroutine and tracks it as a task. When the function returns, the task is removed. On an empty group, call `Go` before `Wait`; still don't copy a used group. **The function passed to `Go` must not panic.** Keep the assignment, `Wait`, and assertion in place:

In [095-waitgroup-go/main.go](../lessons/095-waitgroup-go/main.go)

**Original region**

```go
	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 7
	}()
```

**Replacement region**

```go
	wg.Go(func() {
		result = 7
	})
```

**Predict:** What now signals that the assignment has finished? Does the result check need a different expectation?

Observed test-harness excerpt on the same command:

```text
=== RUN   TestWaitGroupGo
--- PASS: TestWaitGroupGo (0.00s)
```

The test still checks `7`. The task function's return synchronizes before the `Wait` return it unblocks. The helper replaces manual registration, launch, and `Done`; it does not replace the caller's join or introduce a need for a channel.

## Comprehension checks

1. **One buffer or two?** Why does allocating a new `b` change only the first output line in the channel-copy example?
2. **Transfer or completion?** In the explicit-completion example, why isn't receiving `7` enough to authorize an immediate read of `finished`?
3. **Delay or unreachable code?** What does the blocked stack in the synchronous rendezvous show that the timeout headline alone cannot show? Would a longer timeout fix it?
4. **Helper or join?** After switching to `wg.Go`, which responsibility does the caller still have before returning `result`?

**Answer 1.** The send and receive in the [channel-copy program](../lessons/090-channel-reference/main.go) both use `b`. It still has one slot and receives the same payload. Only the sharing changes: `a` stays empty, so the first line becomes `0 1`.

**Answer 2.** The [worker](../lessons/093-explicit-completion/main.go) writes `finished` after the send. The receive establishes the transfer, but not the later write. The worker signals `Done` after the write, and the caller reads only after `Wait` returns.

**Answer 3.** The `[chan send]` frame in `rendezvous.func1` is inside the synchronous call from [`rendezvous`](../lessons/094-bounded-blocking/main.go). Its matching receive is after that call. A longer timeout cannot move the caller past a send that needs that very receive.

**Answer 4.** The [caller](../lessons/095-waitgroup-go/main.go) still has to call `Wait` before reading and returning `result`. `Go` starts and tracks the task; it does not wait for it on the caller's behalf.

## Carry forward

The [completion example](../lessons/093-explicit-completion/main.go) joins because the caller needs work performed after a send. In [Select, closure, and channel states](15-select-closure-and-channel-states.md), you'll ask which communications are ready and how a reader knows a stream has ended. A close, a receive, or the end of a channel range doesn't by itself establish that the worker has returned. Keep asking which event orders the particular work you need to observe.
