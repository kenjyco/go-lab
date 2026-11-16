# Chapter 14 — Channels, goroutines, and joins

[Course index](README.md) · Previous: [Generics, library choice, and benchmarks](13-generics-library-choice-and-benchmarks.md) · Next: [Select, closure, and channel states](15-select-closure-and-channel-states.md)

## Prerequisites and the central distinction

You need assignment and value copying, `make`, function literals and captured variables, ordinary calls, deferred calls, and the difference between an `Example` output check and a `testing.T` assertion. Chapter 13's experimental discipline carries forward: predict first, change one mechanism, and distinguish what an observation proves from what it merely suggests. Generics are not needed here.

Goals 089–095 separate three questions: **Can this communication proceed? Which channel do these values refer to? Has the task completed?** A buffer answers part of the first question; assignment answers the second; an explicit completion contract answers the third. Receiving a number is not automatically a join.

Use installed **Go 1.27 or newer**. Every command below starts at the **repository root**, including in a disposable copy. `GOTOOLCHAIN=local` selects the installed toolchain rather than downloading one. This prefix is POSIX shell syntax; other shells require their own environment-variable syntax.

All controlled variants are **disposable hypothetical edits**: change only a disposable copy, repeat the exact relevant command, inspect the exit status directly, then rerun the unchanged baseline. Successful replays here exit 0 with empty stderr. Test durations vary; confirm the named test actually ran, rather than accepting a no-tests-matched success. Finite sequential `go run` examples need no external timeout. The blocking experiment uses only its named, bounded test.

## 1. Start with a channel, not concurrency

Read [Goal 089](../goals/089-buffered-channel.md) and its [complete program](../lessons/089-buffered-channel/main.go). `chan int` is a channel type whose elements are integers. `make` creates an initialized channel; its second argument sets the buffer capacity. `ch <- 7` sends, while `<-ch` receives a value.

Program extracts:

```go
	ch := make(chan int, 1)
```

```go
	ch <- 7
	// Receive the buffered value in the same goroutine; no helper is needed.
	n := <-ch
	fmt.Println(n)
```

**Predict before running:** does a channel require a helper goroutine here?

```sh
GOTOOLCHAIN=local go run ./lessons/089-buffered-channel/main.go
```

Exact stdout:

```text
7
```

Trace the buffer occupancy: allocation creates an empty buffer with one slot; the send fills that slot and completes; the receive removes 7 and empties the buffer; printing receives the ordinary integer result. All of this happens in `main`'s goroutine. Buffering permits this sequential order because a send can proceed when space is available and a receive can proceed when a value is available.

The controlled edit changes only the sent value from 7 to 8. Predict `8\n`, then repeat the command in the disposable copy: it exits 0 with that output. This changes the payload, not readiness. The result does **not** establish that sequential send-then-receive works for an unbuffered channel; capacity is doing essential work.

## 2. Copying a channel value does not copy its buffer

[Goal 090](../goals/090-channel-reference.md) and its [program](../lessons/090-channel-reference/main.go) distinguish assignment from allocation. Extract:

```go
	a := make(chan int, 1)
	b := a
```

The two bindings contain copied channel values referring to **one communication object**. Sending through `b` changes the queue observed through either binding. This is ordinary by-value assignment, not a special pass-by-reference rule and not allocation of a second queue.

**Predict:** after the send through `b`, what will both lengths report?

```sh
GOTOOLCHAIN=local go run ./lessons/090-channel-reference/main.go
```

Exact stdout:

```text
1 1
7
```

The controlled edit changes only `b := a` to `b := make(chan int, 1)`. Leave the send, both length observations, and the receive from `b` unchanged. Predict this exact stdout:

```text
0 1
7
```

The replay exits 0 with that result. Now there are two objects: `a` remains empty, while `b` has space for its send and contains 7 before its receive. Neither version blocks. Length is useful here because no concurrent activity can change occupancy between observations; do not promote this sequential observation into a concurrent coordination protocol.

## 3. Launching is not waiting

[Goal 091](../goals/091-goroutine-launch.md), its [program](../lessons/091-goroutine-launch/main.go), and its [Example](../lessons/091-goroutine-launch/main_test.go) introduce a new thread of control without changing the familiar capacity-one channel. Extract:

```go
	go func() {
		ch <- 7
	}()
```

