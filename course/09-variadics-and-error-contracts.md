# Chapter 09 — Variadics and error contracts

[Course index](README.md) · Previous: [Defined types, methods, and interfaces](08-defined-types-methods-and-interfaces.md) · Next: [Functions, defer, and file ownership](10-functions-defer-and-file-ownership.md)

## Prerequisites and route

Bring three models from earlier chapters: slice values describe elements; multiple results initialize multiple destinations in order; interfaces retain a dynamic type and value. In particular, a nil pointer inside an interface does not make that interface nil. You should also distinguish UTF-8 byte counts from rune counts.

Goals 064–070 connect those models. First, `...` connects calls to slices. Next, `any` permits different element payloads without making different slice types interchangeable. Finally, `error` gives ordinary return values a library-defined meaning. The caller must interpret that meaning; neither returning an error nor adding readable context automatically changes control flow.

## Replay discipline

All commands start at the repository root and require installed **Go 1.27 or newer**. `GOTOOLCHAIN=local` selects the installed toolchain. These prefixes use POSIX shell syntax; use your shell's native environment-setting syntax elsewhere.

Predict before running. Every controlled variant below is a **disposable hypothetical edit**, applied only in a disposable copy. Change exactly the stated expression, repeat that lesson's command, inspect stdout, stderr and exit status, and rerun the unchanged baseline afterward. Do not combine variants or edit the baseline.

These are finite, nonblocking `go run` programs; no external timeout is needed. They have no named test selectors. Successful observations below have exit status 0 and empty stderr, with a newline after each displayed output line. Goal 065's changed case is a compile failure with empty stdout and nonzero command status—not a vet rejection, assertion failure, panic, blocked program, or race report. Compiler diagnostic wording and source positions are not portable exact strings.

## 1. A variable-length call still has a definite parameter type

Read [Goal 064](../goals/064-variadic-parameter.md) and its [source](../lessons/064-variadic-parameter/main.go). This is an extract:

```go
func total(ns ...int) int {
	sum := 0
	// Range visits each slice element; _ discards the index.
	for _, n := range ns {
		sum += n
	}
	return sum
}
```

The declaration's `ns ...int` permits separate `int` arguments at the call. Inside the function, however, `ns` has type `[]int`. The loop requires no special variadic iteration mechanism: it ranges over slice elements.

**Predict:** what does `total(2, 3)` return, and which loop values produce it?

```sh
GOTOOLCHAIN=local go run ./lessons/064-variadic-parameter/main.go
```

Expected stdout is `5`. Trace the accumulator: it starts at 0, becomes 2 after the first element, then 5 after the second. The call supplies elements in order; `_` discards each index, not each value.

**Disposable hypothetical edit:** change only the second argument from 3 to 4. The same command prints `6`. The parameter type and loop remain unchanged; only the second addition differs. This establishes the argument-to-element relationship, not a new arithmetic rule or a historical explanation of why variadics were designed.

### Expansion is a call rule, not an element conversion

[Goal 065](../goals/065-slice-expansion.md) and its [source](../lessons/065-slice-expansion/main.go) use the same summing mechanism with an existing slice. Call extract:

```go
	s := []int{2, 3}
	// s... supplies the slice as the variadic argument list, not as one element.
	// Without ..., s would need to be one int; []int cannot serve as an int.
	fmt.Println(total(s...))
```

**Predict:** should the function receive two integers, or one slice-valued element?

```sh
GOTOOLCHAIN=local go run ./lessons/065-slice-expansion/main.go
```

It prints `5`. The trailing `...` supplies the existing slice as the variadic argument list; the parameter is still `[]int`. It does not turn the slice into an `int` or recursively flatten values.

**Disposable hypothetical edit:** remove only the call's `...`, leaving `total(s)`. Compilation fails because the ordinary argument position would require an `int`, whereas `s` is `[]int`. Nothing reaches the summing loop. Thus identical-looking contents do not make a slice acceptable as one element of its own element type. This experiment concerns argument typing; it does not test mutation or allocation behavior.

## 2. Mixed arguments do not erase slice type identity

