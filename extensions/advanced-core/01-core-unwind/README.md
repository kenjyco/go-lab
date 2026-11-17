# core-unwind · Follow cleanup through a recovered panic

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[067 · error values](../../../goals/067-error-values.md); [071 · function value](../../../goals/071-function-value.md); [072 · captured variable](../../../goals/072-captured-variable.md); [073 · deferred arguments](../../../goals/073-deferred-arguments.md); [074 · defer return order](../../../goals/074-defer-return-order.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md).

Also read [Chapter 09](../../../course/09-variadics-and-error-contracts.md)
and [Chapter 10](../../../course/10-functions-defer-and-file-ownership.md)
for the distinction between ordinary errors, returns, and deferred cleanup.

## Reserved source boundary

Only `extensions/advanced-core/01-core-unwind/contract.go` and
`extensions/advanced-core/01-core-unwind/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestUnwindTrace`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

When a leaf panics, which cleanup runs and where does its caller continue?
Goal 067 uses ordinary error returns. Goals 073–074 and
[Chapter 10](../../../course/10-functions-defer-and-file-ownership.md)
cover defer on ordinary returns; [Chapter 09](../../../course/09-variadics-and-error-contracts.md)
explains that an error value does not interrupt execution. This experiment
adds panic unwinding without treating recovery as a retry of the failed call.

## Official contract

[Handling panics](https://go.dev/ref/spec#Handling_panics) and
[defer statements](https://go.dev/ref/spec#Defer_statements) specify unwinding
within the executing goroutine and reverse registration order. After the
deferred function recovers and returns, its surrounding function finishes
remaining defers and returns to its caller; the interrupted call site is
not resumed. These are language
rules, not promises about runtime stack text or implementation machinery.

## Planned baseline and causal trace

Use caller-owned `[]string` event storage and an `any` recovery-result slot,
passed by pointer so deferred updates survive the protected function's return.
No named-result mechanism is needed. Specify three finite functions:

1. The caller records `caller:before`, calls `protected`, then records `caller:after`.
2. `protected` registers a deferred closure that calls `recover()` directly,
   stores its return value, and records `protected:recover:nil` or
   `protected:recover:probe`. It records `protected:before`, calls `leaf`,
   then records `protected:after` before returning.
3. `leaf` records `leaf:start`, registers cleanup labels `leaf:defer:1`
   then `leaf:defer:2`, and ends with the selected normal action
   `return`. There is no extra event at this action.

The baseline test's planned language-derived oracle is exactly:

```text
caller:before
protected:before
leaf:start
leaf:defer:2
leaf:defer:1
protected:after
protected:recover:nil
caller:after
```

Assert every event in order, the exact length, and a nil recovery result.
These are slice assertions, not stdout or stack-trace matches. A normal
return still runs leaf cleanup before `protected:after`.

## One controlled variation

In a disposable copy replace only the leaf's final `return` with
`panic("probe")`. The planned trace becomes:

```text
caller:before
protected:before
leaf:start
leaf:defer:2
leaf:defer:1
protected:recover:probe
caller:after
```

Assert the recovery result equals the string `"probe"`; `protected:after`
is absent. Cleanup precedes recovery, and the protected function returns
to its caller rather than returning from the leaf call normally.

The only paired oracle edit permitted is replacing the test's literal
expected trace and recovery value with this exact pair. With that declared
pairing, the variation passes and exits 0. Keeping the baseline oracle
would instead produce an assertion failure with nonzero exit, not an
unhandled panic. Never weaken the trace comparison or accept extra events.

## Safety and non-goals

Everything is local memory in one goroutine. All defers terminate; no
resources require closing. The recovering closure must not itself panic.
There is no filesystem, network, process termination, `os.Exit`, sleep,
global mutation, panic-to-error framework, or reusable recovery wrapper.
The gate establishes this finite control-flow boundary, not a recommendation
to recover arbitrary program faults or a guarantee about every form of exit.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestUnwindTrace$' ./extensions/advanced-core/01-core-unwind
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
