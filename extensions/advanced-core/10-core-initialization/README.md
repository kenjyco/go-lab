# core-initialization · Observe initialization before main

**Draft specification — not implemented.** This Stage B document specifies
planned source and observations; no initialization experiment has run.
Requires Go 1.27 or newer and the existing sole root module
`example.com/go-lab`, with `go 1.27.0` in `go.mod`.

## Direct prerequisites

[019 · Function results](../../../goals/019-function-result.md);
[057 · Defined types and aliases](../../../goals/057-defined-type-alias.md);
[077 · Package file selection](../../../goals/077-package-files.md);
[078 · One local module](../../../goals/078-local-module.md);
[079 · Exported operations](../../../goals/079-exported-operation.md).
For connected package instruction see
[Chapter 11](../../../course/11-packages-modules-and-exports.md).
No other extension is required.

## Question and scope

Why can a later-declared variable initialize first, and what finishes before
`main` begins? Goals 077–079 establish file selection, imports, and exported
names. They do not trace dependency-driven variable initialization or `init`
functions. The misconception is that declarations always initialize in text
order, or that calling `main` in a test repeats program startup.

## Official contract

[Package initialization](https://go.dev/ref/spec#Package_initialization)
selects the earliest declared variable whose dependencies are ready, then
runs the package's `init` functions. Dependency analysis follows lexical
references within that package, including references in called function
bodies; equal runtime values do not erase a lexical dependency.
[Program initialization and execution](https://go.dev/ref/spec#Program_initialization_and_execution)
initializes imported packages before their importer and invokes `main`
after initialization. These are language rules. This experiment avoids
cross-file declaration order and makes no linker scheduling claim.

## Reserved source boundary and exact shape

Reserve only these future files:

- `extensions/advanced-core/10-core-initialization/main.go`, package `main`.
- `extensions/advanced-core/10-core-initialization/seed/seed.go`, package `seed`.

Neither source file nor the future `seed` directory exists in Stage B.
No test file, fixture, second module, or initialization helper package is
needed. The import in `main.go` will be
`example.com/go-lab/extensions/advanced-core/10-core-initialization/seed`.

In `seed.go`, declare these variables in this exact order in the same file:

```go
var A = mark("seed.A", B)
var B = mark("seed.B", 2)
```

The local function `mark(label string, value int) int` calls
`fmt.Println(label)` and returns `value`. Its body must not reference `A`,
`B`, or any other package variable; no shared event accumulator is used.
One `func init()` calls `fmt.Println("seed.init")` and does nothing else.

In `main.go`, declare `var M = mark("main.var", seed.A)`. Its own local
`mark` has the same print-and-return shape and no package-variable
references. One `init` prints `main.init`; `main` prints `main` and returns.
These are two local functions in separate packages, not a shared framework.
All program-produced output is from these explicit print calls.

## Planned baseline and causal trace

`A` occurs first but references uninitialized `B`. Initialize `B` first,
printing `seed.B` and storing 2; then initialize `A`, printing `seed.A` and
storing 2. After seed variables, run its `init`. Only then initialize `M`
from `seed.A`, run main package `init`, and enter `main`.

The planned fresh-process stdout oracle is exactly these six lines, each
ending in a newline, with no other stdout and empty stderr:

```text
seed.B
seed.A
seed.init
main.var
main.init
main
```

Expected command exit is 0. Both seed variables and `M` have value 2 by
construction; the observed lesson is initialization order, not a changed
numeric result. Output is an application trace predicted from language
semantics, not an observation already collected.

## One controlled variation

Replace only the `B` argument in `var A = mark("seed.A", B)` with literal
`2`. Keep declaration order, both mark bodies, imports, and every print
unchanged. The value stays 2 but the lexical dependency disappears. `A`
is now the earliest ready declaration. Planned stdout becomes exactly:

```text
seed.A
seed.B
seed.init
main.var
main.init
main
```

Exit remains 0 and stderr empty. Compare against this explicit changed
stdout oracle; no test edits are involved. If `mark` accidentally refers
to `B`, changing only the argument would not remove the dependency, so
reviewing its full body is part of acceptance. Do not move declarations
or infer ordering from filename sorting.

## Planned verification and acceptance

After implementation, run from the repository root in a POSIX shell:

```sh
GOTOOLCHAIN=local go run ./extensions/advanced-core/10-core-initialization
```

Use the identical package-oriented command for baseline, the one edit in
a disposable repository copy containing both implemented files, and the
unchanged baseline recheck. Each invocation starts a fresh executable
process, even when compilation is cached. Capture stdout, stderr, and the
command's own exit status. A test that calls `main()` after startup cannot
establish either oracle. Missing imports, compile errors, nonzero exit, or
extra lines are failures, not alternate valid initialization observations.

A fresh-checkout reviewer must inspect the exact two-file membership,
all declaration dependencies, and all six lines in each fresh-process
result. Confirm the baseline again in a new process. The installed compiler
must meet the module minimum. On other shells set `GOTOOLCHAIN` to `local`
using native syntax and use the same Go arguments. No replay is claimed
for these absent sources in Stage B.

## Safety and non-goals

This is a finite program with no loops or waiting and assumes functioning
stdout. Package variables are initialized once and are not mutated later;
there are no environment changes or external application state changes.
No files, sockets, cleanup handles, init goroutines, cycles, blank-import
registries, module loaders, services, timers, or sleeps. The gate explains
one dependency removal and the imported-package boundary, not every
possible hidden dependency or order across multiple files.

[Advanced core index](../README.md) · [Tool and shell setup](../../../OPERATORS-GUIDE.md)
