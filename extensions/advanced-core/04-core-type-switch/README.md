# core-type-switch · Match a typed nil by its dynamic type

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[063 · typed nil interface](../../../goals/063-typed-nil-interface.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md); [core-assert](../03-core-assert/README.md).

## Reserved source boundary

Only `extensions/advanced-core/04-core-type-switch/contract.go` and
`extensions/advanced-core/04-core-type-switch/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestTypeSwitch`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

Does an interface containing a nil pointer match `case nil`? Goal 063
compares typed nil and nil interfaces; `core-assert` checks a specific
dynamic type. This milestone selects among a fixed set of concrete cases
and makes the nil distinction observable without dereferencing a pointer.

## Official contract

[Type switches](https://go.dev/ref/spec#Type_switches) match the interface's
dynamic type. `case nil` matches a nil interface. With
`switch v := x.(type)`, a single-type case gives `v` that specific type;
in `case nil`, `default`, or a multiple-type case, its static type stays
that of the guard expression. These are language rules, independent of
interface representation. No multiple-type case is required here.

## Planned baseline and assertions

Declare `type Count int`. One classifier accepts `any` and uses
`switch v := x.(type)` with cases `int`, `string`, `nil`, `*Count`, and
`default`. Return a small record with fields `label string`, `number int`,
`text string`, and `pointerNil bool`. Each case returns only these values:

| Case | Label | Number | Text | PointerNil |
| --- | --- | --- | --- | --- |
| `int` | `int` | `v` | empty | false |
| `string` | `string` | 0 | `v` | false |
| `nil` | `nil-interface` | 0 | empty | false |
| `*Count` | `count-pointer` | 0 | empty | `v == nil` |
| `default` | `other` | 0 | empty | false |

The baseline table is exactly `[]any{int(7), "go", nil}`. Its planned
record results, in order, are `("int", 7, "", false)`,
`("string", 0, "go", false)`, and `("nil-interface", 0, "", false)`.
Assert the full records and their order. In particular, the string case
uses a statically typed string, while the pointer case can compare its
statically typed pointer with nil.

## One controlled variation

Replace only the final table input `nil` with `(*Count)(nil)`. The first
two records remain identical. The last becomes
`("count-pointer", 0, "", true)`. That interface is non-nil because it
retains dynamic type `*Count`; no pointee access is necessary.

Pair only the final literal expected record with the changed input.
The variation then passes, exit 0. Leaving the baseline oracle unchanged
must produce an assertion mismatch, nonzero exit; it must not panic.
Never relabel `case nil` to disguise an incorrect branch. Keep the default
branch with its specified `other` result, but do not add an unmatched input
as a second controlled experiment. Review that branch statically.

## Safety and non-goals

This is a three-element table in one goroutine with local storage only.
Never dereference the typed nil or invoke a method on it. No resources,
clocks, external input, overlapping interface cases, reflection, or arbitrary
dispatch framework. The acceptance gate establishes these concrete case
selections and binding types, not a recommendation to replace ordinary
method dispatch with a type switch everywhere.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestTypeSwitch$' ./extensions/advanced-core/04-core-type-switch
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
