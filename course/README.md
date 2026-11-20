# One Language Deep — A course in Go

Start with the first program and follow the chapters in order. Each chapter
builds on earlier predictions. You need to be able to open a file and run
a terminal command. You can learn the Go syntax as you go.

## Try the first example

Open the [addition program](../lessons/001-read-expression/main.go).
What line will `fmt.Println(2 + 3)` print? With Go 1.27 or newer installed,
run this from the directory containing `go.mod` in your local source folder:

```sh
GOTOOLCHAIN=local go run ./lessons/001-read-expression/main.go
```

Look for `5` followed by a newline, empty stderr, and exit status 0.
[Chapter 01](01-reading-go-expressions.md) traces the expression and gives
you one operand to change in a copy. For host setup and other shells, use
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

Use an installed Go 1.27 or newer toolchain. This repository's sole module
is `example.com/go-lab`, with `go 1.27.0` in [go.mod](../go.mod); examples
use the standard library without external dependencies. Replays for this
course were checked with Go 1.27.3. Run `go version` to identify yours.

Commands start at the repository root unless a chapter explicitly names
another working directory. The opening examples select individual files. Chapter 11 selects two files
for one build, then imports a package from the same module. A package test runs with that package's directory as its working
directory, which matters for the file-cleanup test in Chapter 17. Some lessons have no
printing `main`: use their named tests to observe the claimed behavior.

The commands use POSIX-shell `GOTOOLCHAIN=local` prefixes to select the
installed toolchain. In other shells, set that environment variable using
the shell's own syntax. Do not interpret the prefix as Go code. Ordinary named-test
commands include `-count=1` to avoid cached results and a named selector.
Confirm the intended `RUN` and `PASS` markers: an unmatched selector can
still exit successfully without executing the intended test. Chapter 13 first
checks the search contract, then uses `-run '^$'` and `-count=5` to skip
ordinary tests and collect five samples for each selected benchmark.

Make a disposable copy of the repository for every controlled source
change. Start with the unchanged baseline, edit only the stated condition
in the copy, capture the command's own exit status, and rerun the unchanged
baseline. Keep failed experiments out of your original source. Blocking
experiments use the stated finite test timeout; do not launch an unbounded
blocked program. A test timeout bounds test execution, not compilation.

A printed value, a compile rejection, a vet diagnostic, an assertion
failure, a panic, a bounded blocked operation, and a race report establish
different claims. Exact program output is shown where verified; test
elapsed times, paths, stack addresses, scheduling, and benchmark timings
are observations rather than portable constants. For `-race`, establish
supported instrumentation and its C-toolchain requirements before treating
a successful instrumented test as evidence.

Use `go env GOROOT` to locate `doc/go_spec.html` and `doc/go_mem.html` in
your installation. Use `go doc` for library contracts and `go help` for tool behavior.
The chapters distinguish language rules, library contracts, tool checks,
test assertions, and measurements. A single passing run cannot replace
those distinctions.

## Create a disposable practice checkout

If you have a supplied source folder, duplicate the whole folder in a
temporary location outside the original. Open a terminal in the copy beside
its `go.mod`, make the indicated edit there, and return to the original
folder for the unchanged recheck. This works without Git and includes the
files as they stand.

To practice from the committed version of a local Git repository, open a POSIX shell (such as sh, bash, or zsh) at the
root of your existing local repository—the directory containing `go.mod`.
Run these commands in the same terminal, stopping if any command fails:

```sh
original=$(pwd -P)
practice_dir=$(mktemp -d "${TMPDIR:-/tmp}/go-lab-practice.XXXXXX") &&
  git clone --no-hardlinks "$original" "$practice_dir/go-lab" &&
  cd "$practice_dir/go-lab" &&
  pwd
```

This copies the local repository's committed history and checks out its
current branch; uncommitted edits and untracked files are not copied.
No remote server is needed. `--no-hardlinks` keeps the copy's Git files
independent. Confirm that `pwd` shows the new practice directory, then run
chapter commands and make experimental edits there. Those edits do not
change the original checkout. Keep this terminal open so the variables
remain available, and do not push from the practice copy.

When finished, save any notes you want to keep, then return to the original:

```sh
cd "$original"
printf 'Practice folder to discard: %s\n' "$practice_dir"
```

In your file manager, delete only the temporary folder printed above,
including its `go-lab` copy. Check the full path before deleting; keep the
original repository. Repeat the setup for a fresh experiment.

## When not to build an abstraction

For ordinary first-match search, use `slices.Index`. The [retained benchmark
samples](13-generics-library-choice-and-benchmarks.md#retained-observations-not-a-new-winner)
cover one workload and do not justify a new data structure. A composition
experiment would need both a justified structure result and a separate
protocol for testing how its parts work together. The evidence supports
neither addition to the course.
