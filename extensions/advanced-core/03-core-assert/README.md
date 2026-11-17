# core-assert · Check a dynamic type without converting it

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[057 · defined type alias](../../../goals/057-defined-type-alias.md); [060 · interface method set](../../../goals/060-interface-method-set.md); [061 · addressable method call](../../../goals/061-addressable-method-call.md); [062 · interface payload](../../../goals/062-interface-payload.md); [063 · typed nil interface](../../../goals/063-typed-nil-interface.md); [066 · any arguments](../../../goals/066-any-arguments.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md); [core-unwind](../01-core-unwind/README.md).

## Reserved source boundary

Only `extensions/advanced-core/03-core-assert/contract.go` and
`extensions/advanced-core/03-core-assert/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestAssertionForms`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

How does one changed interface payload affect the two forms of type assertion?
Goals 060–063 establish interface satisfaction, dynamic payloads, and nil
comparisons; Goal 066 accepts mixed values. None extracts a concrete value
by assertion. The misconception to correct is that `i.(int)` converts
whatever resembles an integer into an `int`.

## Official contract

[Type assertions](https://go.dev/ref/spec#Type_assertions) require identical
dynamic type for this non-interface target. The single-result form panics
on mismatch; comma-ok returns the target's zero value and false.
[Handling panics](https://go.dev/ref/spec#Handling_panics) supplies containment.
These language guarantees do not specify a portable full panic diagnostic.

## Planned baseline and assertions

Select exactly one payload at `var i any = int(7)`. First evaluate
`v, ok := i.(int)`. Independently call a local helper that evaluates
`single = i.(int)` and then sets `completed = true`. Inside that helper,
register a directly deferred closure that saves `recover()` to a caller-owned
`any` slot. Initialize `single` to zero and `completed` to false in the
caller before the call. The helper must contain only the guarded assertion
and the completion assignment after its defer setup.

Planned oracle: comma-ok gives `(7, true)`; the single-result path records
`single == 7`, `completed == true`, `recovered == nil`. The caller regains
control and checks every field. Evidence is a named test's value assertions,
derived from the language rule; no stdout is required.

## One controlled variation

Replace only the payload initializer `int(7)` with `"7"`. The string has
different type identity despite its text. Comma-ok must give `(0, false)`.
The single-result helper panics at its assertion: its assignment does not
complete, so `single == 0`, `completed == false`, and the recovered value
is non-nil. The caller continues after the helper returns.

Require the runtime type-assertion failure category using a comma-ok check
of the recovered value against `*runtime.TypeAssertionError`, documented by
[the runtime API](https://pkg.go.dev/runtime@go1.27.3#TypeAssertionError).
This category check does not introduce reflection or string matching. It
also prevents an unrelated panic from satisfying the oracle.

Only the literal expected values and expected panic category may be paired
with the changed input. The paired variation passes with exit 0; unchanged
baseline expectations would fail assertions, nonzero exit. Keep the guarded
operation, completion sentinel, exact-value comparisons, and containment
unchanged. Do not parse the string, call a conversion, or substitute a
different operation to make the assertion succeed.

## Safety and non-goals

Both assertion forms are checked independently so the contained panic
cannot skip the comma-ok check. The recovery result is inspected after
the helper returns. There is one goroutine, no external resources, no
unbounded loop, and no process-wide recovery. For an interface that already
exposes the required behavior, call its method instead of extracting a
concrete type without need. Exclude reflection, unsafe operations, custom
routing, runtime message/address assertions, and a general conversion API.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestAssertionForms$' ./extensions/advanced-core/03-core-assert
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
