# Panic unwinding and recovery

An error return gives the caller a value to inspect. A panic can skip the caller's next statement altogether. Follow two calls to see which function gets to continue, then move the same question into a worker. The original lessons on [error returns](../../../course/09-variadics-and-error-contracts.md) and [deferred cleanup](../../../course/10-functions-defer-and-file-ownership.md) explain the ordinary return path.

## Where does execution continue?

[01-core-unwind specification](../01-core-unwind/README.md) · [Implementation](../01-core-unwind/contract.go) · [Test and expectations](../01-core-unwind/contract_test.go)

In `protected`, the leaf call sits between two writes to a caller-owned trace. A deferred closure registered above these lines stores the result of a direct `recover()` call in a second caller-owned slot.

```go
	*trace = append(*trace, "protected:before")
	leaf(trace)
	*trace = append(*trace, "protected:after")
```

**Predict the baseline.** The leaf registers cleanup 1, registers cleanup 2, then returns. Read each column down. These are elements of the slice the test compares, not lines the leaf prints.

| Position | Ordinary return | With the leaf panic |
| --- | --- | --- |
| 1 | `caller:before` | `caller:before` |
| 2 | `protected:before` | `protected:before` |
| 3 | `leaf:start` | `leaf:start` |
| 4 | `leaf:defer:2` | `leaf:defer:2` |
| 5 | `leaf:defer:1` | `leaf:defer:1` |
| 6 | `protected:after` | `protected:recover:probe` |
| 7 | `protected:recover:nil` | `caller:after` |
| 8 | `caller:after` | |

Run from the repository root.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestUnwindTrace$' ./extensions/advanced-core/01-core-unwind
```

On ordinary return the leaf finishes both defers, so `protected` reaches its next statement. When `protected` then returns, its own defer finds no active panic and saves nil. During unwinding, each function still runs its registered defers in reverse order. Once the deferred closure in `protected` recovers and returns normally, `protected` finishes any remaining defers and returns to **its** caller. That is how `caller:after` can appear even though `protected:after` was skipped. [Defer statements](https://go.dev/ref/spec#Defer_statements) · [Handling panics](https://go.dev/ref/spec#Handling_panics)

**Try the right column in a disposable copy.** Replace only the leaf's final `return` with `panic("probe")`. The original test failed on both the shorter trace and the recovered string. Pair only its expected slice and recovered value with the right column and `"probe"`. That test passed, as did the separate unchanged baseline recheck. Recovery never re-enters the leaf.

## Which defer catches the worker's panic?

[02-core-recover-boundary specification](../02-core-recover-boundary/README.md) · [Implementation](../02-core-recover-boundary/contract.go) · [Test and expectations](../02-core-recover-boundary/contract_test.go)

The [original join example](../../../course/14-channels-goroutines-and-joins.md) waits for a worker to finish writing shared state. Here the writes happen in deferred closures in that worker. `wg.Add(1)` registers the task before launch. The worker defers `wg.Done()` first, then the outer recovery closure, then the inner one. The end of the worker and the caller's join read as follows.

```go
		result.events = append(result.events, "worker:panic")
		panic("probe")
		result.events = append(result.events, "worker:after")
	}()
	wg.Wait()
	result.events = append(result.events, "joined")
```

**Predict the baseline.** At `panic("probe")` the inner defer runs first. Its direct `recover()` yields `"probe"`. The outer defer still runs, but its direct call now yields nil. The exact trace is `worker:panic → inner:probe → outer:nil → joined`. The stored inner and outer results are `"probe"` and nil.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestRecoverBoundary$' ./extensions/advanced-core/02-core-recover-boundary
```

**Change one call.** In the inner closure replace `inner = recover()` with `inner = indirect()`. The existing helper calls `recover` one ordinary call deeper, where it returns nil. The outer closure's direct call still contains the active panic. The observed trace becomes `worker:panic → inner:nil → outer:probe → joined`. The unchanged expectations failed. Pair only the expected trace and the inner/outer values (nil and `"probe"`) for the passing variation. Keep the outer guard and the join in place. A launching goroutine cannot recover a panic in the worker.

**Why must `joined` come last even if the worker runs immediately?** Both deferred writes precede `Done` because it was registered first. The caller appends `joined` only after `Wait` returns. That synchronization makes the worker's writes visible. No elapsed-time measurement could establish the same ordering. [WaitGroup.Done](https://pkg.go.dev/sync@go1.27.3#WaitGroup.Done)

[Companion index](README.md) · [Shell setup](../../../OPERATORS-GUIDE.md)