Read [Goal 066](../goals/066-any-arguments.md) and its [source](../lessons/066-any-arguments/main.go). Function extract:

```go
func show(xs ...any) {
	for _, x := range xs {
		// Println's a ...any input likewise accepts multiple mixed operands.
		// Here each call prints one value; result interpretation comes later.
		fmt.Println(x)
	}
}
```

`any` aliases `interface{}`. Inside `show`, `xs` is `[]any`: each element is an interface value with its own dynamic type and value. For the committed call `show(2, "a")`, the first holds an `int` with value 2 and the second a `string` with value `"a"`.

**Predict:** one output line or two? Does receiving both values force a common concrete dynamic type?

```sh
GOTOOLCHAIN=local go run ./lessons/066-any-arguments/main.go
```

Expected stdout:

```text
2
a
```

There are two calls to `Println`, one per range iteration. **Disposable hypothetical edit:** replace only `"a"` with `true`. Output becomes:

```text
2
true
```

Only the second interface payload changes, now to `bool(true)`. `fmt.Println` itself accepts `a ...any`, which explains why earlier lessons could pass several mixed operands.

The source also states an important **spec/type-identity boundary**: `[]int` is not assignable to `[]any`. Slice types require identical element types for identity; `int` and `any` are not identical. The fact that an individual integer can populate an interface element does not provide an implicit element-by-element conversion of an entire slice. Expanding a slice into an `...any` parameter requires a slice assignable to `[]any`, not merely elements individually acceptable to `any`. This explains the existing source's boundary; it is not an additional replayed variant or a new example program. No claim about a mandated physical interface layout is needed.

## 3. An error result is a value the caller must interpret

[Goal 067](../goals/067-error-values.md) and its [source](../lessons/067-error-values/main.go) introduce `nonnegative(n int) (int, error)`. For a negative input it explicitly returns zero and `errors.New("negative input")`; otherwise it returns the input and literal `nil`.

The built-in `error` interface requires `Error() string`. That is a method requirement, not an exception mechanism. `errors.New` supplies an error with the requested text; the lesson does not depend on its concrete representation.

Caller extract:

```go
	n, err := nonnegative(2)
	if err != nil {
		fmt.Println(err)
		return
	}
```

**Predict:** which branch executes, and is the returned integer printed before the error check?

```sh
GOTOOLCHAIN=local go run ./lessons/067-error-values/main.go
```

It prints `2`. The result pair initializes `n` and `err`; `err` is nil, so execution skips the error branch and reaches the later `fmt.Println(n)`.

**Disposable hypothetical edit:** change only the input to `-2`. Trace the changed run:

1. The function returns `(0, non-nil error)`.
2. Assignment still initializes both destinations normally.
3. The condition is true; printing the error uses its error text.
4. `return` leaves `main`, skipping the success print.

Output is `negative input`, and the process still exits 0. The program handles this failure by reporting it and returning normally. An error result does not inherently cause a panic or nonzero process exit.

Here zero is an explicit choice of this function's failure contract. Do not generalize that every function returning an error returns zero in its other positions. Also retain Chapter 08's nil rule: literal nil here produces a nil error interface; a typed nil pointer stored in an error interface would retain its type and compare non-nil. This program does not manufacture that latter case.

## 4. Library results need contracts, not guesses from messages

Read [Goal 068](../goals/068-parse-library-error.md) and its [source](../lessons/068-parse-library-error/main.go). `strconv.Atoi` parses a decimal string into an `int`, like `ParseInt(s, 10, 0)`. Its two results use exactly the ordinary assignment and branching mechanism just learned.

**Predict:** with the committed input `"2"`, does the caller print the original string or the parsed integer?

```sh
GOTOOLCHAIN=local go run ./lessons/068-parse-library-error/main.go
```

It prints `2`: the integer result is used only after the nil-error check.

**Disposable hypothetical edit:** change only `strconv.Atoi("2")` to `strconv.Atoi("two")`. The documented category is a syntax error, `strconv.ErrSyntax`. The caller deliberately prints the stable label:

```text
parse failed
```

