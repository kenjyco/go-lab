# One Language Deep — A course in Go

Start with the first program and follow the chapters in order. Each chapter
builds on earlier predictions. You need to be able to open a file and run
a terminal command. You can learn the Go syntax as you go.

## Try the first example

Open the [addition program](../lessons/001-read-expression/main.go).
What line will `fmt.Println(2 + 3)` print? With Go 1.27 or newer installed,
run this from the directory containing `go.mod` in your local source folder:

```sh
go run ./lessons/001-read-expression/main.go
```

You should see

```text
5
```

[Chapter 01](01-reading-go-expressions.md) traces the expression and gives
you one operand to try changing. For host setup and other shells, use
the [first-program instructions](../OPERATORS-GUIDE.md#open-the-repository-and-run-the-first-program).

## Chapters

### Expressions, types and control flow

| Chapter | Central question |
| --- | --- |
| [01 · Reading Go expressions](01-reading-go-expressions.md) | How do operands and operators determine the value that gets printed? |
| [02 · Types, constants, and conversions](02-types-constants-conversions.md) | When must a constant fit a type, and when do you need a conversion? |
| [03 · Bindings, scope, and syntax](03-bindings-scope-and-syntax.md) | Which variable does a name denote, and when does a newline affect parsing? |
| [04 · Functions, control flow, and Example tests](04-functions-control-and-example-tests.md) | How can you trace a call through a branch or loop and check its result? |

### Text, values and shared storage

| Chapter | Central question |
| --- | --- |
| [05 · Strings, bytes, and runes](05-strings-bytes-and-runes.md) | Does this operation report a byte, a byte position, or a decoded rune? |
| [06 · Arrays, slices, and backing storage](06-arrays-slices-and-backing-storage.md) | After copying, reslicing, or appending, which elements still share storage? |
| [07 · Maps, structs, pointers, and parameters](07-maps-structs-pointers-and-parameters.md) | Which changes reach the caller when a function receives a copied value? |

### Methods, errors and ownership

| Chapter | Central question |
| --- | --- |
| [08 · Defined types, methods, and interfaces](08-defined-types-methods-and-interfaces.md) | When can you call a method, and which types satisfy its interface? |
| [09 · Variadics and error contracts](09-variadics-and-error-contracts.md) | What do variadic arguments carry, and which error relationships survive wrapping? |
| [10 · Functions, defer, and file ownership](10-functions-defer-and-file-ownership.md) | When are deferred arguments evaluated, and who closes an acquired file? |

### Packages, testing and library choices

| Chapter | Central question |
| --- | --- |
| [11 · Packages, modules, and exports](11-packages-modules-and-exports.md) | Which files supply a declaration, and which names can a caller import and use? |
| [12 · Testing, vet, and executable evidence](12-testing-vet-and-executable-evidence.md) | Did a test run and fail, or did a static check prevent execution? |
| [13 · Generics, library choice, and benchmarks](13-generics-library-choice-and-benchmarks.md) | What does a first-match test establish, and what can a benchmark measure? |

### Concurrency, synchronization and cancellation

| Chapter | Central question |
| --- | --- |
| [14 · Channels, goroutines, and joins](14-channels-goroutines-and-joins.md) | Does receiving a value tell you that the sending worker has finished? |
| [15 · Select, closure, and channel states](15-select-closure-and-channel-states.md) | What makes a channel operation ready, and how do you recognize exhaustion? |
| [16 · Mutexes, races, and the detector](16-mutexes-races-and-the-detector.md) | What orders conflicting accesses, and what can an instrumented run demonstrate? |
| [17 · Cancellation, cleanup, and ready sets](17-cancellation-cleanup-and-ready-sets.md) | When can a worker stop, and when can the caller safely inspect cleanup results? |

For eleven optional experiments in seven readings, visit the
[advanced-core teaching companion](../extensions/advanced-core/course/README.md).

## Run and interpret

Start at the directory containing [go.mod](../go.mod) unless a chapter names
another directory. Read the linked source, predict the result, then run the
command and compare. If you try an edit, change one thing so you can explain
what made the difference.

A filename after `go run` selects that file. Later programs span multiple
files. Chapter 11 shows when to name two files or use a package path.
Some examples have a silent `main` and show their behavior through a test.
Use the exact named selector and look for the intended `RUN` and `PASS`
markers. An unmatched selector can exit successfully. `-count=1` runs the
test again. A package test runs in its package directory, where Chapter 17’s
file-cleanup test looks for its fixture.

Chapter 13 checks the search result before timing it. Its benchmark command
selects the named benchmarks, skips ordinary tests with `-run '^$'`, and
collects five samples with `-count=5`. Timings vary by run.

Use a separate copy for deliberate failures. A compiler or vet diagnostic,
a failed test assertion, a runtime panic, a blocked operation and a race
report each have a different cause. For blocking experiments use the exact
finite timeout shown. It bounds test execution, so a build timeout alone
cannot establish blocking. Before a race experiment, check target support,
CGO and the required C toolchain. The
[operators guide](../OPERATORS-GUIDE.md#recognize-intended-failures)
shows how to check the diagnostic and exit status.

Use `go env GOROOT` to locate `doc/go_spec.html` and `doc/go_mem.html` in
your installation. Use `go doc` for library contracts and `go help` for tool behavior.
The chapters distinguish language rules, library contracts, tool checks,
test assertions, and measurements. A single passing run cannot replace
those distinctions.

## Create a disposable practice checkout

If you’re editing your own practice file, try the small change, save it,
and run the command again. To restore a simple edit, use Undo in your
editor and save the file again.

If the folder contains work you want to protect, duplicate the whole
folder in your file manager before experimenting. Open the file in the
duplicate and run commands from beside its `go.mod`. You can return to the
original folder whenever you like. This works without Git and includes your
current files. For a copy of committed Git history, see the operators guide.

[Create a standalone practice checkout](../OPERATORS-GUIDE.md#create-a-standalone-practice-checkout)

## When not to build an abstraction

For ordinary first-match search, use `slices.Index`. The [retained benchmark
samples](13-generics-library-choice-and-benchmarks.md#retained-observations-not-a-new-winner)
cover one workload and do not justify a new data structure. A composition
experiment would need both a justified structure result and a separate
protocol for testing how its parts work together. The evidence supports
neither addition to the course.
