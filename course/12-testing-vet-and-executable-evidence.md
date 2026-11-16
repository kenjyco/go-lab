# Chapter 12 — Testing, vet, and executable evidence

[Course index](README.md) · Previous: [Packages, modules, and exports](11-packages-modules-and-exports.md) · Next: [Generics, library choice, and benchmarks](13-generics-library-choice-and-benchmarks.md)

## Prerequisites and the question to ask

You should be able to trace a function call, compare integers in an `if`, read a slice of structs, and follow a `range` loop. You also need the previous chapter's distinction between a package and a file: the commands here select **package directories**, not individual source files. Pointer parameters and method calls explain the spelling `t *testing.T` and `t.Fatalf(...)`; variadic `any` arguments explain why a format error can escape ordinary type checking.

Executable `Example` tests first appeared at [Goal 029](../goals/029-executable-example.md), discussed in [Chapter 4](04-functions-control-and-example-tests.md). Goal 080 introduces the full `testing.T` API, not the first executable test in the course. Here we connect three kinds of evidence: an assertion about a returned value, several assertions driven by a table, and a static question about a format string. The recurring question is **what actually established the result—and did the test body execute at all?**

Our sources are [Goal 080](../goals/080-test-assertion.md) with its [implementation](../lessons/080-test-assertion/main.go) and [test](../lessons/080-test-assertion/main_test.go), [Goal 081](../goals/081-table-cases.md) with its [implementation](../lessons/081-table-cases/main.go) and [test](../lessons/081-table-cases/main_test.go), and [Goal 082](../goals/082-static-format-check.md) with its [program](../lessons/082-static-format-check/main.go) and [Example](../lessons/082-static-format-check/main_test.go).

## Replay discipline

Start all commands at the **repository root**, or the root of a disposable copy. Use installed **Go 1.27 or newer**. `GOTOOLCHAIN=local` selects the installed toolchain rather than downloading another. These prefixes use POSIX shell notation; other shells need their own syntax for setting the same environment variable.

Before each run, predict its result. For every controlled change, keep the baseline untouched and edit only a **disposable copy**. Repeat the exact command there, inspect stdout, stderr, and exit status directly, then rerun the unchanged baseline. Do not combine changes or hide a failure behind a successful pipeline.

The commands retain the selectors and test timeouts from [080](../goals/080-test-assertion.md), [081](../goals/081-table-cases.md), and [082](../goals/082-static-format-check.md). `-v` makes the named execution visible; the anchors in `-run '^TestDouble$'`, for example, select that complete name. `-count=1` prevents reuse of a cached successful test result. A zero exit with no matching test is not evidence that the intended assertion passed. The test timeout bounds the test binary's execution, not every preceding build step. These examples do not block; no external timeout utility is needed.

Test markers below are **excerpts**, not full portable transcripts. Durations vary, as can diagnostic paths and line numbers. Baseline test runs exit 0 with empty stderr. Their visible output is harness reporting, not application output.

## 1. Assert a value without printing it

