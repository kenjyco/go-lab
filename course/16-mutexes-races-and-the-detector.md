# Chapter 16 — Mutexes, races, and the detector

[Course index](README.md) · Previous: [Select, closure, and channel states](15-select-closure-and-channel-states.md) · Next: [Cancellation, cleanup, and ready sets](17-cancellation-cleanup-and-ready-sets.md)

## Prerequisites and the question to carry forward

The previous chapter separated stream closure from task completion. Now separate **task completion from safe shared updates**. You need goroutine launch, closures that share captured variables, pointer receivers, deferred calls, `WaitGroup.Add`/`Done`/`Wait`, and named tests. In particular, remember that launching a goroutine does not wait for its result.

The arc follows three small programs: [Goal 100](../goals/100-race-tool-smoke.md) establishes [local instrumented execution](../lessons/100-race-tool-smoke/main.go); [Goal 101](../goals/101-guarded-counter.md) protects [a complete counter update](../lessons/101-guarded-counter/main.go); [Goal 102](../goals/102-race-negative.md) uses [a separate safe baseline](../lessons/102-race-negative/main.go) for a disposable unsafe variation. The central question is not “did the count look right?” It is “what orders every conflicting access?”

Use installed **Go 1.27 or newer**. Every command below starts at the **repository root**, or the root of a disposable copy. `GOTOOLCHAIN=local` selects the installed toolchain rather than downloading one. This environment prefix is POSIX shell syntax; other shells require equivalent environment-variable syntax.

Keep the baseline unchanged. All controlled variants are **disposable hypothetical edits**, applied only in a disposable copy. For each, predict first, repeat its exact test command, retain output and the command's exit status directly, then rerun the unchanged baseline. Do not mask a failure with a successful pipeline. The commands retain their test timeouts; no external timeout utility is needed.

## 1. Establish that the race-enabled test really executes

[Goal 100](../goals/100-race-tool-smoke.md) is a prerequisite, not administrative housekeeping. Race detection requires instrumentation supported by the local target and toolchain environment. Record Go version, OS/architecture, CGO configuration, and C compiler availability/version. A supported platform and an enabled CGO setting are **metadata**, not proof that a race-enabled binary builds and runs. Even a compiler name does not establish that the compiler works. Conversely, one platform's successful run is not a promise about another platform.

The decisive check is [TestRaceSmoke](../lessons/100-race-tool-smoke/main_test.go) actually running with `-race`. Its [implementation](../lessons/100-race-tool-smoke/main.go) has one worker and one shared result. Source extract:

```go
	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 7
	}()

	// Done synchronizes with Wait's return, so the read follows the write.
	wg.Wait()
	return result
```

**Predict:** does sharing `result` automatically imply a race? Does a mutex have to appear for this particular write and read to be safe?

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestRaceSmoke$' ./lessons/100-race-tool-smoke
```

The baseline replay passes, exits 0, and reports no race; stderr is empty. The test-run marker excerpt is:

```text
=== RUN   TestRaceSmoke
```

Verify the named test ran, not merely that the command succeeded. Durations and package-summary timing vary. `main` prints nothing, so running it without the test would not display the result assertion.

Trace the causal chain: the worker writes 7, then its deferred `Done` runs. The `WaitGroup` contract makes that completion synchronize before the return from the `Wait` it unblocks. Only then does the caller read `result`. There is no overlapping unsynchronized reader of this result. Safety comes from the ordering, not from the assignment being small or the scheduler being lucky. This is the mechanism exercised by [100's source and test](../lessons/100-race-tool-smoke/main_test.go) under [its specification](../goals/100-race-tool-smoke.md).

For the **disposable hypothetical edit**, change only `result = 7` to `result = 8` in `main.go` and the paired `want := 7` to `want := 8` in `main_test.go`. Repeat the exact command. It again passes with exit 0 and no race report. The payload changed; the ordering did not. Changing just the assignment would instead leave a stale expectation and cause an assertion failure—not demonstrate a race.

If instrumented compilation or execution fails, stop this dependent progression and preserve the failure. An ordinary, uninstrumented pass is not an equivalent substitute. A successful smoke test establishes local instrumented execution and this synchronized case; it does not establish detector completeness or universal race freedom.

## 2. Completion cannot repair overlapping updates

Read [Goal 101](../goals/101-guarded-counter.md), the [complete program](../lessons/101-guarded-counter/main.go), and [TestGuardedCounter](../lessons/101-guarded-counter/main_test.go). Two workers each invoke one shared increment helper 1000 times. Their closures share `count`, `mu`, and `wg`; launching twice does not create two independent counters.

Source extract:

```go
	increment := func() {
		mu.Lock()
		// Unlock on each helper return, including any later early return,
		// rather than accumulating defers in the worker's loop.
		defer mu.Unlock()
		// Protect the whole read-modify-write, not just its individual accesses.
		count++
	}
