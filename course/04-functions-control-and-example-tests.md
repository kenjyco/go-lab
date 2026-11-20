# Chapter 04 — Functions, control, and example tests

[Course index](README.md) · Previous: [Bindings, scope, and syntax](03-bindings-scope-and-syntax.md) · Next: [Strings, bytes, and runes](05-strings-bytes-and-runes.md)

## Prerequisites and destination

Bring forward the previous chapter’s distinctions between a variable and its value, declaration and assignment, and same-block reuse and inner-block shadowing. You should also be able to read integer arithmetic and boolean comparisons. Functions and loops connect those ideas into a trace: values enter a function, results reach receiving variables, conditions select or repeat statements, and an executable example preserves an expected result.

## Read and run

Use Go 1.27 or newer. Run each command from the directory containing
`go.mod`. Before you run a file, follow each value from the call to the
line that prints it. For a loop, write down one line for each iteration.

Try the optional changes one at a time. Use a separate
[practice copy](README.md#create-a-disposable-practice-checkout) for the
deliberate compiler rejection and the failing Example test.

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
go run ./lessons/019-function-result/main.go
```

```text
4
```

**Try it.** Change the call argument from 2 to 5. The same function now adds 5 to 5 and returns 10 to the caller, which prints it.

Trace [assigning to a parameter](../lessons/020-parameter-copy/main.go). Does changing the parameter change the caller’s variable? Extract:

```go
func change(n int) {
	n = 5
	fmt.Println(n)
}
```

The caller declares its own `n` as 2, calls `change(n)`, then prints its own `n`. Predict both lines:

```sh
go run ./lessons/020-parameter-copy/main.go
```

```text
5
2
```

The two declarations give the name `n` two different places to store a value.

| Event | Caller’s `n` | Parameter `n` |
| --- | --- | --- |
| Before call | 2 | Not yet initialized |
| Argument assigned to parameter | 2 | 2 |
| Function assignment | 2 | 5 |
| Caller prints after return | 2 | No longer used here |

**Try it.** Change the assignment inside `change` from 5 to 9. Which line
will change?

```text
9
2
```

The function assigns to its own integer parameter. The caller still has 2
when the function returns.

## 2. Results have positions; assignment has phases

Follow [returning a pair](../lessons/021-multiple-results/main.go). Two return positions give two receiving positions. Extract:

```go
func pair(n int) (int, int) {
	return n, n + 1
}
```

The source receives `pair(2)` with `a, b := pair(2)`. The first result initializes `a`; the second initializes `b`. Predict:

```sh
go run ./lessons/021-multiple-results/main.go
```

```text
2 3
```

**Try it.** Change `+ 1` to `+ 2` in the return expression. The line becomes `2 4`. The first result still goes to `a`, and the second goes to `b`.

Compare the destinations in [tuple assignment](../lessons/022-tuple-assignment/main.go). Here the assignment reuses both destinations. Starting with `a=2` and `b=3`, the assignment is `a, b = b, a`.

```sh
go run ./lessons/022-tuple-assignment/main.go
```

```text
3 2
```

Go evaluates the right-hand values first. It reads the old `b` and `a`,
then stores those values in `a` and `b`.

**Try it.** Replace the tuple assignment with `a = b` on one line and
`b = a` on the next. Now the second statement reads the value just
assigned to `a`. The line becomes `3 3`.

## 3. Receiving values does not always introduce every name

Read [reusing a variable in `:=`](../lessons/023-mixed-short-declaration/main.go). Starting with `var a = 1`, the program uses `a, b := pair(2)` in the same block.

```sh
go run ./lessons/023-mixed-short-declaration/main.go
```

```text
2 3
```

Here `a` already exists in the same block and receives 2. The declaration
introduces `b`, which receives 3.

**Try it in a copy.** Add `var b int` immediately before the short
declaration. Both names now exist. The compiler reports that there are no
new variables on the left of `:=`. The command exits nonzero before the
program can print either value.

Read [discarding a result](../lessons/024-discard-result/main.go). Only one return value needs a named destination. Extract:

```go
	a, _ := pair(2)
	fmt.Println(a)
```

```sh
go run ./lessons/024-discard-result/main.go
```

```text
2
```

The blank identifier `_` discards the second result. **Try it.** Change
the declaration to `_, a := pair(2)`. Now `a` receives the second result
and the program prints `3`. In both declarations, `a` supplies the new
non-blank variable.

## 4. A boolean chooses a path; a loop repeatedly asks

Trace [branching at zero](../lessons/025-boolean-branch/main.go). The program holds `n` at zero and tests `n > 0`. The first branch prints `nonnegative`; the else branch prints `nonpositive`.

```sh
go run ./lessons/025-boolean-branch/main.go
```

```text
nonpositive
```

At zero, `n > 0` is false, so the `else` branch runs. **Try it.** Change
`>` to `>=` and keep both labels. Zero now satisfies the condition and
the program prints `nonnegative`.

Follow [a condition-only loop](../lessons/026-bounded-loop/main.go). Each iteration tests the loop condition again. The loop initializes `i := 0`, tests `i < 3`, prints `i`, and assigns `i = i + 1` in the body.

```sh
go run ./lessons/026-bounded-loop/main.go
```

Before observing, trace every condition check:

| Value at check | `i < 3` | Body effect |
| --- | --- | --- |
| 0 | true | Print 0, assign 1 |
| 1 | true | Print 1, assign 2 |
| 2 | true | Print 2, assign 3 |
| 3 | false | No body execution |

```text
0
1
2
```

**Try it.** Change only `<` to `<=`. Predict the last line.

```text
0
1
2
3
```

At 3 the body runs once more. The update takes `i` to 4, where the
condition becomes false. Keep the update and the finite bound in place.

## 5. Compact spelling must preserve the trace

Trace [the three-clause loop](../lessons/027-three-clause-loop/main.go). Initialization, condition, and update now appear in the header. Extract:

```go
	for i := 0; i < 3; i = i + 1 {
		fmt.Println(i)
	}
```

```sh
go run ./lessons/027-three-clause-loop/main.go
```

```text
0
1
2
```

The initializer runs once. Go checks the condition before each iteration
and runs the post statement after each completed body. The header declares
`i` in the scope of the `for` statement, including its body.

**Try it.** Move the initializer before the loop and the update to the end
of this simple body. The same three lines print, but `i` now belongs to
the enclosing block. A body containing `continue` would need separate
reasoning because it could skip an update placed at the end of the body.

Look at [the loop’s post statement](../lessons/028-increment-statement/main.go). The loop uses `i++`.

```sh
go run ./lessons/028-increment-statement/main.go
```

```text
0
1
2
```

**Try it.** Replace `i++` with `i = i + 1`. Each iteration still advances
`i` by one, so you see the same three lines. In Go, increment is a
statement. It updates `i` without producing an expression value.

## 6. Preserve the prediction as an executable example

Read the [computation](../lessons/029-executable-example/main.go) and the [example test](../lessons/029-executable-example/main_test.go). Test extract:

```go
func Example() {
	fmt.Println(double(2))
	// Output: 4
}
```

What value does `double(2)` return to `fmt.Println`, and will its printed line match `// Output: 4`? Run this command from the root in a POSIX shell. For PowerShell and cmd syntax, see the [operators guide](../OPERATORS-GUIDE.md#run-tests-that-actually-check-behavior).

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/029-executable-example/main.go ./lessons/029-executable-example/main_test.go
```

Explicit filenames select these two files in the same package. The test harness invokes `Example` and compares its printed output with the `Output` expectation. The anchored selector chooses exactly `Example`; confirm that `=== RUN   Example` appears and that the example passes. A no-tests-matched exit 0 would not establish this result. `-count=1` prevents cached success from replacing execution; `-timeout=5s` bounds the test run. The baseline exits 0 with empty stderr.

**Try it in a copy.** Change only `double`’s implementation from `return n + n` to `return n + 1`, retaining the expectation. The call now prints 3, while the test still expects 4. Repeat the exact command: expect an output-assertion failure and nonzero exit (observed as 1). The mismatch excerpt is:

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
