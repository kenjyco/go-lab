# core-context-chain · Propagate cancellation and its stable reason

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[067 · error values](../../../goals/067-error-values.md); [070 · wrapped error](../../../goals/070-wrapped-error.md); [073 · deferred arguments](../../../goals/073-deferred-arguments.md); [074 · defer return order](../../../goals/074-defer-return-order.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md); [098 · closed receive](../../../goals/098-closed-receive.md); [103 · cancellation signal](../../../goals/103-cancellation-signal.md).

## Reserved source boundary

Only `extensions/advanced-core/11-core-context-chain/contract.go` and
`extensions/advanced-core/11-core-context-chain/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestContextChain`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

What does a child inherit from a parent that is already canceled or expired?
Goal 103 observes one cancellation signal and explicitly excludes deadlines.
Goal 098 explains receiving from a closed channel. This experiment connects
parent and child cancellation with stable error reasons, without workers
or a race against a positive-duration timer.

## Official contract

Read the Go 1.27.3 contracts for
[WithCancel](https://pkg.go.dev/context@go1.27.3#WithCancel),
[WithDeadline](https://pkg.go.dev/context@go1.27.3#WithDeadline),
[Context](https://pkg.go.dev/context@go1.27.3#Context), and
[CancelFunc](https://pkg.go.dev/context@go1.27.3#CancelFunc).
Cancellation flows to derived children. `Deadline` reports the inherited
bound; after `Done` closes, `Err` reports the cancellation reason and stays
stable. Do not infer timer allocation, scheduling latency, or synchronous
closure of all descendants from these API contracts.

## Planned baseline and causal trace

Reserve two finite parent factories with the same signature,
`func() (context.Context, context.CancelFunc)`. `canceledParent` calls
`context.WithCancel(context.Background())`, calls its cancel function, then
returns both values. `expiredParent` returns
`context.WithDeadline(context.Background(), time.Time{})`. Both factories
exist from the baseline; only their selection varies.

The selected test line is `factory := canceledParent`. Obtain the parent
and immediately defer its returned CancelFunc. Derive a child with
`context.WithCancel(parent)` and immediately defer that CancelFunc too.
Wait on `<-parent.Done()` and `<-child.Done()` before reading either `Err`.
No default branch or sleep substitutes for these observations.

Planned baseline assertions: parent and child each return
`context.Canceled`; each has `Deadline` presence false (do not inspect an
unspecified absent deadline value). The causal order is parent cancel,
child derivation, both observed Done signals, then reason/deadline checks.
Call child cancel and parent cancel explicitly after capturing these
results; confirm subsequent `Err` calls equal their captured reasons.
Deferred calls remain as cleanup on every earlier test return.

## One controlled variation

Change only the selected factory from `canceledParent` to `expiredParent`.
Keep child construction, wait sequence, observation, and cleanup unchanged.
The host must have a date after `time.Time{}` (year 1, UTC), as ordinary
contemporary systems do. Before factory selection, check
`time.Now().After(time.Time{})`; otherwise fail with an unmet-environment
message before waiting. This is an explicit date precondition, not a
measurement of how quickly a timer fires.

Planned changed assertions: both reasons equal `context.DeadlineExceeded`;
both `Deadline` presence values are true and both deadlines are equal to
`time.Time{}` using `Time.Equal`. Wait for both signals before inspecting
errors or explicitly calling cleanup. Subsequent cleanup calls must not
rewrite that established reason to `context.Canceled`.

Pair only the literal expected reason and deadline presence/value with the
factory change. The paired test passes, exit 0. Baseline expectations left
unchanged would produce assertion failure with nonzero exit. A test timeout
or an unmet-date failure is not the prescribed observation.

## Safety and non-goals

The test owns and calls every returned CancelFunc, including for the
already-expired parent; repeated calls are safe. All handles are local.
There are no workers to join, positive-duration timeouts, sleeps, network
requests, context values, cancellation causes, timer/resource counts, or
global mutations. The test timeout bounds unexpected waiting only.
Downward propagation does not imply canceling a child cancels its parent;
that is an API boundary explained here, not a second experiment with a live
parent. Acceptance proves this two-context reason/deadline chain only.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestContextChain$' ./extensions/advanced-core/11-core-context-chain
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
