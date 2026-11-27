# Chapter 09 — Variadics and error contracts

[Course index](README.md) · Previous: [Defined types, methods, and interfaces](08-defined-types-methods-and-interfaces.md) · Next: [Functions, defer, and file ownership](10-functions-defer-and-file-ownership.md)

## Prerequisites and route

What do variadic calls pass to the function, and how can a caller recognize an error after another function adds context?

Bring slices and `range`, function calls, `if` and `return`, and multiple results assigned in order with `:=`. From the previous chapter, recall that an interface can hold a concrete value along with its dynamic type, and that a nil pointer inside an interface does not make the interface nil. For the printing lesson, remember that one Unicode character can occupy multiple bytes in a UTF-8 string.

Start by tracing how separate arguments become slice elements. Then use interfaces to hold different kinds of elements in one slice. On the return side of the call, learn to read an *error contract*: what the returned values mean, when to use the other results, and how to recognize a failure without relying on its wording.

## Replay discipline

Use **Go 1.27 or newer** and start every command at the repository root, the directory containing `go.mod`. Predict from the source before running a command. The observations below come from earlier runs with Go 1.27.3.

Try each replacement in a [practice copy](README.md#create-a-disposable-practice-checkout), starting from the original lines. Rerun the command beside that example. Successful runs here wrote to stdout and exited with status 0. For a rejected call, look on stderr for the compiler’s explanation.

## 1. A variable-length call still has a definite parameter type

A *variadic* function accepts a variable number of arguments for its final parameter. In `ns ...int`, the declaration-side `...` lets the caller supply zero or more separate `int` arguments. Inside `total`, `ns` is a `[]int`, so the body can use ordinary slice operations. See the Go specification’s [Function types](https://go.dev/ref/spec#Function_types) and [Passing arguments to `...` parameters](https://go.dev/ref/spec#Passing_arguments_to_..._parameters).

[064-variadic-parameter/main.go](../lessons/064-variadic-parameter/main.go)

```go
// Inside total, the variadic parameter has type []int.
func total(ns ...int) int {
	sum := 0
	for _, n := range ns {
		sum += n
	}
	return sum
}

func main() {
	fmt.Println(total(2, 3))
}
```

The entry point, `main`, passes `2` and `3` to `total` and hands the returned integer to `fmt.Println`, which prints it followed by a newline. In the loop, `range` provides an index and an element on each iteration; `_` discards the index, leaving the element in `n`.

**Predict:** Starting at zero, what is `sum` after each iteration of `total(2, 3)`? Which value reaches `Println`?

```sh
go run ./lessons/064-variadic-parameter/main.go
```

Observed stdout:

```text
5
```

The slice elements arrive in argument order: `sum` becomes 2, then 5, which `return` passes back to the caller.

Now change one argument to isolate what the caller controls.

In [064-variadic-parameter/main.go](../lessons/064-variadic-parameter/main.go)

**Original region**

```go
	fmt.Println(total(2, 3))
```

**Replacement region**

```go
	fmt.Println(total(2, 4))
```

**Predict:** Which iteration first differs from the baseline, and what integer will the same command print?

The changed run printed:

```text
6
```

The first addition still uses 2. The second uses 4 instead of 3. Neither the parameter type nor the loop changed.

### Expansion is a call rule, not an element conversion

If the caller already has a slice, call-side `...` has a different job from declaration-side `...`. In `total(s...)`, it passes `s` as the slice for the variadic parameter. The [specification’s call rule](https://go.dev/ref/spec#Passing_arguments_to_..._parameters) requires the slice to be assignable to the parameter’s slice type; here both are `[]int`. The call passes the slice unchanged rather than building a fresh variadic slice from separate operands.

[065-slice-expansion/main.go](../lessons/065-slice-expansion/main.go)

```go
func total(ns ...int) int {
	sum := 0
	for _, n := range ns {
		sum += n
	}
	return sum
}

func main() {
	s := []int{2, 3}
	// s... supplies the slice as the variadic argument list, not as one element.
	fmt.Println(total(s...))
}
```

**Predict:** With `s` initialized to `[]int{2, 3}`, what values will the loop visit, and what will `main` print?

```sh
go run ./lessons/065-slice-expansion/main.go
```

Observed stdout:

```text
5
```

The loop sees 2 and 3, just as it did with separate arguments. The expansion does not turn `s` into an `int` or recursively flatten anything.

Try leaving the slice unchanged but removing the call-side expansion.

In [065-slice-expansion/main.go](../lessons/065-slice-expansion/main.go)

**Original region**

```go
	fmt.Println(total(s...))
```

**Replacement region**

```go
	fmt.Println(total(s))
```

**Predict:** In `total(s)`, what type must the single argument have? Will the loop get a chance to run?

The changed command exited with status 1 and empty stdout. The compiler’s stderr included:

```text
cannot use s (variable of type []int) as int value in argument to total
```

Without `...`, the compiler checks `s` as one argument for one `int` element. It rejects the call before execution. Diagnostic wording may differ across toolchains. This experiment checks argument typing, not whether changes to an element would be visible to the caller.

## 2. Mixed arguments do not erase slice type identity

The predeclared name [`any`](https://go.dev/ref/spec#Interface_types) is an alias for `interface{}`, an interface that requires no methods. In `show(xs ...any)`, `xs` is a `[]any`. Each element is an interface value and can hold a different dynamic type and value. In `show(2, "a")`, one element holds the `int` value `2`, and the other holds the `string` value `"a"`. [`fmt.Println`](https://pkg.go.dev/fmt#Println) itself takes `a ...any`, though this loop gives it just one argument per call.

[066-any-arguments/main.go](../lessons/066-any-arguments/main.go)

```go
// Each element of xs holds its own dynamic type and value. A []int cannot be passed as []any.
func show(xs ...any) {
	for _, x := range xs {
		fmt.Println(x)
	}
}

func main() {
	show(2, "a")
}
```

**Predict:** How many lines will this program print, and in what order? Do the two elements need the same dynamic type?

```sh
go run ./lessons/066-any-arguments/main.go
```

Observed stdout:

```text
2
a
```

There is one `Println` call per element. The slice has one element type, `any`, but its elements hold different concrete types.

Keep the first argument and try a different type for the second.

In [066-any-arguments/main.go](../lessons/066-any-arguments/main.go)

**Original region**

```go
	show(2, "a")
```

**Replacement region**

```go
	show(2, true)
```

**Predict:** What dynamic type does the second element now hold? What changes on stdout, and what stays the same?

The changed run printed:

```text
2
true
```

The second element now holds the `bool` value `true`. The slice still has type `[]any` and the loop still visits two elements in order.

Why can’t you supply a `[]int` to the same variadic parameter with `...`? The Go specification’s [Type identity](https://go.dev/ref/spec#Type_identity) and [Assignability](https://go.dev/ref/spec#Assignability) rules distinguish assigning an individual `int` to an `any` from assigning a whole slice. `[]int` and `[]any` have different element types. Passing a slice with `...` does not build a new slice and assign each element into an interface for you.

## 3. An error result is a value the caller must interpret

The built-in [`error` interface](https://go.dev/ref/spec#Errors) requires one method, `Error() string`. A function returning `(int, error)` hands back an integer and an error interface in that order. Neither returning the error nor assigning it to `err` changes control flow. The caller does that explicitly with `if err != nil` and, in this example, `return`.

Here `nonnegative` accepts an integer `n`. For `n < 0`, it returns `0` and an error made by [`errors.New`](https://pkg.go.dev/errors#New) with the text `negative input`. Otherwise it returns `n` and literal `nil`. Literal `nil` in that result position gives a nil error interface, with no dynamic type or value. A typed nil pointer stored in an `error` would instead retain its dynamic type and compare non-nil; that is not what this function returns.

[067-error-values/main.go](../lessons/067-error-values/main.go)

```go
// nonnegative returns a nil error for valid inputs.
func nonnegative(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("negative input")
	}
	// Literal nil returns a nil error interface for success: no dynamic type or value.
	// A typed nil pointer stored in error would retain its type and compare non-nil.
	return n, nil
}

func main() {
	n, err := nonnegative(2)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(n)
}
```

**Predict:** With input `2`, what values initialize `n` and `err` in `main`? Which print statement, if any, runs?

```sh
go run ./lessons/067-error-values/main.go
```

Observed stdout:

```text
2
```

The result pair is `(2, nil)`. The condition is false, so `main` skips the error branch and prints the integer.

Now give the function a value outside its accepted range.

In [067-error-values/main.go](../lessons/067-error-values/main.go)

**Original region**

```go
	n, err := nonnegative(2)
```

**Replacement region**

```go
	n, err := nonnegative(-2)
```

**Predict:** For input `-2`, does the caller print the returned zero, the error text, or both? Does this program signal failure with a nonzero exit status?

The changed run printed:

```text
negative input
```

The assignment still initializes both destinations: `n` gets `0` and `err` holds a non-nil error. `fmt.Println` uses the error’s text, and `return` leaves `main` before the integer print. The process still exits normally with status 0. The zero is part of this function’s contract, not a universal rule for results that accompany an error.

## 4. Library results need contracts, not guesses from messages

[`strconv.Atoi`](https://pkg.go.dev/strconv#Atoi) interprets a string as a decimal integer that must fit in an `int`. It returns an `int` and an `error`, like `strconv.ParseInt(s, 10, 0)` with the result converted to `int`. As documented for [`ParseInt`](https://pkg.go.dev/strconv#ParseInt), on failure the error interface holds a `*strconv.NumError`, a pointer to a value that records information about the failed conversion. For invalid decimal syntax, that value records [`strconv.ErrSyntax`](https://pkg.go.dev/strconv#ErrSyntax) as the underlying reason. The sample does not inspect that reason or print the library’s message; it checks whether `err` is nil and chooses its own label for failure.

[068-parse-library-error/main.go](../lessons/068-parse-library-error/main.go)

```go
func main() {
	// Atoi parses a decimal integer in the range of int.
	n, err := strconv.Atoi("2")
	if err != nil {
		// Use a stable label so the caller does not depend on the library error text.
		fmt.Println("parse failed")
		return
	}
	fmt.Println(n)
}
```

**Predict:** For `"2"`, which branch runs? What type is the value passed to `Println`, and could the displayed characters alone tell you its type?

```sh
go run ./lessons/068-parse-library-error/main.go
```

Observed stdout:

```text
2
```

`Atoi` returns the integer `2` and a nil error. The print looks like the original string, but the source and the function signature tell you that `n` is an `int`.

Try a string that spells out the number rather than writing it in decimal digits.

In [068-parse-library-error/main.go](../lessons/068-parse-library-error/main.go)

**Original region**

```go
	n, err := strconv.Atoi("2")
```

**Replacement region**

```go
	n, err := strconv.Atoi("two")
```

**Predict:** For `"two"`, which print statement runs? Will the text come from the returned error or from a literal in `main`?

The changed run printed:

```text
parse failed
```

The caller takes the non-nil-error branch, prints its own label, and returns with exit status 0. That label would also be used for other parsing failures, so it doesn’t by itself establish the syntax-error category. Read the library contract to learn what the failure means, and the caller to learn what it reports.

## 5. Printing is also an operation with results

[`fmt.Println`](https://pkg.go.dev/fmt#Println) writes to standard output. It adds a newline, puts spaces between operands, and returns `(n int, err error)`: the number of bytes written and a write error, if any. The Go specification’s [Expression statements](https://go.dev/ref/spec#Expression_statements) rule permits an ordinary function call like this one to stand on its own, discarding the results. This time the program saves the first call’s results. In the reporting call, `err == nil` is a comparison that evaluates to a `bool`.

[069-printing-results/main.go](../lessons/069-printing-results/main.go)

```go
func main() {
	// fmt.Println returns (bytes written, write error) for output to stdout.
	n, err := fmt.Println("a")
	if err != nil {
		fmt.Println("print failed")
		return
	}
	// This report is observational: its own byte count and error are discarded.
	fmt.Println(n, err == nil)
}
```

**Predict:** On working stdout, does printing `"a"` count just the letter or also the newline? What two values will the reporting call receive?

```sh
go run ./lessons/069-printing-results/main.go
```

Observed stdout:

```text
a
2 true
```

The first call writes one byte for `a` and one for the newline. It returns `(2, nil)`, so the second call prints the count and the result of comparing `err` with nil.

Now keep one visible letter but change how many bytes the letter takes in UTF-8.

In [069-printing-results/main.go](../lessons/069-printing-results/main.go)

**Original region**

```go
	n, err := fmt.Println("a")
```

**Replacement region**

```go
	n, err := fmt.Println("é")
```

**Predict:** If `é` takes two bytes in UTF-8, what count should the first call return on working stdout? Does the second call’s own output contribute to that count?

The changed run printed:

```text
é
3 true
```

The count is two bytes for `é` plus one byte for the newline. It is not a rune count or a count of the program’s total output. The program checks only the first call’s error; both the success report and the `print failed` branch discard their own print results. This experiment does not simulate a write failure or establish that reporting a failure through the same stdout would work.

## 6. Context can preserve a relationship—or only text

A *sentinel error* is a particular error value used to identify a condition. Here `sentinel` is the value produced by one call to [`errors.New`](https://pkg.go.dev/errors#New) with `"unavailable"`. A fresh call to `errors.New` with the same text would produce a distinct error value. For the errors in this program, `==` compares the values directly; it doesn’t compare the strings returned by their `Error` methods.

[`fmt.Errorf`](https://pkg.go.dev/fmt#Errorf) creates an error from a format string. In `"read: %w"`, the `%w` directive renders the operand as `%v` would but also *wraps* it: the new error exposes the original through an `Unwrap` method. [`errors.Is`](https://pkg.go.dev/errors#Is) asks whether an error matches a target; in this example it checks the error itself and can follow that wrapping link. Thus direct equality, a match through wrapping, and readable text are three different things.

[070-wrapped-error/main.go](../lessons/070-wrapped-error/main.go)

```go
func main() {
	// Callers can use the sentinel to identify this condition across call boundaries.
	sentinel := errors.New("unavailable")
	wrapped := fmt.Errorf("read: %w", sentinel)
	fmt.Println(wrapped == sentinel, errors.Is(wrapped, sentinel))
}
```

**Predict:** What do the two comparisons ask about `wrapped` and `sentinel`? Will they give the same boolean when the format uses `%w`?

```sh
go run ./lessons/070-wrapped-error/main.go
```

Observed stdout:

```text
false true
```

The new error is not the sentinel itself, so direct equality is false. The wrapping link leads to the sentinel, so `errors.Is` reports a match.

Try formatting the same operand with `%v`, the default value-formatting directive, instead of `%w`.

In [070-wrapped-error/main.go](../lessons/070-wrapped-error/main.go)

**Original region**

```go
	wrapped := fmt.Errorf("read: %w", sentinel)
```

**Replacement region**

```go
	wrapped := fmt.Errorf("read: %v", sentinel)
```

**Predict:** When the format uses `%v`, which comparison, if either, changes? How could two errors display the same text and give different answers?

The changed run printed:

```text
false false
```

The formatted error is still distinct from the sentinel, and this time `errors.Is` has no link to follow. The program printed the booleans, not the message; the [formatting contract](https://pkg.go.dev/fmt#Errorf) tells you why the text can stay the same even though the match changes. If a caller needs to recognize a condition, preserve the error relationship rather than relying on matching text.

## Comprehension checks

**Question 1.** In [slice expansion](../lessons/065-slice-expansion/main.go), why does removing `...` affect compilation rather than the number of loop iterations at runtime?

**Question 2.** In [mixed arguments to `show`](../lessons/066-any-arguments/main.go), why can `show` accept individual `int` and `bool` arguments without accepting `[]int` expanded into `...any`?

**Question 3.** In [`nonnegative`](../lessons/067-error-values/main.go), who decides that the integer returned for `-2` is zero, who decides not to print it, and why does the process exit normally?

**Question 4.** In [the `Atoi` caller](../lessons/068-parse-library-error/main.go), can you tell from `parse failed` alone whether the input had invalid syntax or was outside the range of `int`? Where would you look to learn what information the library returns?

**Question 5.** In [the printing lesson](../lessons/069-printing-results/main.go), which bytes are counted when the first call prints `é`, and whose write error is checked?

**Question 6.** In [the wrapping lesson](../lessons/070-wrapped-error/main.go), what does `%w` preserve that `%v` does not? Why is that not the same as returning the sentinel itself?

Try answering from the linked source before reading on.

**Answer 1.** Without expansion the call supplies one `[]int` where one `int` is required. The compiler rejects the call before the loop can run.

**Answer 2.** Each individual argument can populate one interface element. Expanding a slice requires a slice assignable to `[]any`, and `[]int` is not: the element types differ, and expansion performs no element-by-element assignment.

**Answer 3.** `nonnegative` explicitly chooses zero for the integer result on failure. `main` checks the error and returns before printing the integer. Returning normally from `main` does not turn a non-nil error value into a failing exit status.

**Answer 4.** No. The label only tells you that `main` saw a non-nil error. The `Atoi` and `ParseInt` documentation describes the `*strconv.NumError` and the underlying reason it records.

**Answer 5.** The first call counts the two UTF-8 bytes for `é` and one newline byte. Only that call’s write error is checked, not the reporting call’s.

**Answer 6.** `%w` gives the new error a link to the sentinel, which `errors.Is` can follow. `%v` keeps the rendered text but not the link. In both cases `fmt.Errorf` produces a distinct error value.

The previous chapter taught you to ask what type and value an interface holds. Now add one more question: what responsibility comes with the value a function returns? In [Functions, defer, and file ownership](10-functions-defer-and-file-ownership.md), that responsibility includes not just checking whether opening a file succeeded, but arranging for the file to be closed.
