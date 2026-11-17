# core-promotion · Include promoted methods in the outer method set

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[050 · struct field copy](../../../goals/050-struct-field-copy.md); [052 · pointer copy](../../../goals/052-pointer-copy.md); [053 · nil pointer](../../../goals/053-nil-pointer.md); [058 · value receiver](../../../goals/058-value-receiver.md); [059 · pointer receiver](../../../goals/059-pointer-receiver.md); [060 · interface method set](../../../goals/060-interface-method-set.md); [061 · addressable method call](../../../goals/061-addressable-method-call.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md).

## Reserved source boundary

Only `extensions/advanced-core/09-core-promotion/contract.go` and
`extensions/advanced-core/09-core-promotion/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestPromotedMethods`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

Which outer values implement an interface when a field is embedded?
Goals 058–061 already separate value/pointer receiver method sets from
convenient calls on an addressable variable. Embedding adds promoted
selectors and methods to an outer type; it does not erase that distinction
or turn Go structs into an inheritance hierarchy.

## Official contract

[Struct types](https://go.dev/ref/spec#Struct_types) define promoted method
sets for embedded `T` and `*T`.
[Selectors](https://go.dev/ref/spec#Selectors) choose the unique match at
the shallowest depth; absence or ambiguity at that depth makes a selector
illegal. [Method sets](https://go.dev/ref/spec#Method_sets) and
[calls](https://go.dev/ref/spec#Calls) distinguish implementation from
implicit address-taking. These are language/compiler boundaries, not
runtime reflection or implementation heuristics.

## Planned baseline and assertions

In `contract.go` reserve these small type declarations: `Counter` has field
`N int`; `(c Counter) Value() int` returns `c.N`; `(c *Counter) Inc()`
increments it. `ValueOuter` embeds `Counter`; `PointerOuter` embeds
`*Counter`. Neither outer declares methods of its own. The test initializes
`outer := ValueOuter{Counter: Counter{N: 2}}` and
`pointed := PointerOuter{Counter: &Counter{N: 2}}`, with distinct counters.

| Type | Promoted `Value` | Promoted `Inc` |
| --- | --- | --- |
| `ValueOuter` | yes | no |
| `*ValueOuter` | yes | yes |
| `PointerOuter` | yes | yes |
| `*PointerOuter` | yes | yes |

Use explicit interface initializers to make the compiler verify the rows:
assign `outer`, `&outer`, `pointed`, and `&pointed` separately to
`interface{ Value() int }`, and check all return 2 before mutation.
For increments, the selected line is
`var incrementer interface{ Inc() } = &outer`.
Also assign `pointed` and `&pointed` to separate `interface{ Inc() }`
variables; both must compile. Use `incrementer.Inc()` once and the
pointer-embedding value interface's `Inc()` once; retain the other
initializer only as a compile check with `_ = pointerIncrementer`.

Planned assertions after those calls: `outer.N == 3`, `outer.Value() == 3`,
`pointed.N == 3`, and `pointed.Value() == 3`. Do not read a pre-mutation
value-interface copy of `outer` as if it were a live view. Promoted field
access reaches the embedded counter. These value assertions plus successful
interface assignments give the baseline, exit 0.

## One controlled variation

Change only the selected initializer from `&outer` to `outer`, leaving
its `interface{ Inc() }` destination unchanged. Planned result: compiler
rejection because `ValueOuter` lacks the pointer-receiver `Inc` method in
its method set. The command exits nonzero before `TestPromotedMethods`
runs. Require that specific method-set diagnostic category; do not demand
exact diagnostic wording, line numbers, or an exit-code integer.

Keep all tests and expected values unchanged. There is no paired oracle
edit for this negative compiler case. Calling `outer.Inc()` directly could
be legal because `outer` is addressable, but interface assignment performs
no equivalent address-taking. That explanation is not another variation.
Recheck the unchanged baseline with `&outer` afterward.

## Safety and non-goals

All counters are local and all embedded pointers are initialized non-nil.
The finite calls do not require cleanup. No nil-pointer calls, selector
collisions, override machinery, global mutation, goroutines, services,
clocks, or performance claims. The selector-depth rule is explanatory;
no second ambiguity experiment is authorized. Acceptance establishes the
outer method-set boundary and the stated 2-to-3 mutations only.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestPromotedMethods$' ./extensions/advanced-core/09-core-promotion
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
