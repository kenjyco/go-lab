# core-recover-boundary · Keep recovery in its deferred call and goroutine

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md); [091 · goroutine launch](../../../goals/091-goroutine-launch.md); [093 · explicit completion](../../../goals/093-explicit-completion.md); [core-unwind](../01-core-unwind/README.md).

## Reserved source boundary

Only `extensions/advanced-core/02-core-recover-boundary/contract.go` and
`extensions/advanced-core/02-core-recover-boundary/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestRecoverBoundary`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

Why can a directly deferred call recover a worker panic while its ordinary
helper cannot? Goal 091 launches work and Goal 093 joins it; neither teaches
where recovery is effective. The earlier extension establishes unwinding.
Here one joined goroutine isolates directness without ever letting a panic
reach the runtime's process-termination boundary.

## Official contract

[Handling panics](https://go.dev/ref/spec#Handling_panics) requires `recover`
to be called directly by a deferred function in the panicking goroutine.
A call through another ordinary helper returns nil. The
[WaitGroup.Done contract](https://pkg.go.dev/sync@go1.27.3#WaitGroup.Done)
provides the synchronization before the corresponding `Wait` returns.
Neither rule depends on scheduler timing or compiler inlining choices.

## Planned baseline and causal trace

Keep event storage and two `any` result slots in a caller-owned result
record. Call `wg.Add(1)` before launching one goroutine. In that worker,
register these defers in order: `wg.Done()`, an outer recovery closure,
and an inner recovery closure. Each recovery closure calls `recover()`
directly in its own body, saves the result to its distinct slot, and appends
its label. Append `worker:panic`, then execute `panic("probe")`; an event
`worker:after` placed after it must never appear.

The inner closure's selected expression is `inner = recover()`. It records
`inner:probe` when that result is `"probe"`, otherwise `inner:nil`. The outer
closure similarly records `outer:probe` or `outer:nil`. Both return normally.
A small package function `indirect() any` whose body is `return recover()`
is already present in the baseline, but unused there.

The planned assertion trace is:

```text
worker:panic
inner:probe
outer:nil
joined
```

The caller executes `wg.Wait()` before reading either result or appending
`joined`; assert `inner == "probe"`, `outer == nil`, and exact event order.
The inner recovery stops panicking; the earlier outer defer still runs,
now with no active panic. `Done` is registered first so it runs last.

## One controlled variation

Change only the inner expression to `inner = indirect()`. The indirect
helper is called normally from the deferred closure; it is not itself the
direct deferred recovery call. The planned trace becomes:

```text
worker:panic
inner:nil
outer:probe
joined
```

The helper returns nil, the inner closure finishes while the panic remains
active, and the outer direct guard catches `"probe"`. Pair only the test's
literal expected trace and the two result slots with these stated values;
the varied test then passes, exit 0. With baseline expectations unchanged,
the mismatch is an assertion failure, nonzero exit. The test must never
accept an escaped panic as the intended negative observation.

## Safety and non-goals

Only the worker writes shared results before `Wait`; the test inspects them
after joining. Do not call `t.Fatal` from the worker, copy a used WaitGroup,
remove either outer guard or join, or introduce sleeps. A recovering defer
in the launching goroutine cannot recover this worker's panic: it is a
different goroutine. That boundary is explained from the language contract,
not demonstrated by deliberately crashing a process. No catch-all service,
global state, additional workers, resource handles, or scheduling claims.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestRecoverBoundary$' ./extensions/advanced-core/02-core-recover-boundary
```

In another shell set `GOTOOLCHAIN` to `local` using native syntax, then use
the same Go arguments (cmd requires double quotes around the selector).
The installed compiler must meet the module minimum; do not lower it or
rely on an automatic toolchain download. The timeout bounds test execution,
not compilation, and is not an expected timing result.

A fresh-checkout reviewer must read both future files and see the named
`RUN` and `PASS` markers for the baseline, exit 0, and the exact assertions
specified above. An unmatched selector is not success. Run baseline → one
variation in a disposable repository copy containing the implemented files →
unchanged baseline recheck. Capture each command's own status and inspect
the variation's required category and values; unrelated build, vet, timeout,
or panic failures are not evidence. No successful replay is claimed in Stage B.

[Advanced core index](../README.md) · [Tool and shell setup](../../../OPERATORS-GUIDE.md)
