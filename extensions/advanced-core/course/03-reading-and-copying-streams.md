# Reading and copying streams

A reader has four bytes of space to fill and three bytes of input. How can it take three reads to finish? The buffer length tells you what the reader can return on one call. Its two results tell you what actually happened. Bring the original course's distinction between [byte counts](../../../course/05-strings-bytes-and-runes.md) and [slice storage](../../../course/06-arrays-slices-and-backing-storage.md) to the first experiment.

## Which bytes belong to this read?

[06-core-read specification](../06-core-read/README.md) · [Implementation](../06-core-read/contract.go) · [Test and expectations](../06-core-read/contract_test.go)

The scripted reader holds `"abc"`, an offset, and a limit of two bytes per call. The consumer owns a four-byte scratch buffer `p` and a separate result slice. Notice which line first uses the count.

```go
		n, err := r.Read(p)
		result = append(result, p[:n]...)
		if err == io.EOF {
			return result, nil
		}
```

**Predict the baseline.** With `eofWithLast: false`, the first call supplies `"ab"` and returns `(2, nil)`. The second overwrites the start of `p` with `"c"` and returns `(1, nil)`. The third returns `(0, io.EOF)`. The tracing reader records those three pairs. The consumer returns `"abc"` as bytes and a nil error. Run from the repository root.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestReaderContract$' ./extensions/advanced-core/06-core-read
```

The [Reader contract](https://pkg.go.dev/io@go1.27.3#Reader) permits a short read without an error and permits a positive count alongside an error. Only the first `n` bytes supply data from this call. The reader may use all of `p` as scratch during the call and must release its reference to `p` on return. A consumer that saves a slice of `p` to read later would still share its underlying array. Appending the *elements* into independent storage preserves `"ab"` across the overwrite.

**Move EOF one call earlier.** In a disposable copy set only `eofWithLast` to true. The trace now ends on its second call, `(2, nil), (1, io.EOF)`. Processing the count first saves the final `"c"`. The original trace assertion failed even though the complete payload and nil error still matched. Pair only the expected trace with those two pairs. That variation passed and the unchanged baseline passed again.

**What if four consecutive calls each supplied bytes with nil errors?** Read the rest of `collect`. It processes the fourth result before enforcing its own four-attempt budget. Productive exhaustion returns all accumulated bytes with `errReadAttemptLimit`. A single `(0, nil)` on the nonempty buffer instead triggers its local `io.ErrNoProgress` policy. An actual non-EOF error returns the accumulated bytes and that error. These branches follow from the source. The two scripted traces exercise ordinary completion, and neither call budget nor no-progress policy is a universal Reader rule.

## How much made it to the destination?

[07-core-copy specification](../07-core-copy/README.md) · [Implementation](../07-core-copy/contract.go) · [Test and expectations](../07-core-copy/contract_test.go)

The previous consumer owns each read. Here `copyStream` delegates the transfer to `io.Copy`. The original [error chapter](../../../course/09-variadics-and-error-contracts.md) supplies a way to recognize a particular error through a wrapper. Read the writer in the test to see how one total limit applies across all its calls.

```go
func (w *limitedWriter) Write(p []byte) (int, error) {
	n := min(len(p), w.limit-len(w.dst))
	w.dst = append(w.dst, p[:n]...)
	if n < len(p) {
		return n, w.sentinel
	}
	return n, nil
```

**Predict the baseline.** The source is `strings.NewReader("abc")` and the destination limit is 3. The public result is `int64(3), nil`, and the destination holds `"abc"`. Normal source EOF completes a successful copy.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCopyContract$' ./extensions/advanced-core/07-core-copy
```

Change only `limit := 3` to `limit := 2`. The destination can retain `"ab"`. As soon as a request exceeds its remaining capacity, `Write` returns the count it accepted and the test's sentinel. This satisfies the short-write contract. The original assertions failed on the count, contents, and error. Pair the expected count, destination, and sentinel match with `int64(2)`, `"ab"`, and true. The test also requires a non-nil error in this case. The paired expectations passed. [io.Writer](https://pkg.go.dev/io@go1.27.3#Writer) · [io.Copy](https://pkg.go.dev/io@go1.27.3#Copy)

**Does the observed count tell you how many times `Write` ran?** It counts bytes written. The contract allows delegation through `WriterTo` or `ReaderFrom`, and the assertions need no assumption about call grouping. Both endpoints here live in memory. For an endpoint that needs closing, ownership still comes from the caller's resource protocol. `io.Copy` has no automatic-close contract. [File ownership](../../../course/10-functions-defer-and-file-ownership.md)

[Companion index](README.md) · [Shell setup](../../../OPERATORS-GUIDE.md)
