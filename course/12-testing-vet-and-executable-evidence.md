# Chapter 12 — Testing, vet, and executable evidence

[Course index](README.md) · Previous: [Packages, modules, and exports](11-packages-modules-and-exports.md) · Next: [Generics, library choice, and benchmarks](13-generics-library-choice-and-benchmarks.md)

## Prerequisites and the question to ask

Last chapter you asked which files were in the build and which names the package could use. Here the question is: **What established this result, and did the test body run at all?** A running test can compare a returned value or check printed text. A static check can find a problem without running either the program or its tests.

You should be able to trace a function call and return, read an `if` comparison, and follow a `range` loop over a slice of structs. The commands select package directories, not individual files. We'll build on the executable Examples from [Chapter 4](04-functions-control-and-example-tests.md) and introduce the test handle and reporting methods as we use them.

## Replay discipline

Use Go 1.27 or newer and run from the repository root—the directory containing `go.mod`; do edits only in a [disposable practice copy](README.md#create-a-disposable-practice-checkout), repeat the same commands from that copy's root, and restore the baseline before trying another alternative. The quoted selectors are for a POSIX shell or PowerShell; for `cmd.exe`, see the [course shell instructions](../OPERATORS-GUIDE.md#run-tests-that-actually-check-behavior) and use double quotes around the selector instead of single quotes.

In [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages), `-v` shows which test ran, and `-run` selects by name using a regular expression: `^` and `$` require the whole name to match. A successful exit without the named run marker does not establish that the selected test ran. `-count=1` bypasses cached test results, and `-timeout` bounds execution of the test binary, not the preceding build checks.

The observations below were recorded with Go 1.27.3; excerpts omit incidental locations and durations.

## 1. Assert a value without printing it

Start with a function that takes one `int` and returns an `int`. Despite the filename `main.go` and the package name `main`, there is no application entry point here. We'll call `double` from a test instead.

[080-test-assertion/main.go](../lessons/080-test-assertion/main.go)

```go
package main

func double(n int) int {
	return n + n
}
```

`go test` includes files ending in `_test.go` when building the test binary. Both files declare the same package, so the test can call the lowercase `double` directly. The [`testing` package](https://pkg.go.dev/testing#T) describes the test signature: the harness calls `TestDouble` and supplies `t *testing.T`, a pointer to the handle used to report this test's status. The method [`t.Fatalf`](https://pkg.go.dev/testing#T.Fatalf) fills each `%d` with the corresponding integer, logs the message, and marks this test failed. It also stops the goroutine running the test—that is, the execution running this function—so the test does not continue past that call. This is not a panic or an instruction to stop all tests.

[080-test-assertion/main_test.go](../lessons/080-test-assertion/main_test.go)

```go
package main

import "testing"

// The harness supplies *testing.T; its methods report failure without printed-output matching.
func TestDouble(t *testing.T) {
	got := double(2)
	want := 4
	if got != want {
		// Fatalf marks the test failed and stops this test's goroutine.
		t.Fatalf("got %d, want %d", got, want)
	}
}
```

**Predict:** With input `2` and `want` fixed at `4`, what value reaches `got`? Will the failure branch run? Does `double` itself print anything?

```sh
go test -v -count=1 -timeout=10s -run '^TestDouble$' ./lessons/080-test-assertion
```

The harness printed `=== RUN   TestDouble` and reported `--- PASS: TestDouble`; the command exited 0. `double(2)` adds `2 + 2` and returns `4`. Since `got != want` is false, `Fatalf` is skipped. The visible lines came from the harness, not from printing the returned value.

### Controlled change: preserve the oracle, change the computation

What if the calculation changes but the test's expected answer stays fixed? Try this replacement in the practice copy, keeping `TestDouble` unchanged.

In [080-test-assertion/main.go](../lessons/080-test-assertion/main.go)

**Original region**

```go
	return n + n
```

**Replacement region**

```go
	return n + 1
```

**Predict:** On the same command, which two integers will the comparison use? If they differ, what message will the test supply?

The rerun printed `=== RUN   TestDouble`, logged `got 3, want 4`, and reported `--- FAIL: TestDouble`; it exited 1. The new computation returns `3`, so the comparison enters the failure branch. The harness adds a source location to the test's message. This is evidence of a running assertion failing, not a compiler error, vet rejection, or panic.

The value stored in `want` is the **oracle**. It gives the test an expected answer that is independent of the calculation in `double`. Changing both the code and the expected answer to agree on `3` would hide this regression. Even the original passing assertion checks only the input `2`.

## 2. A table multiplies observations, not machinery

The next package has the same computation and an empty `main`. Running `main` would do nothing; the test calls `double` itself.

[081-table-cases/main.go](../lessons/081-table-cases/main.go)

```go
package main

func double(n int) int {
	return n + n
}

func main() {}
```

A table-driven test stores its inputs and expected answers as ordinary Go data. Here the table is a slice of unnamed [`struct`](https://go.dev/ref/spec#Struct_types) values. Each row uses a keyed [composite literal](https://go.dev/ref/spec#Composite_literals): `input: 5, want: 10` names the fields being filled, not assignments made by the test later. In `for _, tc := range cases`, `_` discards the index and `tc` receives a copy of the row's two integers. The loop compares the function's result with that row's `want`.

The new reporting method, [`t.Errorf`](https://pkg.go.dev/testing#T.Errorf), logs a formatted message and marks the test failed but returns to the caller. The loop can therefore check later rows even if an earlier row fails.

[081-table-cases/main_test.go](../lessons/081-table-cases/main_test.go)

```go
package main

import "testing"

func TestDoubleCases(t *testing.T) {
	// An ordinary slice of anonymous structs holds cases of one property.
	cases := []struct {
		input int
		want  int
	}{
		{input: 0, want: 0},
		{input: 2, want: 4},
		{input: 5, want: 10},
	}

	// Range copies each struct's integer fields; the table stays unchanged.
	for _, tc := range cases {
		got := double(tc.input)
		if got != tc.want {
			// Errorf marks failure but continues, reporting every mismatched case.
			t.Errorf("double(%d): got %d, want %d", tc.input, got, tc.want)
		}
	}
}
```

**Predict:** For the rows with inputs `0`, `2`, and `5`, what does `double` return? Which rows, if any, reach `Errorf`, and how many named tests does the harness have to run?

```sh
go test -v -count=1 -timeout=10s -run '^TestDoubleCases$' ./lessons/081-table-cases
```

The harness printed `=== RUN   TestDoubleCases` and reported `--- PASS: TestDoubleCases`; the command exited 0. The results `0`, `4`, and `10` matched the three expectations. The harness ran one named test, not three: the rows are iterations of a loop, not separately named subtests.

Now try changing the computation here while leaving all three expected answers alone.

In [081-table-cases/main.go](../lessons/081-table-cases/main.go)

**Original region**

```go
	return n + n
```

**Replacement region**

```go
	return n + 1
```

**Predict:** With the same selector, which rows now disagree? Does the first disagreement stop the loop, and can the test pass if it returns normally?

The rerun printed `=== RUN   TestDoubleCases`. Here's the value trace behind its reports:

| Input | Fixed expectation | Changed result | Comparison |
| --- | --- | --- | --- |
| 0 | 0 | 1 | mismatch |
| 2 | 4 | 3 | mismatch |
| 5 | 10 | 6 | mismatch |

The test logged these payloads, shown without the harness's source-location prefixes:

```text
double(0): got 1, want 0
double(2): got 3, want 4
double(5): got 6, want 10
```

The harness reported `--- FAIL: TestDoubleCases`; the command exited 1. Each `Errorf` call lets the next iteration proceed, but returning normally at the end does not clear the failed status. Use `Fatalf` instead when it would be inappropriate for the rest of the test to continue. Here the rows don't depend on each other, so seeing every mismatch is useful. Three rows give broader evidence than one without proving the function correct for all inputs.

## 3. Vet can reject the test build before execution

[`fmt.Printf`](https://pkg.go.dev/fmt#Printf) takes a format string followed by a variable number of arguments of type `any`. `any` is an alias for the empty interface, so the signature accepts both an integer and a string in that position. The format string has its own rules: `%d` asks for decimal integer formatting, and the string escape `\n` supplies a newline. That distinction lets a format mistake pass Go's ordinary type checking while still being caught by static analysis. [`go vet`](https://pkg.go.dev/cmd/vet) checks for suspicious constructs such as a mismatch between a `Printf` format and its arguments, without running `main`.

[082-static-format-check/main.go](../lessons/082-static-format-check/main.go)

```go
package main

import "fmt"

// Printf accepts arguments of type any. The format string gives each operand a formatting contract.
func main() {
	fmt.Printf("%d\n", 2)
}
```

An executable [`Example`](https://pkg.go.dev/testing#hdr-Examples) checks a different thing. Here it calls `main`, and `// Output:` tells the testing tool to run the function and compare captured standard output against the lines that follow the directive. This comment is an expectation used at execution, not just a note for a reader. The expected line is `2`; the comparison ignores leading and trailing whitespace, so it does not assert the exact number of trailing newlines.

[082-static-format-check/main_test.go](../lessons/082-static-format-check/main_test.go)

```go
package main

// Example checks the output produced by main.
func Example() {
	main()
	// Output:
	// 2
}
```

**Predict:** Does the argument agree with `%d`, or will vet issue a diagnostic? If the Example runs, what will its call to `main` write, and will that match the directive?

```sh
go vet ./lessons/082-static-format-check
go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/082-static-format-check
```

The explicit `go vet` was silent on standard output and standard error and exited 0. The test command printed `=== RUN   Example`, reported `--- PASS: Example`, and exited 0. `main` wrote `2` and a newline, which the Example captured; the run and pass markers are harness output, not the text printed by `main`. Vet's silence means the enabled checks issued no diagnostic, not that any output was checked by vet.

### Controlled change: valid argument type, suspicious formatting

Leave the format and the executable `Output:` directive unchanged. Swap only the argument in the practice copy, then run the same two commands separately so you can observe both results.

In [082-static-format-check/main.go](../lessons/082-static-format-check/main.go)

**Original region**

```go
	fmt.Printf("%d\n", 2)
```

**Replacement region**

```go
	fmt.Printf("%d\n", "two")
```

**Predict:** Does the argument still satisfy the Go parameter type? Does it satisfy the format verb? Look for whether the test command reaches `=== RUN   Example` or stops before then.

The explicit vet command exited 1 with no standard output. Its standard-error diagnostic included this text (without the location prefix):

```text
fmt.Printf format %d has arg "two" of wrong type string
```

The test command also exited 1, emitted the same diagnostic on standard error, and reported `[build failed]` on standard output. There was no `=== RUN   Example` marker. The compiler's ordinary argument-type check allows a string where `Printf` accepts `any`. But by default [`go test` runs a subset of vet checks](https://pkg.go.dev/cmd/go#hdr-Test_packages), including the printf check, before running tests. That precheck rejected the format mismatch. The build summary does not mean the compiler rejected the argument's type, and it is not evidence of a runtime panic or a failed output comparison: the Example never ran.

## Comprehension checks

1. Why can `TestDouble` call `double` even though the first package has no application `main`?
2. What lets the changed table test report more than one mismatch? Why does returning from the test not make it pass?
3. After the `Printf` edit, what distinguishes a default vet rejection from a failing Example assertion?
4. What can the passing table tell you about `double(7)`? Why keep the existing expectations fixed when changing the computation?

**Answer 1.** `go test` builds a test binary and calls `TestDouble`. The two files declare the same package, so the test can name `double` without it being exported. An application entry point isn't needed.

**Answer 2.** `Errorf` returns after marking the test failed, so the loop reaches the later rows. The harness remembers the failure even though the test function returns normally.

**Answer 3.** The format diagnostic and build-failure summary appear without `=== RUN   Example`. The string satisfies the ordinary `any` parameter type, but the default vet precheck rejects its use with `%d`. A failing output assertion would require the Example to run and compare its captured text.

**Answer 4.** Nothing directly: `7` is not in the table. Fixed expectations make disagreements attributable to the changed computation instead of redefining the expected answers to match it.

## Carry forward the evidence boundary

Compare your runs with the excerpts: which names reached a run marker, and what did each command actually check? A failed assertion tells you the test ran and observed a mismatch; a precheck diagnostic does not. In [Generics, library choice, and benchmarks](13-generics-library-choice-and-benchmarks.md), carry that distinction forward: test what an operation does before measuring how long it takes. A passing test and a timing sample are answers to different questions.
