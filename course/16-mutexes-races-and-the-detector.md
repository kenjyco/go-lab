# Chapter 16 — Mutexes, races, and the detector

[Course index](README.md) · Previous: [Select, closure, and channel states](15-select-closure-and-channel-states.md) · Next: [Cancellation, cleanup, and ready sets](17-cancellation-cleanup-and-ready-sets.md)

## Prerequisites and the question to carry forward

In the previous chapter, closing a stream was not the same as waiting for its producer. This chapter asks a related question: **If you wait for every worker to finish, what still has to order their accesses to a shared variable?** You should be able to read a `go` launch, a closure that captures a variable, a deferred call, a pointer receiver, a `WaitGroup` join, and a named test that checks a result with `t.Fatalf`. You do not need prior experience with mutexes or the race detector.

Use Go 1.27 or newer and run commands from the repository root containing `go.mod`. Try each alternative only in a [practice copy](README.md#create-a-disposable-practice-checkout), from its corresponding root, with the same command and selector; restore the baseline before moving on. The single quotes around test selectors work in a POSIX shell or PowerShell; for `cmd.exe` quoting and test setup, see the [shell and test instructions](../OPERATORS-GUIDE.md#run-tests-that-actually-check-behavior).

The historical output excerpts in this chapter were recorded with Go 1.27.3.

## 1. Establish that the race-enabled test really executes

A **data race** occurs when two goroutines access the same memory location, at least one access is a write, and the accesses are not ordered by synchronization (for the ordinary variable reads and writes here). The [Go Memory Model](https://go.dev/ref/mem) defines that ordering. The `-race` flag builds a test binary with instrumentation: extra checks that track accesses and synchronization as the program runs. See the official [Data Race Detector requirements](https://go.dev/doc/articles/race_detector#Requirements) for supported OS/architecture combinations, enabled cgo, and C compiler requirements. Use the [race setup instructions](../OPERATORS-GUIDE.md#verify-race-instrumentation-before-advanced-exercises) to check the installed Go version, target, cgo setting and C compiler. Those details tell you whether the setup looks plausible; they don't establish that an instrumented test actually ran.

Here `var result int` starts at zero. The caller registers one worker with `Add(1)` before launching it; registering first prevents `Wait` from seeing an empty group before the worker is counted. The closure writes to the caller's `result`, not a separate copy. `defer wg.Done()` registers the completion call when the worker starts; the call itself runs as the worker returns, after the assignment. To **join** the worker is to wait for its completion signal before continuing. The [`sync.WaitGroup` documentation](https://pkg.go.dev/sync#WaitGroup) explains how `Done` synchronizes with the return of `Wait` that it unblocks.

[100-race-tool-smoke/main.go](../lessons/100-race-tool-smoke/main.go)

```go
func raceSmoke() int {
	var result int
	var wg sync.WaitGroup

	// Register before launch; do not copy the WaitGroup after use.
	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 7
	}()

	// Done synchronizes with Wait's return, so the read follows the write.
	wg.Wait()
	return result
}
```

The test compares the returned value (`got`) with `7` (`want`) and fails with both values if they differ. The omitted `main` simply calls `raceSmoke` and discards its result; it doesn't print or check it.

[100-race-tool-smoke/main_test.go](../lessons/100-race-tool-smoke/main_test.go)

```go
// A passing -race run demonstrates local instrumented execution, not
// universal race freedom or completeness of the detector.
func TestRaceSmoke(t *testing.T) {
	got := raceSmoke()
	want := 7
	if got != want {
		t.Fatalf("raceSmoke() = %d, want %d", got, want)
	}
}
```

**Predict:** Which value will the test read, and which operation keeps that read from racing with the worker's write even though there is no mutex?

```sh
go test -race -v -count=1 -timeout=10s -run '^TestRaceSmoke$' ./lessons/100-race-tool-smoke
```

The historical run exited 0 with no race report. These lines are test-harness stdout, not output printed by `raceSmoke`:

```text
=== RUN   TestRaceSmoke
--- PASS: TestRaceSmoke (0.00s)
```

The write of `7` comes before `Done`, and the return from `Wait` comes before the read in `return result`. That chain orders the two accesses. Compare the named markers with your run; a successful build alone doesn't show the test executed, and the displayed duration isn't an expectation. If instrumented compilation or execution fails, stop the dependent exercises and keep the failure for diagnosis. An ordinary test pass is not a substitute.

Now try changing the value and its matching expectation together in the practice copy. The baseline test deliberately uses a literal expectation; don't edit the baseline to compute it from the function under test.

In [100-race-tool-smoke/main.go](../lessons/100-race-tool-smoke/main.go)

**Original region**

```go
		result = 7
```

**Replacement region**

```go
		result = 8
```

In [100-race-tool-smoke/main_test.go](../lessons/100-race-tool-smoke/main_test.go)

**Original region**

```go
	want := 7
```

**Replacement region**

```go
	want := 8
```

**Predict:** With both edits in place, what value will the test compare against, and did any step in the write-to-read ordering change?

Repeat the same command. The historical variation exited 0 with no race report; the harness showed:

```text
=== RUN   TestRaceSmoke
--- PASS: TestRaceSmoke (0.00s)
```

The assertion now checks `8`, but the write still comes before `Done` and the read still follows `Wait`. Changing only the assignment would leave a stale expectation, which would be an assertion failure, not evidence of a race.

## 2. Completion cannot repair overlapping updates

The next counter starts at `0` and has two workers, each making `perWorker` increments. Both closures use the same counter and synchronization objects. A [`sync.Mutex`](https://pkg.go.dev/sync#Mutex) is a lock for **mutual exclusion**: at most one goroutine can hold it at a time. Its zero value is unlocked. `Lock` waits if the mutex is held; `Unlock` releases it. An unlock also synchronizes before a subsequent lock acquisition on the same mutex. Don't copy a mutex or a `WaitGroup` after first use: callers must coordinate through the same object.

The helper protects a **read-modify-write**: `count++` conceptually reads the old count, computes its successor, and stores it. One Go statement is not necessarily one indivisible update. If two unguarded workers both read `0`, for example, they could both store `1`, losing an increment. Locking reads and writes separately would still leave a gap in which another worker could read that same old value. Holding `mu` across the whole update prevents that gap, without promising which worker goes first.

[101-guarded-counter/main.go](../lessons/101-guarded-counter/main.go)

```go
const perWorker = 1000

func guardedCounter() int {
	var mu sync.Mutex
	var wg sync.WaitGroup
	var count int

	// Closures share these variables; never copy an in-use mutex or WaitGroup.
	increment := func() {
		mu.Lock()
		// Unlock on each helper return, including any later early return,
		// rather than accumulating defers in the worker's loop.
		defer mu.Unlock()
		// Protect the whole read-modify-write, not just its individual accesses.
		count++
	}
```

The meaning of `defer` depends on the function boundary: each call to `increment` returns after one update and releases `mu` before the worker's next iteration. A deferred unlock placed in the worker loop itself would wait for the worker function to return, not for the iteration to end. The same worker could then block on its next `Lock` while still holding `mu`. See the [Go specification on defer statements](https://go.dev/ref/spec#Defer_statements).

[101-guarded-counter/main.go](../lessons/101-guarded-counter/main.go)

```go
	for worker := 0; worker < 2; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				increment()
			}
		}()
	}

	// Wait joins the workers; the mutex separately excludes overlapping updates.
	wg.Wait()
	// The final read follows the same locking protocol as every update.
	mu.Lock()
	defer mu.Unlock()
	return count
}
```

`Wait` runs after both launches and holds up the final read until the workers have finished. The final read also takes `mu`, so it follows the same locking rule as each update, even though the join has already ordered this read after both workers. The omitted `main` prints the returned count when run as a program. This command instead runs a test: the short declaration before the `if` condition computes `got` once and keeps it local to the `if`; `Fatalf` runs only if that result differs from `2 * perWorker`.

[101-guarded-counter/main_test.go](../lessons/101-guarded-counter/main_test.go)

```go
func TestGuardedCounter(t *testing.T) {
	want := 2 * perWorker
	if got := guardedCounter(); got != want {
		t.Fatalf("count = %d, want %d", got, want)
	}
}
```

**Predict:** What count should the assertion accept with two workers and `perWorker` set to `1000`? Which job does the mutex do that the join cannot?

```sh
go test -race -v -count=1 -timeout=10s -run '^TestGuardedCounter$' ./lessons/101-guarded-counter
```

The historical run exited 0 with no race report. Test-harness stdout included:

```text
=== RUN   TestGuardedCounter
--- PASS: TestGuardedCounter (0.00s)
```

The pass means the assertion observed `2000`; the harness doesn't print that count. The mutex preserves each increment, and `Wait` ensures the caller doesn't return a partial total. `Wait` by itself would not order the workers' updates with respect to one another.

Try increasing the work per worker. Leave the test alone: its expectation already follows the loop bound.

In [101-guarded-counter/main.go](../lessons/101-guarded-counter/main.go)

**Original region**

```go
const perWorker = 1000
```

**Replacement region**

```go
const perWorker = 1500
```

**Predict:** What total must the unchanged assertion now accept? Does the larger loop require a different locking or joining rule?

Repeat the same command. The historical variation exited 0 with no race report and showed these harness lines:

```text
=== RUN   TestGuardedCounter
--- PASS: TestGuardedCounter (0.00s)
```

The assertion observed `3000`: each of the two workers performed `1500` protected increments before the final read. This checks the same counting rule with a different bound, not the speed of the lock.

## 3. Remove precisely the guard, not the experiment's meaning

This separate counter puts the mutex and its protected integer in one struct. `&counter{}` gives the workers a pointer to the same zero-initialized struct: `value` starts at `0` and `mu` is unlocked. The method's pointer receiver `(c *counter)` operates on that struct rather than copying it. When `increment` returns, its deferred call releases the mutex.

[102-race-negative/main.go](../lessons/102-race-negative/main.go)

```go
const perWorker = 1000

type counter struct {
	mu    sync.Mutex
	value int
}

func (c *counter) increment() {
	// Protect the whole read-modify-write; release on each helper return.
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}
```

Both workers call the method on that same pointer `1000` times. `Wait` joins the workers before the final read. The omitted `main` discards the return value, as does the test. Unlike the previous test, this one deliberately has **no numeric assertion**: it exercises the shared accesses so the detector can check their ordering.

[102-race-negative/main.go](../lessons/102-race-negative/main.go)

```go
func runCounter() int {
	// Share by pointer: neither an in-use mutex nor WaitGroup may be copied.
	c := &counter{}
	var wg sync.WaitGroup
	wg.Add(2)
	for worker := 0; worker < 2; worker++ {
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				c.increment()
			}
		}()
	}
	wg.Wait()
	// Joining makes this read safe, but does not serialize worker updates.
	return c.value
}
```

[102-race-negative/main_test.go](../lessons/102-race-negative/main_test.go)

```go
func TestCounterRace(t *testing.T) {
	// This test exercises concurrent updates under the race detector. The detector inspects memory accesses independently of the final count.
	runCounter()
}
```

**Predict:** With the lock and join intact, what orders the two workers' accesses to `c.value`, and what separately orders the final read?

```sh
go test -race -v -count=1 -timeout=10s -run '^TestCounterRace$' ./lessons/102-race-negative
```

The historical baseline exited 0 with no race report. Test-harness stdout included:

```text
=== RUN   TestCounterRace
--- PASS: TestCounterRace (0.00s)
```

The lock orders updates between workers; the join orders their completion before the final read. This pass says the detector didn't report a race during the run, not that the test checked for a total of `2000`.

In the practice copy, remove just the mutex calls inside `increment`. Keep the shared field, the increment, both workers, the loop bounds, the join, and the test. The unused mutex field can stay, and the `sync` import is still needed for `WaitGroup`. Run this variation only with the same bounded, race-enabled test command above.

In [102-race-negative/main.go](../lessons/102-race-negative/main.go)

**Original region**

```go
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
```

**Replacement region**

```go
	c.value++
```

**Predict:** Which pair of accesses could now conflict: the updates from two workers, or an update and the final read? What evidence would distinguish a race report from a wrong-count assertion?

The first historical run of this variation exited 1. Its test stdout included the named run and the detector warning:

```text
=== RUN   TestCounterRace
==================
WARNING: DATA RACE
```

That first report paired a **read** and a **previous write** to the same location in different goroutines. Both access stacks named `(*counter).increment` and its caller `runCounter.func1`; the creation stacks pointed back through `runCounter` and `TestCounterRace`. A second report paired two writes in the same increment method. The harness said `race detected during execution of test` and included:

```text
--- FAIL: TestCounterRace (0.00s)
```

Compare the conflicting access stacks with yours rather than matching addresses, coordinates, goroutine numbers, or report order. The evidence is a race report locating the conflicting updates, together with a nonzero test exit. The final read is still joined, but that can't repair the missing ordering between the earlier updates. A counter that happened to reach `2000` would not make those updates safe.

Make one initial attempt. If it's silent, check that the named test actually ran with `-race` and that only the intended guard was removed. Allow at most two more attempts with the same bounded command, for three total. If still silent, record that the race could not be demonstrated; don't keep retrying or treat silence as proof of safety. Restore and rerun the unchanged baseline.

## 4. Read evidence at the right level

The [smoke test](../lessons/100-race-tool-smoke/main_test.go) establishes local instrumented execution, the [guarded counter test](../lessons/101-guarded-counter/main_test.go) checks a total, and the [diagnostic test](../lessons/102-race-negative/main_test.go) exercises shared accesses without checking a total. A nonzero exit alone doesn't tell you which kind of evidence you got:

| Evidence | What it tells you |
| --- | --- |
| Compile/build failure or rejection by the default `go test` vet precheck | The test did not execute successfully; this isn't a race diagnostic. |
| Assertion failure | The observed result differed from the test's expectation. That alone doesn't identify an ordering problem. |
| Panic or timeout | Execution failed or did not finish within the bound. Neither substitutes for conflicting-access evidence. |
| Data-race report | The detector saw conflicting accesses without the required ordering. This can fail a test with no numeric assertion. |
| Passing instrumented run | The checks passed and no race was reported in that execution. Untaken paths and other possible executions were not checked by that run. |

Use the source to explain what orders accesses. Use the detector to check the accesses that actually ran. Neither a plausible count nor a quiet detector run replaces the source argument.

## Comprehension checks

1. In the smoke test, trace the ordering from the assignment of `7` to the return of `result`. Where is the synchronization step?
2. In the unguarded variation, which access is still safe because of `Wait`, and which accesses does `Wait` leave unordered?
3. Why does the guarded counter defer `Unlock` inside `increment` instead of inside the worker loop?
4. If all three allowed runs of the negative variation are silent, what can you conclude? Would seeing a total of `2000` change that conclusion?

**Answer 1.** The worker writes `7` before its deferred `Done` runs. `Done` synchronizes before the return from `Wait` that it unblocks. The caller reads `result` only after that return.

**Answer 2.** The final read of `c.value` follows both workers' completion. The updates made by different workers before completion are not ordered by the join.

**Answer 3.** The helper returns once per increment, so its deferred unlock releases the lock once per increment. In the loop itself, the defer would wait for the worker function to return, leaving a later iteration trying to acquire a lock it already holds.

**Answer 4.** The race was not demonstrated in those runs. The test has no count oracle, and even an independently observed correct total would not supply the missing synchronization.

## Carry forward

A mutex orders competing accesses while workers run. A join orders what happens after they finish. The detector supplies evidence about executed accesses, not a substitute for either rule. In [Cancellation, cleanup, and ready sets](17-cancellation-cleanup-and-ready-sets.md), ask the same kind of question again: after requesting that a worker stop, what tells you its cleanup is finished?
