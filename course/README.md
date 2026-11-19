# A course through the accepted Go programs

Learn to predict what a small program does, run it, change one condition,
and explain why the result changes. This course connects the existing
[ordered goals](../goals/README.md) into conceptual chapters. The original
programs and tests remain the executable source of truth; every chapter
links to them and to the corresponding specifications.

Start with Chapter 01. No earlier Go knowledge is assumed, but you should
be able to open a text file, find a directory, and run a terminal command.
Later chapters state the earlier concepts they use. Read the explanation,
make a prediction before running, then answer the comprehension checks.

## Chapters

| Phase | Chapter | Goals |
| --- | --- | --- |
| A | [01 · Reading Go expressions](01-reading-go-expressions.md) | 001–005 |
| A | [02 · Types, constants, and conversions](02-types-constants-conversions.md) | 006–011 |
| A | [03 · Bindings, scope, and syntax](03-bindings-scope-and-syntax.md) | 012–018 |
| A | [04 · Functions, control flow, and Example tests](04-functions-control-and-example-tests.md) | 019–029 |
| B | [05 · Strings, bytes, and runes](05-strings-bytes-and-runes.md) | 030–034 |
| B | [06 · Arrays, slices, and backing storage](06-arrays-slices-and-backing-storage.md) | 035–045 |
| B | [07 · Maps, structs, pointers, and parameters](07-maps-structs-pointers-and-parameters.md) | 046–056 |
| C | [08 · Defined types, methods, and interfaces](08-defined-types-methods-and-interfaces.md) | 057–063 |
| C | [09 · Variadics and error contracts](09-variadics-and-error-contracts.md) | 064–070 |
| C | [10 · Functions, defer, and file ownership](10-functions-defer-and-file-ownership.md) | 071–076 |
| D | [11 · Packages, modules, and exports](11-packages-modules-and-exports.md) | 077–079 |
| D | [12 · Testing, vet, and executable evidence](12-testing-vet-and-executable-evidence.md) | 080–082; 029 revisited |
| D | [13 · Generics, library choice, and benchmarks](13-generics-library-choice-and-benchmarks.md) | 083–088 |
| E | [14 · Channels, goroutines, and joins](14-channels-goroutines-and-joins.md) | 089–095 |
| E | [15 · Select, closure, and channel states](15-select-closure-and-channel-states.md) | 096–099 |
| E | [16 · Mutexes, races, and the detector](16-mutexes-races-and-the-detector.md) | 100–102 |
| E | [17 · Cancellation, cleanup, and ready sets](17-cancellation-cleanup-and-ready-sets.md) | 103–106 |

For seven additional readings on the eleven implemented extension milestones,
see the [advanced-core teaching companion](../extensions/advanced-core/course/README.md).

## Run and interpret

Use an installed Go 1.27 or newer toolchain. This repository's sole module
is `example.com/go-lab`, with `go 1.27.0` in [go.mod](../go.mod); examples
use the standard library without external dependencies. Replays for this
course were checked with Go 1.27.3. Run `go version` to identify yours.

Commands start at the repository root unless a chapter explicitly names
another working directory. The early goals select individual files;
Goal 077 selects two files, and Goal 078 introduces module-aware package
commands. A package test runs with that package's directory as its working
directory, which matters for the fixture in Goal 105. Some lessons have no
printing `main`: use their named tests to observe the claimed behavior.

The commands use POSIX-shell `GOTOOLCHAIN=local` prefixes to select the
installed toolchain. In other shells, set that environment variable using
the shell's own syntax. Do not interpret the prefix as Go code. Test
commands include `-count=1` to avoid cached results and a named selector.
Confirm the intended `RUN` and `PASS` markers: an unmatched selector can
still exit successfully without executing the intended test.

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

Use the [reference map](../.context/README.md) to find the specification,
memory model, `go doc`, and `go help` shipped with your installed version.
The chapters distinguish language rules, library contracts, tool checks,
test assertions, and measurements. A single passing run cannot replace
those distinctions.

## Create a disposable practice checkout

With Git installed, open a POSIX shell (such as sh, bash, or zsh) at the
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

Goals 001–106 are implemented. [Goal 107](../goals/107-structure-evaluation.md)
and [Goal 108](../goals/108-component-composition.md) remain **conditional and
not implemented**. The accepted first-match search evidence supports
`slices.Index` for the ordinary operation; the retained benchmark samples
do not establish a need for another structure. No evidence-motivated
Goal 107 protocol has been selected. Goal 108 requires an accepted Goal 107
result and a separately accepted composition protocol.

That boundary is a useful conclusion about evidence, not another runnable
lesson or a completed capstone. Keep the simplest supported library choice
until an actual requirement justifies a different experiment.
