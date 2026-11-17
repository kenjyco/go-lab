# core-copy · Observe copied count, destination, and error

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[060 · interface method set](../../../goals/060-interface-method-set.md); [067 · error values](../../../goals/067-error-values.md); [070 · wrapped error](../../../goals/070-wrapped-error.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md); [core-read](../06-core-read/README.md).

## Reserved source boundary

Only `extensions/advanced-core/07-core-copy/contract.go` and
`extensions/advanced-core/07-core-copy/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestCopyContract`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

What does `io.Copy` report when a destination accepts only a prefix?
The preceding reader milestone handles partial input results. Here the
consumer delegates copying to the standard library and checks the public
result rather than predicting internal buffering or interface dispatch.
Goal 070 supplies error identity checking without message matching.

## Official contract

[io.Writer](https://pkg.go.dev/io@go1.27.3#Writer) requires a non-nil error
when fewer bytes are accepted than requested; it must not mutate or retain
the supplied slice. [io.Copy](https://pkg.go.dev/io@go1.27.3#Copy) reports
the copied byte count and first error, with nil error for successful EOF.
It may delegate via `WriterTo` or `ReaderFrom` according to its documented
selection rules. No exact write count, chunk size, allocation count, or
choice of ordinary copy loop is an acceptance condition.

## Planned baseline and causal trace

In `contract.go`, a small function takes `io.Writer` and `io.Reader` and
returns the result of `io.Copy(dst, src)`. Use a fresh
`strings.NewReader("abc")` in the test. The test owns a small scripted writer
with an integer total acceptance limit, an independent destination byte
slice, and a sentinel supplied by `errors.New("limit reached")` in that test.
Do not put mutable sentinel or destination state in package globals.

For each `Write(p)`, accept at most the remaining total limit and copy that
prefix into destination storage. Return the accepted count and nil if all
of this request fit; if any bytes did not fit, return the count and the
same supplied sentinel. A later nonempty request after exhaustion returns
zero and that sentinel; a zero-length request returns zero and nil. Never
mutate or retain the input slice. This shape works regardless of chunking.

The baseline selected limit is 3. The causal observation is that all three
input bytes can reach the destination, then copying reaches normal EOF.
The planned test assertions are `written == int64(3)`, destination exactly
`"abc"`, and `err == nil`, exit 0. EOF is consumed as successful completion,
not returned as the copying error.

## One controlled variation

Change only the writer's selected total limit from 3 to 2. The first two
bytes fit, and the request containing the next byte cannot be fully
accepted. Require `written == int64(2)`, destination exactly `"ab"`, and
`errors.Is(err, sentinel) == true` with non-nil error. If all three bytes
arrive in one write, its valid short return is `(2, sentinel)`; if requests
are split, cumulative acceptance still stops at two. Exact call grouping
is deliberately not part of the oracle.

Pair only the test's expected count, destination, and sentinel-match result
with this input change. The paired test passes, exit 0; keeping baseline
expectations would fail assertions with nonzero exit. Do not replace the
sentinel with a nil short-write error, change the source, retry the lost
suffix, or alter `io.Copy` to satisfy the changed oracle.

## Safety and non-goals

The reader, writer, sentinel, and storage belong to one finite test. Neither
side needs closing, and `io.Copy` itself promises no ownership transfer or
automatic closure of arbitrary streams. Only copied bytes are retained.
No filesystem, network, concurrency, sleeps, global mutation, retry policy,
buffering framework, fast-path instrumentation, or throughput claim.
A fresh reviewer must judge exactly count/destination/error and the Writer
contract, even if an implementation uses a different permitted fast path.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCopyContract$' ./extensions/advanced-core/07-core-copy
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
