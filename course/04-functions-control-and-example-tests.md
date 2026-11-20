# Chapter 04 — Functions, control, and example tests

[Course index](README.md) · Previous: [Bindings, scope, and syntax](03-bindings-scope-and-syntax.md) · Next: [Strings, bytes, and runes](05-strings-bytes-and-runes.md)

## Prerequisites and destination

Bring forward the previous chapter’s distinctions between a variable and its value, declaration and assignment, and same-block reuse and inner-block shadowing. You should also be able to read integer arithmetic and boolean comparisons. Functions and loops connect those ideas into a trace: values enter a function, results reach receiving variables, conditions select or repeat statements, and an executable example preserves an expected result.

## Predict, replay, compare

Use an installed **Go 1.27 or newer**. All commands below start at the repository root, including when repeated in a disposable copy. `GOTOOLCHAIN=local` selects the installed toolchain without downloading another one. This environment-prefix notation is POSIX shell syntax; other shells require their own way to set the same variable.

Before each command, predict stdout and the reason for it. Run the unchanged baseline, then make only the labeled **disposable hypothetical edit** in a disposable copy and repeat the identical command. Compare stdout, stderr, and exit status; capture each command’s status directly rather than masking it with a pipeline or later command. Finally rerun the unchanged baseline. None of these edits belongs in the baseline.

The `go run` programs here are finite and nonblocking: no external timeout is needed. Their successful runs have empty stderr and exit 0. Below, `\n` denotes a newline in exact expected stdout. Test markers are excerpts rather than portable full transcripts; durations vary.

## 1. A call transfers a value into a named computation

Start with [doubling an argument](../lessons/019-function-result/main.go). Extract:

```go
func double(n int) int {
	// Spec: Return statements: n + n supplies the result to the caller.
	return n + n
}
```

Read the pieces separately: `double` names the computation; `n int` declares its parameter; the following `int` specifies one result; the body computes and returns that result. At the source’s call `double(2)`, the argument value 2 initializes the parameter. The return expression adds 2 to 2, and the caller supplies the returned 4 to `fmt.Println`.

Predict before running:

```sh
GOTOOLCHAIN=local go run ./lessons/019-function-result/main.go
```

Expected stdout is `4\n`. **Disposable hypothetical edit:** change only the call argument from 2 to 5. The same body now adds 5 to 5, giving `10\n`. The result changes because the input changed, not because the declaration was rewritten. This computation needs neither recursion nor methods nor variable argument counts.

Trace [assigning to a parameter](../lessons/020-parameter-copy/main.go). Does changing the parameter change the caller’s variable? Extract:

```go
func change(n int) {
	n = 5
	fmt.Println(n)
}
```

The caller declares its own `n` as 2, calls `change(n)`, then prints its own `n`. Predict both lines:

```sh
GOTOOLCHAIN=local go run ./lessons/020-parameter-copy/main.go
```

Expected stdout is `5\n2\n`. Trace two storage locations rather than one spelling:

| Event | Caller’s `n` | Parameter `n` |
| --- | --- | --- |
| Before call | 2 | Not yet initialized |
| Argument assigned to parameter | 2 | 2 |
| Function assignment | 2 | 5 |
| Caller prints after return | 2 | No longer used here |

**Disposable hypothetical edit:** change only the function’s assignment from 5 to 9. Predict `9\n2\n`. Calls assign argument values into parameter storage; assigning this integer parameter does not replace the caller’s integer. Do not generalize that into “all storage reachable through any passed value is independent.” This example establishes only the integer case.

## 2. Results have positions; assignment has phases

Follow [returning a pair](../lessons/021-multiple-results/main.go). Two return positions give two receiving positions. Extract:

```go
func pair(n int) (int, int) {
	return n, n + 1
}
```

The source receives `pair(2)` with `a, b := pair(2)`. The first result initializes `a`; the second initializes `b`. Predict:

```sh
GOTOOLCHAIN=local go run ./lessons/021-multiple-results/main.go
```