It then returns normally, with exit status 0. The output is the application's chosen label, not the library's full diagnostic. No exact human-readable error-message text is required to identify the documented category. This lesson neither inspects a concrete error type nor introduces wrapping. Its central discipline is to read the particular function's value-and-error contract before deciding which results to use.

## 5. Printing is also an operation with results

Earlier call statements discarded `Println`'s results. [Goal 069](../goals/069-printing-results.md) and its [source](../lessons/069-printing-results/main.go) now interpret the first call's `(bytes written, write error)` results. Assignment extract:

```go
	n, err := fmt.Println("a")
```

On a non-nil error the program prints `print failed` and returns. Otherwise it reports the count and whether the error is nil. **Predict before running:** does the count include the newline?

```sh
GOTOOLCHAIN=local go run ./lessons/069-printing-results/main.go
```

On functioning stdout, expected output is:

```text
a
2 true
```

The first call writes one byte for `a` plus one newline byte, returning `(2, nil)`. The second prints those observations, separating the operands with a space.

**Disposable hypothetical edit:** change only the first operand from `"a"` to `"é"`. On the same functioning stdout:

```text
é
3 true
```

UTF-8 encodes `é` in two bytes; adding the newline gives three. The count is not a rune count, and it is the first call's count—not the count of all output produced by the program.

The expression-statement rule permits discarding call results, explaining why prior print statements compiled. It does not promise successful output. This sample checks only the first call's error; the reporting call discards its own results and is observational. There is no broken-pipe experiment or guarantee that reporting a write failure through the same stdout would succeed.

## 6. Context can preserve a relationship—or only text

Read [Goal 070](../goals/070-wrapped-error.md) and its [source](../lessons/070-wrapped-error/main.go). Relevant extract:

```go
	sentinel := errors.New("unavailable")
	wrapped := fmt.Errorf("read: %w", sentinel)
	fmt.Println(wrapped == sentinel, errors.Is(wrapped, sentinel))
```

A sentinel is the particular error value used as an identification target. **Predict both booleans:** is adding context the same as returning that exact value?

```sh
GOTOOLCHAIN=local go run ./lessons/070-wrapped-error/main.go
```

Expected stdout:

```text
false true
```

The wrapper is not equal to the sentinel. But `fmt.Errorf`'s `%w` contract preserves an inspectable wrapping relationship, and `errors.Is` follows that relationship to the sentinel.

**Disposable hypothetical edit:** change only `%w` to `%v`. The same command prints `false false`. The readable context and formatted error text remain, but formatting with `%v` establishes no wrapping link. Nothing crashes: this is a successful run exhibiting a semantic difference. Message equality is therefore not a substitute for identity inspection. This example needs neither custom `Is` methods nor error trees; the standard library already expresses the required relationship.

## Comprehension checks

1. **Why does removing `...` from `total(s...)` fail before execution?** The call now supplies one `[]int` where one `int` argument is required. It cannot reach the loop and fail there. See [065 source](../lessons/065-slice-expansion/main.go) and [goal](../goals/065-slice-expansion.md).
2. **Does accepting mixed individual values imply accepting `[]int` as `[]any`?** No. Individual interface assignments and slice assignability are different rules; different element types prevent slice type identity. See [066 source](../lessons/066-any-arguments/main.go) and [goal](../goals/066-any-arguments.md).
3. **Why does a negative input still exit successfully, and must all erroneous integer results be zero?** This caller prints and returns normally; this function explicitly chooses zero. Neither behavior follows universally from the `error` interface. See [067 source](../lessons/067-error-values/main.go) and [goal](../goals/067-error-values.md).
4. **Why does `é` yield 3, and why does `%v` lose the sentinel match?** Printing counts UTF-8 bytes including the newline; formatting error text does not preserve a wrapping relationship. These are separate library contracts, not visual properties of the terminal text. See [069 source](../lessons/069-printing-results/main.go)/[goal](../goals/069-printing-results.md) and [070 source](../lessons/070-wrapped-error/main.go)/[goal](../goals/070-wrapped-error.md).

Carry forward the distinction between receiving results and taking responsibility for them. The next chapter extends that responsibility to function evaluation, deferred work, and file ownership.
