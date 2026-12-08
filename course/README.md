# Go Lab — Course Index

New to Go Lab? [Install Go and get the course files](../OPERATORS-GUIDE.md#what-you-need).
If you already have both, start below. Follow the chapters in order.

## Try the first example

Open the [addition program](../lessons/001-read-expression/main.go).
What will `fmt.Println(2 + 3)` print? Run it from the folder containing `go.mod`.

```sh
go run ./lessons/001-read-expression/main.go
```

You should see

```text
5
```

[Chapter 01](01-reading-go-expressions.md) traces the expression and gives
you one operand to try changing.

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

Start in the folder containing [go.mod](../go.mod) unless a chapter names
another directory. Predict the result, then run the chapter’s command and
compare. For a test, look for its name in the `RUN` and `PASS` lines.
[Chapter 12](12-testing-vet-and-executable-evidence.md) shows how to read the result.

<a name="create-a-disposable-practice-checkout"></a>

## Try a change

Edit a lesson in your own Go Lab folder, save, and run it again. To retry
the original, use Undo and save. You can do this without making a commit.

## When not to build an abstraction

For ordinary first-match search, use `slices.Index`. The [retained benchmark
samples](13-generics-library-choice-and-benchmarks.md#retained-observations-not-a-new-winner)
cover one workload and do not justify a new data structure. A composition
experiment would need both a justified structure result and a separate
protocol for testing how its parts work together. The evidence supports
neither addition to the course.