Expected stdout is `2 3\n`. **Disposable hypothetical edit:** change only `+ 1` to `+ 2` in the return expression. Now the first position remains 2 while the second becomes 4: `2 4\n`. Matching is positional, not based on the receiving names. Error results and mixed redeclaration are not needed yet.

Compare the destinations in [tuple assignment](../lessons/022-tuple-assignment/main.go). Here the assignment reuses both destinations. Starting with `a=2` and `b=3`, the assignment is `a, b = b, a`.

```sh
GOTOOLCHAIN=local go run ./lessons/022-tuple-assignment/main.go
```

Predict `3 2\n`: the right-hand values are evaluated before stores replace destination values. Conceptually, first retain the old values `(3, 2)`, then store them into `(a, b)`. This explanation does not require adding temporary variables to the source.

**Disposable hypothetical edit:** replace that one tuple assignment with `a = b` followed by `b = a`. Predict `3 3\n`. After the first statement, `a` is already 3; the second statement reads that replacement, not the original 2. Both versions compile and run successfully. The changed result is an ordering consequence, not a runtime failure.

## 3. Receiving values does not always introduce every name

Read [reusing a variable in `:=`](../lessons/023-mixed-short-declaration/main.go). Starting with `var a = 1`, the program uses `a, b := pair(2)` in the same block.

```sh
GOTOOLCHAIN=local go run ./lessons/023-mixed-short-declaration/main.go
```

Predict `2 3\n`. Here `a` is reused with the same type and receives 2; `b` is newly declared and receives 3. The original `a` is not shadowed by another variable in an inner block. Short declaration requires at least one new non-blank variable, not that every variable be new.

**Disposable hypothetical edit:** add only `var b int` immediately before the short declaration. Now neither name is new. Repeating the command produces a **compile failure**, empty stdout, and nonzero exit (observed as 1), because the short declaration introduces no new variables. Paths and line numbers in diagnostics are not portable expectations. This is not a vet rejection, assertion failure, panic, blocking operation, or race: the program never executes.

Read [discarding a result](../lessons/024-discard-result/main.go). Only one return value needs a named destination. Extract:

```go
	a, _ := pair(2)
	fmt.Println(a)
```

```sh
GOTOOLCHAIN=local go run ./lessons/024-discard-result/main.go
```

Predict `2\n`. The blank identifier discards the second result and creates no readable variable. It does not shift the first result into some other position or suppress the call.

**Disposable hypothetical edit:** change only the receiving declaration to `_, a := pair(2)`. Predict `3\n`: `a` now receives the second result, and the first is discarded. In both versions `a` is the new non-blank variable. Deliberate omission is visible, but deciding how to handle an error result comes later.

## 4. A boolean chooses a path; a loop repeatedly asks

Trace [branching at zero](../lessons/025-boolean-branch/main.go). The program holds `n` at zero and tests `n > 0`. The first branch prints `nonnegative`; the else branch prints `nonpositive`.

```sh
GOTOOLCHAIN=local go run ./lessons/025-boolean-branch/main.go
```

Predict `nonpositive\n`, because `0 > 0` is false. **Disposable hypothetical edit:** change only `>` to `>=`, retaining both labels. Now `0 >= 0` is true, so predict `nonnegative\n`. The printed words identify paths; the comparison, not the label, determines whether zero takes a path. Selecting execution does not alter lexical scope: each branch remains a block.

Follow [a condition-only loop](../lessons/026-bounded-loop/main.go). Each iteration tests the loop condition again. The loop initializes `i := 0`, tests `i < 3`, prints `i`, and assigns `i = i + 1` in the body.

```sh
GOTOOLCHAIN=local go run ./lessons/026-bounded-loop/main.go
```

Before observing, trace every condition check:

| Value at check | `i < 3` | Body effect |
| --- | --- | --- |
| 0 | true | Print 0, assign 1 |
| 1 | true | Print 1, assign 2 |
| 2 | true | Print 2, assign 3 |
| 3 | false | No body execution |