```

A mutex provides mutual exclusion: only one worker at a time holds this mutex. Its zero value is unlocked, so this local declaration needs no separate constructor. The lock also supplies ordering: an unlock synchronizes before a later successful lock on the same mutex returns. These library promises explain [101's locking protocol](../lessons/101-guarded-counter/main.go), as required by [Goal 101](../goals/101-guarded-counter.md).

Why the **whole** increment? Conceptually, `count++` reads the old value, computes its successor, and stores the result. It is not a concurrency-safe transaction merely because it is one statement. As a reasoning trace, suppose two unguarded updates both read the same old value. Each can compute the same successor and store it, losing one logical increment. This is an illustration of the missing protection, not a prediction of the unsafe program's final number or a claim about emitted machine instructions.

With the guard intact, the trace changes:

1. Worker A acquires `mu` and performs a complete increment.
2. If worker B tries to acquire it meanwhile, B cannot enter the protected region yet.
3. A returns from the helper; its deferred unlock runs.
4. B can acquire the mutex and perform its entire update using the protected state.

A and B may trade places arbitrarily. Neither source order nor the mutex promises which worker runs first. What matters for this counter is that no two protected updates overlap. Protecting individual reads and writes separately would not preserve the transaction: another update could enter between them. That is why [101](../goals/101-guarded-counter.md) protects the complete operation in [one helper](../lessons/101-guarded-counter/main.go).

The helper boundary also determines when `defer` executes. Here each `increment()` return releases the lock, including an early return if one were later introduced. A defer belongs to the surrounding function invocation, not to a loop iteration. Moving this defer into the long-lived worker loop would not release the lock after each iteration; a later attempt to lock again could block while the same worker still holds it. That is a reasoning contrast, not an additional experiment to run. Keep the accepted helper unchanged.

**Predict before observing:** what count does the test assert, and what distinct jobs do `Wait` and `mu` perform?

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestGuardedCounter$' ./lessons/101-guarded-counter
```

The replay passes with exit 0, empty stderr, and no race report. Confirm the marker excerpt:

```text
=== RUN   TestGuardedCounter
```

[The test](../lessons/101-guarded-counter/main_test.go) asserts `2 * perWorker`, hence 2000. Mutual exclusion preserves each increment; `Wait` establishes that both workers have finished before the result is returned. Waiting alone would not serialize their earlier updates.

After `Wait`, [the implementation](../lessons/101-guarded-counter/main.go) also locks around its final read, maintaining one explicit locking protocol for the counter. Do not copy an in-use mutex or `WaitGroup`: the coordination must refer to the same synchronization object, not a copied value. This is an explicit boundary of [Goal 101](../goals/101-guarded-counter.md), not an invitation to compare alternative synchronization techniques or performance.

For the **disposable hypothetical edit**, change only `const perWorker = 1000` to `const perWorker = 1500`. The test expectation is already expressed as `2 * perWorker`, so do not edit it. Predict 3000, then repeat the exact command. It passes without a race report, exit 0. More updates do not change the protocol. This contrast tests the invariant, not a speed claim.

## 3. Remove precisely the guard, not the experiment's meaning

[Goal 102](../goals/102-race-negative.md) deliberately has its own [counter implementation](../lessons/102-race-negative/main.go) and [TestCounterRace](../lessons/102-race-negative/main_test.go). The normal source remains safe. A shared pointer refers to a struct containing both `mu` and `value`; the pointer receiver avoids copying the in-use mutex. Source extract:

```go
func (c *counter) increment() {
	// Protect the whole read-modify-write; release on each helper return.
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}
```

