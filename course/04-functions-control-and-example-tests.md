# Chapter 04 — Functions, control, and example tests

[Course index](README.md) · Previous: [Bindings, scope, and syntax](03-bindings-scope-and-syntax.md) · Next: [Strings, bytes, and runes](05-strings-bytes-and-runes.md)

## Prerequisites and destination

Bring forward the difference between declaring a variable and assigning to one, and between reusing a name in the same block and shadowing it in an inner block. You’ll use those ideas with integer arithmetic and boolean comparisons. This chapter adds three questions to your trace: What crosses a function boundary? Which statement runs next? How can a test check what a program prints?

## Read and run

Use Go 1.27 or newer. Run each command from the repository root containing `go.mod`. The excerpts omit the package and import lines; follow the accompanying links for the complete files.

Try each alternative independently in a [disposable practice copy](README.md#create-a-disposable-practice-checkout). Replace the displayed original at that one location, then rerun the same command from the root of that copy.

## 1. A call transfers a value into a named computation

In [doubling an argument](../lessons/019-function-result/main.go), `func` introduces a function named `double`. Inside the parentheses, `n int` declares its input parameter. The `int` after the parentheses is the result type, and `return` supplies a value to the caller. A call puts the argument in parentheses after the function name.

```go
func double(n int) int {
	return n + n
}

func main() {
	fmt.Println(double(2))
}
```

**Question** What value does `n` start with, and what value reaches `fmt.Println`?

```sh
go run ./lessons/019-function-result/main.go
```

**Original output**

```text
4
```

**Answer** The argument `2` initializes `n`. The function adds `n` to itself and returns `4`; the outer call prints that result.

Try a different argument without changing the computation.

**Original line**

```go
	fmt.Println(double(2))
```

**Replacement line**

```go
	fmt.Println(double(5))
```

**Question** What does the unchanged return expression produce for this call?

**Output after the edit**

```text
10
```

**Answer** Both uses of `n` now read `5`, so the caller receives and prints `10`.

In [assigning to a parameter](../lessons/020-parameter-copy/main.go), `change` has no result type: it prints directly rather than returning a value. Both functions use the name `n`, so trace each occurrence to its declaration.

```go
func change(n int) {
	n = 5
	fmt.Println(n)
}

// Value passing does not imply that all storage reachable from a value is independent.
func main() {
	var n = 2
	change(n)
	fmt.Println(n)
}
```

**Question** What does `change` print, and what does `main` print after the call returns?

```sh
go run ./lessons/020-parameter-copy/main.go
```

**Original output**

```text
5
2
```

**Answer** A call assigns the argument value to the function’s own parameter. The two `n`s are distinct variables, even when they hold the same integer. See [Calls](https://go.dev/ref/spec#Calls) in the Go specification.

| Event | Caller’s `n` | Parameter `n` |
| --- | --- | --- |
| Before call | 2 | Not yet initialized |
| Argument assigned to parameter | 2 | 2 |
| Function assigns and prints | 2 | 5 |
| Caller prints after return | 2 | No longer used here |

Change the assignment in the called function.

**Original line**

```go
	n = 5
```

**Replacement line**

```go
	n = 9
```

**Question** Which print, if either, reads the value written by the replacement assignment?

**Output after the edit**

```text
9
2
```

**Answer** The print in `change` reads the parameter after the assignment. The print in `main` still reads the caller’s `2`. This example copies an integer; copying a value that refers to other storage does not necessarily copy that storage.

## 2. Results have positions; assignment has phases

In [returning a pair](../lessons/021-multiple-results/main.go), `(int, int)` declares two results. The comma in the `return` statement separates the corresponding expressions, and `:=` declares receiving variables in the same positional order.

```go
func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	a, b := pair(2)
	fmt.Println(a, b)
}
```

**Question** Which returned value goes to `a`, and which goes to `b`?

```sh
go run ./lessons/021-multiple-results/main.go
```

**Original output**

```text
2 3
```

**Answer** The first expression is `n`, giving `a` the value `2`. The second is `n + 1`, giving `b` the value `3`.

Change only the arithmetic in the second result.

**Original line**

```go
	return n, n + 1
```

**Replacement line**

```go
	return n, n + 2
```

**Question** What will the caller print with the receiving declaration unchanged?

**Output after the edit**

```text
2 4
```

**Answer** The first result still goes to `a` and stays `2`. The second result, `4`, goes to `b`.

The [tuple assignment program](../lessons/022-tuple-assignment/main.go) starts by declaring `a` and `b`, then uses `=` to write to those same variables. This time the values come from two expressions rather than a function with two results.

```go
	a, b := 2, 3
	a, b = b, a
	fmt.Println(a, b)
```

**Question** What pair is printed? In particular, which value of `a` does the right-hand `a` read?

```sh
go run ./lessons/022-tuple-assignment/main.go
```

**Original output**

```text
3 2
```

**Answer** Both right-hand values are evaluated before either destination is written. The right side reads the old `b` (`3`) and the old `a` (`2`), so the assignment swaps them.

Split the write into two consecutive assignments.

**Original region**

```go
	a, b = b, a
```

**Replacement region**

```go
	a = b
	b = a
```

**Question** What value does the second statement read from `a`, and what pair will the print show?

**Output after the edit**

```text
3 3
```

**Answer** The first statement has already copied `3` to `a` when the second statement reads it. Nothing saves the original `2` before that first write.

## 3. Receiving values does not always introduce every name

In [reusing a variable in `:=`](../lessons/023-mixed-short-declaration/main.go), one name on the left is already declared in the same block. A short declaration may reuse a same-block variable with the same type if it also introduces at least one new non-blank variable.

```go
func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	var a = 1
	a, b := pair(2)
	fmt.Println(a, b)
}
```

**Question** Which name makes this short declaration legal, and what values reach the print?

```sh
go run ./lessons/023-mixed-short-declaration/main.go
```

**Original output**

```text
2 3
```

**Answer** `b` is new and gets `3`. The existing `int` variable `a` is assigned `2`; this is not shadowing, since no inner block introduces a different `a`.

Declare `b` immediately before the short declaration, leaving `:=` in place.

**Original region**

```go
	var a = 1
	a, b := pair(2)
```

**Replacement region**

```go
	var a = 1
	var b int
	a, b := pair(2)
```

**Question** Does the modified program reach its print? Which rule decides?

**Compiler diagnostic** (without source coordinates)

```text
no new variables on left side of :=
```

**Answer** Both variables already exist in the same block. With no new name, `:=` is rejected at compile time; the command exits nonzero without running the program.

In [discarding a result](../lessons/024-discard-result/main.go), `_` is the blank identifier. In a receiving position, it discards that result instead of binding a readable variable.

```go
func pair(n int) (int, int) {
	return n, n + 1
}

func main() {
	a, _ := pair(2)
	fmt.Println(a)
}
```

**Question** Which result reaches `a`, and which is discarded?

```sh
go run ./lessons/024-discard-result/main.go
```

**Original output**

```text
2
```

**Answer** `a` receives the first result, `2`. The second result, `3`, is discarded. Only `a` counts as a new name for `:=`.

Swap the receiving positions without changing the call.

**Original line**

```go
	a, _ := pair(2)
```

**Replacement line**

```go
	_, a := pair(2)
```

**Question** What will `a` hold now, and does the declaration still introduce a variable?

**Output after the edit**

```text
3
```

**Answer** The first result is discarded and `a` receives the second. `a` still supplies the new non-blank variable, regardless of its position.

## 4. A boolean chooses a path; a loop repeatedly asks

In [branching at zero](../lessons/025-boolean-branch/main.go), `if` executes the first block when its boolean condition is true; `else` executes the other block when it is false. Read the comparison to decide which path runs, rather than treating the printed labels as conditions.

```go
	var n = 0
	if n > 0 {
		fmt.Println("nonnegative")
	} else {
		fmt.Println("nonpositive")
	}
```

**Question** Which comparison result do you get at zero, and which label will you see?

```sh
go run ./lessons/025-boolean-branch/main.go
```

**Original output**

```text
nonpositive
```

**Answer** `0 > 0` is false, so only the `else` block prints. The boolean selects an execution path; it does not alter the lexical boundaries of either block.

Change the comparison while keeping both labels in place.

**Original line**

```go
	if n > 0 {
```

**Replacement line**

```go
	if n >= 0 {
```

**Question** At the same starting value, which block will execute under the new comparison?

**Output after the edit**

```text
nonnegative
```

**Answer** `>=` includes equality, so `0 >= 0` is true. With the labels unchanged, the different output shows that zero now takes the first path.

In [a condition-only loop](../lessons/026-bounded-loop/main.go), `for` checks a boolean before each possible iteration. A true check starts the body; a false one ends the loop. Track the value used in each check separately from the value written at the end of the body.

```go
	i := 0
	for i < 3 {
		fmt.Println(i)
		i = i + 1
	}
```

**Question** What values are printed, and what value of `i` first stops the loop?

```sh
go run ./lessons/026-bounded-loop/main.go
```

**Original output**

```text
0
1
2
```

**Answer** Each successful check leads to a print followed by an update. The failed check at `3` never enters the body.

| Value at check | `i < 3` | Body effect |
| --- | --- | --- |
| 0 | true | Print 0, assign 1 |
| 1 | true | Print 1, assign 2 |
| 2 | true | Print 2, assign 3 |
| 3 | false | No body execution |

Change only the comparison, keeping the update and the bound in place.

**Original line**

```go
	for i < 3 {
```

**Replacement line**

```go
	for i <= 3 {
```

**Question** Which value now produces the first false check, and what is the last value printed before it?

**Output after the edit**

```text
0
1
2
3
```

**Answer** The check at `3` succeeds with `<=`, so the body prints `3` and advances `i` to `4`. The check at `4` fails.

## 5. Compact spelling must preserve the trace

In [the three-clause loop](../lessons/027-three-clause-loop/main.go), semicolons separate the initializer, condition, and post statement. The initializer runs once. Go checks the condition before entering the body and runs the post statement after each completed body, before the next check. The `i` declared by the initializer is scoped to the `for` statement, including its body.

```go
	for i := 0; i < 3; i = i + 1 {
		fmt.Println(i)
	}
```

**Question** What does the first print read, and which check ends the sequence?

```sh
go run ./lessons/027-three-clause-loop/main.go
```

**Original output**

```text
0
1
2
```

**Answer** The first print reads the initialized `0`, before the first post assignment. The post assignments advance `i` until the check at `3` fails.

Rewrite this loop in condition-only form. Move the initializer just before the loop and the post assignment just after the print inside the body.

**Original region**

```go
	for i := 0; i < 3; i = i + 1 {
		fmt.Println(i)
	}
```

**Replacement region**

```go
	i := 0
	for i < 3 {
		fmt.Println(i)
		i = i + 1
	}
```

**Question** Does the rewrite change the print sequence? Where is `i` now in scope?

**Output after the edit**

```text
0
1
2
```

**Answer** This body still prints and then updates on every iteration, so the sequence is unchanged. Now `i` is declared in the enclosing block and is available after the loop. The rewrite is not generally equivalent when a body has a `continue`: in a three-clause loop, `continue` still leads to the post statement, whereas here it could skip the update at the end of the body.

In [the increment loop](../lessons/028-increment-statement/main.go), `i++` is an increment statement: it adds one to `i` and does not produce an expression value. Its position as the post statement determines when that update happens.

```go
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}
```

**Question** Does the first print happen before or after the first increment? What lines will you see?

```sh
go run ./lessons/028-increment-statement/main.go
```

**Original output**

```text
0
1
2
```

**Answer** The print is in the body, so it reads `0` before `i++` updates it. Each later print also precedes that iteration’s increment. The increment after printing `2` makes the next check false.

Use an explicit assignment in the same post position.

**Original line**

```go
	for i := 0; i < 3; i++ {
```

**Replacement line**

```go
	for i := 0; i < 3; i = i + 1 {
```

**Question** What value does the second iteration print with this post statement, and what is the full sequence?

**Output after the edit**

```text
0
1
2
```

**Answer** The first post assignment takes `i` from `0` to `1`, so the second iteration prints `1`. Both statements update by one at the same point in the loop; neither changes the order of printing and updating.

## 6. Preserve the prediction as an executable example

An executable example pairs something you can run with an expected line of output. The [computation](../lessons/029-executable-example/main.go) supplies `double`:

```go
func double(n int) int {
	return n + n
}
```

The [example test](../lessons/029-executable-example/main_test.go) calls it. The trailing `// Output: 4` is the expectation the test runner checks, not another statement that prints. See [Examples](https://pkg.go.dev/testing#hdr-Examples) in the `testing` documentation.

```go
func Example() {
	fmt.Println(double(2))
	// Output: 4
}
```

**Question** What does the call print, and will it match the line in the `Output` comment?

```sh
go test -v -count=1 -timeout=5s -run '^Example$' ./lessons/029-executable-example/main.go ./lessons/029-executable-example/main_test.go
```

For PowerShell and cmd syntax, see the [operators guide](../OPERATORS-GUIDE.md#run-tests-that-actually-check-behavior).

**Original test markers**

```text
=== RUN   Example
--- PASS: Example (0.00s)
PASS
```

**Answer** `double(2)` returns `4`. The runner captures the example’s print and compares it with the expected `4`, so the example passes. The filenames select two files in the same package. The anchors in `^Example$` select exactly `Example`; look for its `RUN` and `PASS` markers, since a successful exit with no matching tests would not confirm the prediction. `-count=1` prevents a cached result from standing in for execution, and `-timeout=5s` bounds the test run.

Change `double` in `main.go` and leave the example and its expected output untouched.

**Original line**

```go
	return n + n
```

**Replacement line**

```go
	return n + 1
```

**Question** Will the named example pass on rerun? If it fails, at what point will the runner detect the problem?

**Test output after the edit (excerpt)**

```text
=== RUN   Example
--- FAIL: Example (0.00s)
got:
3
want:
4
FAIL
```

**Answer** The example compiles and runs, but now prints `3` while the expectation still says `4`. The runner reports an output mismatch and exits nonzero. A passing example checks this one input, not every possible argument.

## Comprehension checks

**Question 1** Why does changing the parameter assignment to `9` leave the last print at `2`?

**Answer 1** The assignment writes to the function’s parameter, which received a copy of the caller’s integer. The last print reads the caller’s separate variable. Revisit [assigning to a parameter](../lessons/020-parameter-copy/main.go).

**Question 2** Why does the sequential swap lose the original `2`?

**Answer 2** The second statement reads `a` only after the first has overwritten it. The [tuple assignment](../lessons/022-tuple-assignment/main.go) reads both original values before writing either one.

**Question 3** Does `_` count as the required new variable in the receiving declaration?

**Answer 3** No. `_` discards a result and binds no readable variable. `a` supplies the new non-blank name in [discarding a result](../lessons/024-discard-result/main.go).

**Question 4** Does the changed Example computation fail to compile?

**Answer 4** No. The modified [computation](../lessons/029-executable-example/main.go) runs and produces `3`; the [test](../lessons/029-executable-example/main_test.go) fails when the runner compares it with the retained expectation of `4`.

In the next chapter, follow the two results of a UTF-8 decoding function and trace a loop over a string. Keep track of both the value you read and the position it came from.