The function literal captures `ch`. The final parentheses invoke it; `go` starts that call in another goroutine instead of waiting for the call to finish. Concurrency does not promise that two instructions run physically simultaneously, nor does source order specify which goroutine next gets execution time.

**Predict:** the Example checks `7\n`, but does that prove the worker returned?

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/091-goroutine-launch/main.go ./lessons/091-goroutine-launch/main_test.go
```

It passes. Harness marker excerpt:

```text
=== RUN   Example
```

A successful Example checks its captured output; it does not normally echo the program's `7` as a separate output line. The controlled edit changes only the worker's send to 8 and the Example expectation to 8. The same command passes, checking `8\n`.

Two schedules explain the same baseline result. The worker might send into the buffer before `main` reaches the receive. Or `main` might reach an empty receive and wait until the worker sends. Either way, receipt proves communication occurred. It does **not** prove the worker has executed its return: the receiver may continue while the worker still has that step remaining. There is no post-send work here, but there is also no join. The 5s test timeout bounds unexpected blocking, not task completion.

## 4. Remove storage: communication becomes a rendezvous

Read [Goal 092](../goals/092-unbuffered-rendezvous.md), its [program](../lessons/092-unbuffered-rendezvous/main.go), and [Example](../lessons/092-unbuffered-rendezvous/main_test.go). It uses `values := make(chan int)`: omitted capacity means an **unbuffered** channel. There is no queue slot in which the send can finish independently of a receiver.

**Predict:** with the worker still launched using `go`, the Example checks `7\n` and passes.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/092-unbuffered-rendezvous/main.go ./lessons/092-unbuffered-rendezvous/main_test.go
```

The prediction holds. Trace either arrival order: if the sender arrives first, it waits for a receiver; if the receiver arrives first, it waits for a sender. When both participate, 7 transfers. Each goroutine can then continue. This matching transfer is the rendezvous.

The controlled edit changes only `make(chan int)` to `make(chan int, 1)`. Predict the same output and pass, then repeat the command. It passes, but the reason a send can proceed has changed: a free buffer slot can now suffice. Equal output does not imply equal synchronization or reveal scheduling order. Even the unbuffered receive does not establish the sender's subsequent return. Keep the worker launch in both versions; the blocked-call contrast comes after explicit completion.

## 5. Join the task's remaining work

[Goal 093](../goals/093-explicit-completion.md), [completion](../lessons/093-explicit-completion/main.go), and [TestCompletion](../lessons/093-explicit-completion/main_test.go) make the distinction observable. The worker now writes shared state **after** sending. Extract:

```go
	wg.Add(1)
	go func() {
		defer wg.Done()
		values <- 7
		finished = 1
	}()
```

`sync.WaitGroup` tracks outstanding tasks. Its zero value is usable. `Add(1)` registers one task **before launch**; otherwise an early `Wait` could see no registered task. The deferred `Done` decrements the counter when the worker leaves. Do not copy a WaitGroup after first use: the closure shares this group, not an independent copy.

Caller extract:

```go
	value := <-values
	// Done synchronizes before the Wait return it unblocks.
	wg.Wait()
	// Read shared state only after that completion boundary.
	return value, finished
```

**Predict:** the result is value 7 and finished 1; this program's `main` is silent, so use its test.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCompletion$' ./lessons/093-explicit-completion
```

The test passes. Work through the boundary carefully:

1. The unbuffered send matches the caller's receive.
2. After receiving, the caller can reach `Wait` before or after the worker assigns `finished`.
3. The worker assigns 1, then executes deferred `Done`.
4. `Wait` returns only when the task count is zero; the caller then reads `finished`.

The library contract says `Done` synchronizes before the return of the `Wait` it unblocks. Together with the worker's sequential ordering, this makes the post-send write visible to the later read. The contract—not a fast run or a guessed schedule—supports the assertion.

For the controlled edit, change only the post-send assignment to `finished = 2` and its paired test expectation to 2. Keep the read after `Wait`. The same command passes. Do not remove `Wait` as an experiment here: receipt orders communication, not this later write. The lesson establishes task completion through the `Wait`/`Done` arrangement, not an assertion about the exact instant the runtime destroys a goroutine.

## 6. A blocked rendezvous is a reachability problem

[Goal 094](../goals/094-bounded-blocking.md), [rendezvous](../lessons/094-bounded-blocking/main.go), and [TestRendezvous](../lessons/094-bounded-blocking/main_test.go) retain explicit registration, unbuffered communication, and a join.

**Predict baseline:** the sender and receiver can meet, the deferred `Done` permits `Wait` to return, and the assertion sees 7.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=2s -run '^TestRendezvous$' ./lessons/094-bounded-blocking
```