**Predict the baseline:** with guard and join intact, should the test pass under instrumentation?

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestCounterRace$' ./lessons/102-race-negative
```

Yes: the replay exits 0 with no race report and empty stderr. Confirm this test-run marker excerpt:

```text
=== RUN   TestCounterRace
```

Unlike 101, [this test](../lessons/102-race-negative/main_test.go) does **not** assert a numeric result. It calls `runCounter()` so instrumentation observes the accesses. The final read happens after `Wait`; joining makes that read safe, but does not itself order the workers' updates against each other. That distinction is the experiment's target in [Goal 102](../goals/102-race-negative.md).

Now make the **disposable hypothetical edit**, exactly: remove only the two lines `c.mu.Lock()` and `defer c.mu.Unlock()` from `increment`. Leave the field, import, increment, worker launches, loop bounds, join, final read, and test untouched. The mutex remains a struct field, so removing its calls does not introduce an unrelated unused local variable; `sync` remains used by `WaitGroup`.

**Predict the failure category, not a count.** Repeat the same bounded command in the disposable copy. The accepted changed replay produced real data-race reports and test exit 1. Its reports located a read and previous write in `(*counter).increment`, and also a write and previous write there. The access stacks led through `runCounter.func1`; goroutine-creation stacks led through `runCounter` and `TestCounterRace`. These connect the diagnostic to the shared `c.value++` accesses rather than to the joined final read.

Retain and inspect your actual report stacks. Addresses, goroutine numbers, paths, line numbers after edits, durations, and the number/order of reports can vary; a full diagnostic is not portable exact output. The required evidence is a data-race diagnostic locating the conflicting shared accesses plus a nonzero test exit—not an arbitrary failure or a plausible count. A result that happened to equal 2000 would not repair missing synchronization. No fixed numeric oracle applies to the unsafe variation.

Follow [102's bounded diagnostic rule](../goals/102-race-negative.md): use one initial run. If silent, inspect whether instrumentation actually executed and whether exactly the intended accesses lost their guard. Allow **at most two additional bounded diagnostic runs** using the same command. If still silent, report that the race **could not be demonstrated**. Do not accept silence as success or loop indefinitely for a desired report. Finally rerun the unchanged baseline.

## 4. Read evidence at the right level

Together, [100's smoke test](../lessons/100-race-tool-smoke/main_test.go), [101's assertion](../lessons/101-guarded-counter/main_test.go), and [102's negative test](../lessons/102-race-negative/main_test.go) establish different claims under [Goals 100](../goals/100-race-tool-smoke.md), [101](../goals/101-guarded-counter.md), and [102](../goals/102-race-negative.md):

- A compile/build failure means no successful instrumented test execution was established. Vet rejection is also a pre-test failure, not a race report.
- An assertion failure says an observed value violated an expectation. It does not identify missing synchronization by itself.
- A panic or test timeout/blocking failure is not the required negative race evidence either.
- A race report identifies conflicting accesses missing the required ordering. It can fail a test with no numeric assertion.
- A passing instrumented run says no race was reported during that execution. It is not an exhaustive proof about all paths or schedules.

Use the source protocol to explain safety and the detector to observe violations. Neither replaces the other.

## Comprehension checks

1. **Why is 100 safe without a mutex?** [Its worker write](../lessons/100-race-tool-smoke/main.go) precedes `Done`, and the read follows `Wait`. [Goal 100](../goals/100-race-tool-smoke.md) exercises that synchronization chain, not overlapping updates.
2. **Why doesn't 102's retained `Wait` cure the unsafe edit?** [The two workers](../lessons/102-race-negative/main.go) can conflict before either completes. [Goal 102](../goals/102-race-negative.md) retains the join to isolate missing mutual exclusion, rather than mixing in an early final read.
3. **Why does 101 defer unlock inside a helper?** Each [helper invocation](../lessons/101-guarded-counter/main.go) returns after one update. Under [Goal 101](../goals/101-guarded-counter.md), the deferred release therefore happens once per update, not at the end of the worker's entire loop.
4. **Does one silent unsafe run establish success?** No. [102's test](../lessons/102-race-negative/main_test.go) has no count oracle, and [its specification](../goals/102-race-negative.md) requires real diagnostic stacks. After the bounded diagnostic allowance, silence means “cannot demonstrate,” not “race-free.”

## Carry forward

A join answers whether tracked work has completed; a mutex orders competing accesses while it runs; instrumentation supplies evidence about executed accesses. Keep those contracts distinct. The next chapter adds cancellation and cleanup, where requesting that work stop will again turn out not to be the same thing as waiting for it to finish.
