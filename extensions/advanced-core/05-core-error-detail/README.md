# core-error-detail · Extract structured error detail through wrapping

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[068 · parse library error](../../../goals/068-parse-library-error.md); [070 · wrapped error](../../../goals/070-wrapped-error.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md); [084 · generic search](../../../goals/084-generic-search.md); [core-assert](../03-core-assert/README.md).

## Reserved source boundary

Only `extensions/advanced-core/05-core-error-detail/contract.go` and
`extensions/advanced-core/05-core-error-detail/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestWrappedErrorDetail`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

Can a caller recover the failed numeric input from an error wrapped with
context? Goal 068 checks `Atoi` failure and Goal 070 follows sentinel
identity through `%w`; neither extracts a concrete error's fields. Goal 084
supplies generic call syntax. This experiment asks for structured detail,
without mistaking matching text for a retained error relationship.

## Official contract

Use [errors.AsType](https://pkg.go.dev/errors@go1.27.3#AsType), introduced in
Go 1.26 and included in the Go 1.27 module baseline. It returns a typed match
and true, or that type's zero value and false. Read
[strconv.Atoi](https://pkg.go.dev/strconv@go1.27.3#Atoi),
[NumError](https://pkg.go.dev/strconv@go1.27.3#NumError), and
[fmt.Errorf](https://pkg.go.dev/fmt@go1.27.3#Errorf) for the input and wrapping
contracts. The returned fields and wrapping relationship are library
contracts; the private wrapper's concrete type and full message are not
acceptance targets.

## Planned baseline and assertions

Call `strconv.Atoi("two")` and require a non-nil error. Its dynamic value
is `*strconv.NumError`. Check that directly with comma-ok on the original
error and require non-nil detail with `Num == "two"`.
Wrap that same error with `fmt.Errorf("parse: %w", err)`.

Two inspections of the outer error deliberately ask different questions:

- `direct, directOK := wrapped.(*strconv.NumError)` checks only the outer
  dynamic value. Require `direct == nil` and `directOK == false`.
- `detail, ok := errors.AsType[*strconv.NumError](wrapped)` follows the
  wrapping relationship. Require `ok == true`, `detail != nil`, and
  `detail.Num == "two"`. Check success before reading the field.

The planned oracle is these field/presence assertions, exit 0. The original
parse error remains distinct from its contextual wrapper. No exact formatted
error string is needed.

For reading older Go code, the equivalent pointer-target spelling is
`var detail *strconv.NumError; ok := errors.As(wrapped, &detail)`.
The target passed to [errors.As](https://pkg.go.dev/errors@go1.27.3#As) is a
non-nil pointer to the variable that receives the match, hence
`**strconv.NumError` here. This is explanatory syntax, not a second experiment;
the future named test uses `AsType`.

## One controlled variation

Change only `%w` to `%v` in the `fmt.Errorf` format literal. The parse input,
original error, direct checks, and extraction call stay fixed. Planned result:
`detail == nil`, `ok == false`; the outer direct assertion still gives
`nil, false`, while the original error still exposes `Num == "two"`.
Formatting text has removed the traversable link.

Pair only the expected extraction success/pointer state with this changed
format. Keep original-error and direct-wrapper assertions unchanged. Test
passes with exit 0; an unchanged baseline extraction oracle would instead
fail assertions, nonzero exit. A nil result must not be dereferenced, and
an unrelated panic is never the expected failure category.

## Safety and non-goals

Use local errors and in-memory text only. No resource ownership, global
mutation, external services, sleeps, or I/O is involved. Do not add custom
error types, custom `As` methods, error trees, manual unwrap traversal,
reflection, or message matching. This gate establishes one typed extraction
through one standard wrapper; it does not infer control flow from an error
or justify replacing the standard library with a framework.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestWrappedErrorDetail$' ./extensions/advanced-core/05-core-error-detail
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
