# core-loop-binding · Capture iteration bindings rather than snapshots

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[016 · shadowed bindings](../../../goals/016-shadowed-bindings.md); [027 · three clause loop](../../../goals/027-three-clause-loop.md); [037 · range element copy](../../../goals/037-range-element-copy.md); [042 · append with capacity](../../../goals/042-append-with-capacity.md); [071 · function value](../../../goals/071-function-value.md); [072 · captured variable](../../../goals/072-captured-variable.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md).

## Reserved source boundary

Only `extensions/advanced-core/08-core-loop-binding/contract.go` and
`extensions/advanced-core/08-core-loop-binding/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestLoopBindings`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

Which variables do closures read when invoked after a range loop finishes?
Goal 016 distinguishes shadowing from assignment; Goal 037 copies range
elements; Goal 072 reads a captured variable at call time. None demonstrates
the modern per-iteration declaration rule. The outcome here comes from
variable identities, not from closures automatically freezing values.

## Official contract

[For statements](https://go.dev/ref/spec#For_statements), specifically range
clauses, give each iteration its own declared variables when using `:=`.
With `=`, iteration values are assigned to preexisting variables.
The [Go loop-variable explanation](https://go.dev/blog/loopvar-preview)
describes the Go 1.22 change. This module's `go 1.27.0` selects modern
semantics; do not lower the language version, use historical defaults, or
change experiment settings. No scheduling rule is involved.

## Planned baseline and exact lexical shape

The future function uses this proposed body; it is a specification excerpt,
not an existing executable file:

```go
values := []int{2, 5}
var v int
_ = v
var readers []func() int
for _, v := range values {
    readers = append(readers, func() int { return v })
}
return []int{readers[0](), readers[1]()}
```

The outer `v` is declared and marked used so both headers are lexically
valid. In the baseline, the loop's `v` is a different binding from that
outer variable, and each iteration gets its own loop binding. The two
closures retain access to the respective variables holding 2 and 5.
Invoke them only after the loop, in creation order. The planned assertion
requires exactly two results, `[2, 5]`, with exit 0.

## One controlled variation

Replace only `:=` with `=` in `for _, v := range values`. Keep the outer
`var v int`, `_ = v`, loop body, input, and invocation placement unchanged.
Both closures now refer to the one outer variable, whose final assigned
value is 5. Planned result: exactly `[5, 5]`.

Pair only the literal expected result with this header change. The varied
test passes, exit 0; unchanged baseline expectations would fail assertions,
nonzero exit. Do not add `v := v`, copy the value into a new local, invoke
a closure during the loop, or change the language version as a hidden fix.
The array/slice elements themselves remain 2 and 5 in both cases.

## Safety and non-goals

Two iterations, two closures, two calls, all in one goroutine. All state is
local and no resources require release. There are no addresses to compare,
clocks, sleeps, workers, data races, or scheduling-dependent output. The
gate concerns range declarations versus assignment, not every three-clause
loop transformation, concurrency safety, allocation behavior, or old Go
semantics. A closure still reads its variable when called in both versions.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestLoopBindings$' ./extensions/advanced-core/08-core-loop-binding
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
