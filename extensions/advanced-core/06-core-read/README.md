# core-read · Keep useful bytes before handling EOF

**Draft specification — not implemented.** Stage B defines a future experiment;
all commands and observations below are planned, not execution evidence.
Requires Go 1.27 or newer and the existing root module `example.com/go-lab`
(`go 1.27.0`). No additional module or dependency is needed.

## Direct prerequisites

[030 · string bytes](../../../goals/030-string-bytes.md); [038 · slice extent](../../../goals/038-slice-extent.md); [039 · slice descriptor copy](../../../goals/039-slice-descriptor-copy.md); [045 · copy slice elements](../../../goals/045-copy-slice-elements.md); [060 · interface method set](../../../goals/060-interface-method-set.md); [067 · error values](../../../goals/067-error-values.md); [068 · parse library error](../../../goals/068-parse-library-error.md); [069 · printing results](../../../goals/069-printing-results.md); [078 · local module](../../../goals/078-local-module.md); [080 · test assertion](../../../goals/080-test-assertion.md); [081 · table cases](../../../goals/081-table-cases.md).

## Reserved source boundary

Only `extensions/advanced-core/06-core-read/contract.go` and
`extensions/advanced-core/06-core-read/contract_test.go` are reserved for later
implementation. Both will use package `corecontract`; the latter owns
`TestReaderContract`. Select this directory as a package, not individual files.
These source files do not exist yet; this document is the entire milestone now.

## Question and scope

Can one consumer preserve the final bytes whether EOF arrives with them or
on the following read? Goals 038–039 and 045 distinguish slice descriptors
from independently copied elements; Goals 067–069 interpret library results.
Here the count and error must be interpreted together. Checking `err` first
can discard valid bytes, and saving a slice descriptor can retain an alias
to a buffer the next read overwrites.

## Official contract

[io.Reader](https://pkg.go.dev/io@go1.27.3#Reader) permits short reads and a
positive count together with an error. Only `p[:n]` contains the returned
bytes; a read may use the rest of the buffer as scratch space. EOF may arrive
with the last bytes or on the next read. These are public API rules, not
file or network scheduling observations. `0, nil` does not mean EOF.

## Planned baseline and causal trace

Reserve a test-only scripted reader in `contract_test.go`. Its immutable
payload is `"abc"`, its chunk size is at most two bytes, and its selected
`eofWithLast` setting is initially false. Maintain a local offset.
If exhausted at call entry, return `0, io.EOF`. Otherwise, on nonempty
buffers copy exactly `min(2, len(p), remaining)` bytes, advance the offset,
and return the copied count with nil error in the baseline.
For a zero-length buffer return `0, nil` without advancement unless already
exhausted; the selected consumer always supplies a four-byte buffer.
Never retain `p`. Every positive-length request with data makes progress.

The local consumer in `contract.go` allocates one four-byte scratch buffer
and independent result storage with capacity three. After each read it
first appends a copy of `p[:n]` to the result, then handles the error. EOF
ends successfully; a different error returns both accumulated bytes and
that error. A `0, nil` result with this nonempty buffer ends with
`io.ErrNoProgress` as this bounded specimen's policy, not a universal Reader
requirement. Here `io.ErrNoProgress` identifies a genuine no-progress
result, not the exhaustion of a call budget after productive reads.
Limit this specimen to four read attempts. If all four return positive
counts with nil errors, return the accumulated bytes with a distinct
specimen-specific `errReadAttemptLimit` error, not `io.ErrNoProgress`.
Handle the fourth read's bytes and error before applying this limit, so EOF
on that read still ends successfully. Neither safety branch adds a
controlled variation; the scripted baseline and EOF variation stay unchanged.

Planned scripted baseline calls are `(2, nil)` with `"ab"`, `(1, nil)` with
`"c"`, then `(0, io.EOF)`. At the second read the scratch prefix is overwritten;
only its one-byte prefix is useful. The consumer result must remain exactly
`"abc"`, with nil error. Capture the scripted count/error sequence separately
so the finite input protocol is visible. This trace is the chosen reader's
behavior, not a promised call sequence for all Readers.

## One controlled variation

Change only `eofWithLast` from false to true. The reader returns `io.EOF`
on the same call that supplies its final positive count. The planned read
trace is now `(2, nil)`, `(1, io.EOF)`; a hypothetical subsequent read would
still return `0, io.EOF`, but the consumer stops at the second call.

Keep the consumer and its `"abc"`/nil-error oracle unchanged. Pair only the
literal expected scripted trace with the selected EOF setting. Both tests
pass, exit 0, with distinguishable traces and identical complete output.
An implementation that tests the error before copying would lose `"c"`
and must fail; do not shorten the expected payload. A saved alias such as
`chunks = append(chunks, p[:n])` would not preserve the first chunk across
reuse; actual byte copying is required. No second buffer-corruption edit
is part of this experiment.

## Safety and non-goals

Everything is finite memory owned by one test. The scratch buffer is reused
only after its useful bytes are copied. No files, sockets, closers, goroutines,
clocks, global mutations, or unbounded reads. Distinguish normal EOF from
another error even when both accompany bytes; the non-EOF branch is reviewed
statically, not a second changed case. For ordinary tasks prefer
[io.ReadAll](https://pkg.go.dev/io@go1.27.3#ReadAll) when collecting a bounded
stream, or `io.ReadFull` when a fixed byte count is required. This tiny
script teaches a contract; it is not a reusable I/O framework or an
unbounded-input collection recommendation.

## Planned verification and acceptance

After implementation, use this exact POSIX-shell command from the repository
root (the directory containing `go.mod`):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestReaderContract$' ./extensions/advanced-core/06-core-read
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