The named test passes, exit 0. Now make the disposable hypothetical edit: remove **only** `go` from the worker invocation, leaving an ordinary immediately invoked function literal. Repeat **that exact command**, retaining the 2s timeout; do not substitute `go run`.

Predict the execution path before observing:

- The caller enters the function literal synchronously.
- It reaches `values <- 7` on an unbuffered channel.
- No receiver is ready. The matching receive is later in this same caller's path, after the call returns.
- The call cannot return until the send completes. Thus neither that receive nor `Wait` is reachable.

The observed command exits 1 under the test timeout. Its diagnostic identifies `TestRendezvous` as unfinished and a **channel-send-blocked** goroutine in `rendezvous.func1`, called synchronously by `rendezvous`, then by `TestRendezvous`. Inspect that stack relationship, not just the timeout headline. Goroutine numbers, addresses, paths, and durations are not portable exact output. A direct deadlock report, if emitted instead, must establish the same blocked-send cause.

This is runtime **blocking**, terminated by the test harness's timeout panic—not a compile failure, vet rejection, wrong-value assertion, or race diagnosis. An unrelated build deadline would prove nothing about the send. Confirm the failed test process has terminated, then rerun the unchanged baseline. More scheduling time cannot repair an unreachable receiver.

## 7. Simplify task tracking, not its contract

[Goal 095](../goals/095-waitgroup-go.md), its [implementation](../lessons/095-waitgroup-go/main.go), and [TestWaitGroupGo](../lessons/095-waitgroup-go/main_test.go) compare the explicit pattern with `WaitGroup.Go`. The committed baseline uses `Add(1)`, a launched function with deferred `Done`, and `Wait` before returning shared `result`.

**Predict:** the named test sees 7 after the join; `main` itself prints nothing.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestWaitGroupGo$' ./lessons/095-waitgroup-go
```

It passes. For the disposable hypothetical edit, replace only that registration/launch/deferred-`Done` arrangement with `wg.Go` wrapping the same task: remove `wg.Add(1)`, change `go func() {` to `wg.Go(func() {`, remove `defer wg.Done()`, and change the closing `}()` to `})`. Keep `result = 7`, `Wait`, and the assertion unchanged. Repeating the command passes.

The helper starts a new goroutine and tracks its task; when the function returns, the task is removed. That return synchronizes before the `Wait` return it unblocks. On an empty group, call `Go` before `Wait`, and still never copy the used group. Crucially, **the callback must not panic**. This is a library precondition, not an invitation to test panic recovery. The helper simplifies the lifecycle already understood; it neither removes the join nor makes channels necessary for a result computed before `Wait`.

## Comprehension checks

1. **Why does allocating a new `b` change only the first output line in 090?** In [the program](../lessons/090-channel-reference/main.go), send and receive both use `b`, which remains capacity one. Only sharing with `a` changes; [Goal 090](../goals/090-channel-reference.md) therefore predicts `0 1` followed by 7.
2. **Does the unbuffered receive in 093 authorize reading `finished` immediately?** No. [The worker](../lessons/093-explicit-completion/main.go) writes it after the send. [Goal 093](../goals/093-explicit-completion.md) requires the `Done`/`Wait` boundary before reading that state; a receive is not proof of later work.
3. **Would a longer timeout fix the 094 variant?** No. [The source](../lessons/094-bounded-blocking/main.go) places the receiver after the synchronous call. [Goal 094](../goals/094-bounded-blocking.md) requires blocked-send evidence because the problem is unreachable progress, not slow execution.
4. **Can 095 remove `Wait` after adopting `wg.Go`?** No. [The implementation](../lessons/095-waitgroup-go/main.go) must still wait before returning the shared result. [Goal 095](../goals/095-waitgroup-go.md) changes task registration and launch, not the need for completion synchronization.

## Carry forward

Keep communication, stream state, and task completion separate. This chapter's [completion example](../lessons/093-explicit-completion/main.go) and [Goal 093](../goals/093-explicit-completion.md) supply the join contract. As the next chapter introduces channel closing and ranging, do not substitute either for that contract: a close, a receive, or finishing a channel range does not by itself establish the worker's subsequent return. Ask which event orders the work you actually need to observe.