Expected stdout is `0\n1\n2\n`. Progress plus a rechecked bound explains termination. **Disposable hypothetical edit:** change only `<` to `<=`. At 3 the body now prints 3 and assigns 4; the next check is false. Predict `0\n1\n2\n3\n`. This is a finite boundary experiment, not an invitation to remove progress and create a blocking experiment.

## 5. Compact spelling must preserve the trace

Trace [the three-clause loop](../lessons/027-three-clause-loop/main.go). Initialization, condition, and update now appear in the header. Extract:

```go
	for i := 0; i < 3; i = i + 1 {
		fmt.Println(i)
	}
```

```sh
GOTOOLCHAIN=local go run ./lessons/027-three-clause-loop/main.go
```

Predict `0\n1\n2\n`: initializer once, condition before each iteration, post assignment after each completed body, then another condition check. The initializer’s `i` is scoped to the `for` statement, including its body.

**Disposable hypothetical edit:** move the initializer before the loop and the post assignment to the end of this simple body, leaving only the condition in the header. The same command gives identical stdout and exit 0. This preserves this body’s execution trace, not every property of the source: the declaration now sits in the enclosing block. Nor is this a general rewrite rule for bodies containing `continue`; that limitation matters even though such bodies are outside this lesson.

Look at [the loop’s post statement](../lessons/028-increment-statement/main.go). The loop uses `i++`.

```sh
GOTOOLCHAIN=local go run ./lessons/028-increment-statement/main.go
```

Predict the same `0\n1\n2\n`. **Disposable hypothetical edit:** replace only `i++` with `i = i + 1`; output and successful exit remain identical. Increment is a **statement**, not a value-producing expression. In this header it supplies the one-step update; it is not a returned value to feed into another computation.

## 6. Preserve the prediction as an executable example

Read the [computation](../lessons/029-executable-example/main.go) and the [example test](../lessons/029-executable-example/main_test.go). Test extract:

```go
func Example() {
	fmt.Println(double(2))
	// Output: 4
}
```

Predict a pass before running the exact command:

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/029-executable-example/main.go ./lessons/029-executable-example/main_test.go
```

Explicit filenames select these two files in the same package. The test harness invokes `Example` and compares its printed output with the `Output` expectation. The anchored selector chooses exactly `Example`; confirm that `=== RUN   Example` appears and that the example passes. A no-tests-matched exit 0 would not establish this result. `-count=1` prevents cached success from replacing execution; `-timeout=5s` bounds the test run. The baseline exits 0 with empty stderr.

**Disposable hypothetical edit:** change only `double`’s implementation from `return n + n` to `return n + 1`, retaining the expectation. The call now prints 3, while the test still expects 4. Repeat the exact command: expect an output-assertion failure and nonzero exit (observed as 1). The mismatch excerpt is:

```text
got:
3
want:
4
```

This is neither compile failure nor vet rejection nor panic: the example ran and its output disagreed. No blocking or race is involved. The supplied Example/Output convention is sufficient; `testing.T` is deferred. One checked input preserves one observation, not a proof of the function for every integer.

## Comprehension checks

1. **Why does changing the parameter assignment to 9 leave the last print at 2?** The assignment targets parameter storage, initialized from the caller’s integer value. It does not target the caller’s variable. Revisit [assigning to a parameter](../lessons/020-parameter-copy/main.go).
2. **Why does the sequential swap lose the original 2?** Its second statement reads `a` after the first statement has replaced it. The tuple assignment instead evaluates both right-hand values before storing. See [tuple assignment](../lessons/022-tuple-assignment/main.go).
3. **Does `_` become the required new variable in the receiving declaration?** No: it discards a result and binds no readable variable. `a` supplies the new non-blank name. See [discarding a result](../lessons/024-discard-result/main.go).
4. **Does the changed Example computation fail to compile?** No. It computes 3 successfully, then fails the retained output expectation of 4. See [computation](../lessons/029-executable-example/main.go) and [test](../lessons/029-executable-example/main_test.go).

The next topic will build on these call, assignment, and control-flow boundaries to reason about richer data. Keep predicting which value is read, which destination is changed, and which statement executes next.