Read [080's implementation](../lessons/080-test-assertion/main.go) alongside [its test](../lessons/080-test-assertion/main_test.go) and [specification](../goals/080-test-assertion.md). Despite its filename, `main.go` contains **no `main` function**. It declares `double`, returning `n + n`. Observe the operation through `TestDouble`, not by trying to run an application.

Test-body extract:

```go
	got := double(2)
	want := 4
	if got != want {
		// Fatalf marks the test failed and stops this test's goroutine.
		t.Fatalf("got %d, want %d", got, want)
	}
```

The test's signature is `func TestDouble(t *testing.T)`. The test harness supplies the pointer; the test does not construct it. Because both files declare `package main`, the test can call the package's lowercase `double`. The `_test.go` file contributes test code when `go test` builds the package's test binary.

**Predict:** what is printed by the function itself? Will the failure method be called?

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestDouble$' ./lessons/080-test-assertion
```

Expected marker excerpt:

```text
=== RUN   TestDouble
```

The run then reports `TestDouble` passing and exits 0. Trace the data: `double(2)` binds `n` to 2, computes 4, and returns it into `got`. `want` is independently fixed at 4. The comparison is false, so `Fatalf` is skipped. Nothing in this path prints the returned value. The assertion establishes the tested equality without requiring a person to inspect a printed 4.

### Controlled change: preserve the oracle, change the computation

In a disposable copy, make this **disposable hypothetical edit** to [080's implementation](../lessons/080-test-assertion/main.go): replace only `return n + n` with `return n + 1`. Leave the test unchanged and repeat the exact command above, as prescribed by [Goal 080](../goals/080-test-assertion.md).

**Predict:** `double(2)` now returns 3. The comparison becomes true, and the failure message's payload is:

```text
got 3, want 4
```

The observed command exits 1 and reports `TestDouble` failing. The harness adds a source location and test summaries; those are not part of the message supplied by the test. This is an **executed assertion failure**, not compiler rejection, vet rejection, or a panic.

`Fatalf` logs the formatted message, marks failure, and stops the goroutine running this test through `FailNow`. It does not mean “panic,” nor does it terminate all possible test goroutines or the whole test suite immediately. Here there are no additional goroutines to manage. This distinction follows the method contract used by [080's test](../lessons/080-test-assertion/main_test.go) and required by [080's goal](../goals/080-test-assertion.md).

Why freeze `want`? If the changed implementation and expected result were both changed to 3, a passing result would no longer detect this regression. The controlled experiment holds the oracle—the expected answer—constant. Even the unchanged passing test establishes only this one input/output observation; it is not a proof for every integer.

## 2. A table multiplies observations, not machinery

[Goal 081](../goals/081-table-cases.md) keeps the same computation in [main.go](../lessons/081-table-cases/main.go), but [main_test.go](../lessons/081-table-cases/main_test.go) supplies three cases. Its `main` is empty and silent; running that entry point would not execute the test.

Table extract:

```go
	cases := []struct {
		input int
		want  int
	}{
		{input: 0, want: 0},
		{input: 2, want: 4},
		{input: 5, want: 10},
	}
```

This is ordinary Go data: a slice whose element type is an anonymous struct with two integer fields. There is no special table-test syntax. The loop takes each copied struct as `tc`, calls `double(tc.input)`, and compares with `tc.want`. Copying these integer fields does not mutate the table.

Failure-reporting extract:

```go
			t.Errorf("double(%d): got %d, want %d", tc.input, got, tc.want)
```

**Predict all three comparisons before running:** for inputs 0, 2, and 5, `n + n` produces 0, 4, and 10. Every comparison should match.

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestDoubleCases$' ./lessons/081-table-cases
```

The result reports `TestDoubleCases` running and passing, exit 0. It does not report three independently named tests: there is one test function containing a loop, with no subtest hierarchy.

Now make the same **disposable hypothetical edit**, only in [081's implementation](../lessons/081-table-cases/main.go): replace `return n + n` with `return n + 1`. Keep the table fixed and repeat the exact 081 command, following [its specification](../goals/081-table-cases.md).

**Predict before observation:** does the first mismatch stop the loop? The complete value trace is:

| Input | Fixed expectation | Changed result | Comparison |
| --- | --- | --- | --- |
| 0 | 0 | 1 | mismatch |
| 2 | 4 | 3 | mismatch |
| 5 | 10 | 6 | mismatch |

The observed failure messages have these payloads, with harness source-location prefixes omitted:

```text
double(0): got 1, want 0
double(2): got 3, want 4
double(5): got 6, want 10
```

The command exits 1. `Errorf` logs and marks failure **without stopping this test's execution**, allowing the remaining loop iterations to report their mismatches. Returning normally at the end cannot erase that failed status. Contrast this with `Fatalf` in [080](../lessons/080-test-assertion/main_test.go): stopping the current test is useful when continuing is inappropriate; [081](../goals/081-table-cases.md) instead uses independent cases to collect useful failure context.

Three cases broaden the evidence but remain three cases. This table neither exhausts integer inputs nor introduces fuzzing, concurrency checks, or a general proof. Its value is that the same comparison is applied consistently while messages identify which input disagreed.

## 3. Vet can reject the test build before execution

[Goal 082](../goals/082-static-format-check.md) changes the question from “what did execution return?” to “does this format string agree with its argument?” The [program](../lessons/082-static-format-check/main.go) contains this extract:

```go
	fmt.Printf("%d\n", 2)
```

The [test file](../lessons/082-static-format-check/main_test.go) contains this function extract:

```go
func Example() {
	main()
	// Output:
	// 2
}
```

Here the `Example` calls `main`, and the testing harness compares its output with the `Output:` comment. Unlike `TestDouble`, this test uses an observable text result rather than a `*testing.T` assertion. The expected application output is exactly `2` followed by a newline; it is captured for comparison, not necessarily displayed as a standalone line in the passing test report.

**Predict the two commands separately:** should static analysis print anything, and should the Example execute successfully?

```sh
GOTOOLCHAIN=local go vet ./lessons/082-static-format-check
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/082-static-format-check
```

The baseline `go vet` is silent on both stdout and stderr, exit 0. The test then reports `Example` running and passing, exit 0. These results establish different claims: no diagnostic from the enabled static checks, and agreement with the expected output on this execution.

### Controlled change: valid argument type, suspicious formatting

Make this **disposable hypothetical edit** only in [082's program](../lessons/082-static-format-check/main.go): change the `Printf` argument from integer `2` to string `"two"`. Keep the format string and Example unchanged. Repeat both exact baseline commands in the disposable copy, inspecting each result independently, as [Goal 082](../goals/082-static-format-check.md) requires.

**Predict:** is a string illegal as an argument to `Printf`? No: its variadic arguments accept `any`. Ordinary type checking permits the call. But the printf analyzer relates the constant `%d` verb to the actual argument and diagnoses the string as inappropriate for that integer formatting operation.

Observed results:

- Explicit `go vet` exits 1, with no stdout and a format/type-mismatch diagnostic on stderr.
- `go test` also exits 1, reports `[build failed]`, and emits the format diagnostic. There is no `=== RUN   Example` marker.

That second result is **default vet rejection during the test build**, not compiler rejection and not an executed failing Example. `go test` runs a high-confidence subset of vet checks, including printf analysis, before running the test binary. The displayed build-failure summary names the failed stage of the overall command; it does not prove a Go type error. Do not infer an output mismatch or runtime panic from a test body that never ran.

Vet's silence in the baseline is also limited evidence. It does not prove arithmetic correctness or all possible program properties. Conversely, a format diagnostic is not a race report, blocking observation, or runtime failure. [082's source and Example](../lessons/082-static-format-check/main_test.go) deliberately keep static analysis and executable output checking separate, as [its goal](../goals/082-static-format-check.md) specifies.

## Comprehension checks

1. **Does 080 need an application `main` to test `double`?** No. The harness builds a test binary and calls `TestDouble`; [080's implementation](../lessons/080-test-assertion/main.go) has no `main`. Its [test](../lessons/080-test-assertion/main_test.go) and [goal](../goals/080-test-assertion.md) specify the observation point.
2. **Why are there three messages after the 081 edit rather than just one?** Each row mismatches, and `Errorf` records failure without stopping the loop. The [test](../lessons/081-table-cases/main_test.go) uses ordinary sequential iteration, as [Goal 081](../goals/081-table-cases.md) requires. Normal return does not restore success.
3. **Does `[build failed]` in changed 082 prove the compiler rejected a string argument?** No. The call accepts an `any` argument; the default printf vet check rejects the mismatch before execution. Inspect [the call](../lessons/082-static-format-check/main.go), [the Example](../lessons/082-static-format-check/main_test.go), and [Goal 082](../goals/082-static-format-check.md). The absent run marker matters.
4. **Does a passing table prove `double` correct for every integer?** No. [081's table](../lessons/081-table-cases/main_test.go) checks three concrete expectations. [Its specification](../goals/081-table-cases.md) asks for several cases, not exhaustive verification. Holding those expectations fixed makes the controlled regression meaningful.

## Carry forward the evidence boundary

First ask whether the test binary ran. Then ask what it checked: a value, several cases, or output text. Keep static diagnostics separate from executed assertions, and keep every intentional change out of the baseline. Next, [Generics, library choice, and benchmarks](13-generics-library-choice-and-benchmarks.md) applies the same discipline to reusable operations and measurements: a passing test and a timing sample answer different questions.
