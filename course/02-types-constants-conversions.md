# Chapter 02 — Types, constants, and conversions

[Course index](README.md) · [Previous: Reading Go expressions](01-reading-go-expressions.md) · [Next: Bindings, scope, and syntax](03-bindings-scope-and-syntax.md)

## Prerequisites and destination

Bring the preceding chapter’s distinction between an expression and its printed result: you should recognize literal values, named values, comparisons, and integer versus floating-point division. You should also be able to read a small `main` function and run one supplied Go file. Here we ask a new question: **when does a value acquire a type, and what does that type permit?**

An explicit variable type constrains an initializer; omitting that type still produces a typed variable. Constants can postpone a representation decision, but assignment eventually checks a destination. An explicitly typed constant keeps its type, and a conversion can explicitly request another one.

The examples deliberately print very little. Identical output does not imply identical typing rules. Our task is to explain why each program reaches printing—or why compilation prevents execution altogether.

## Replay protocol: predict first, change one thing

Use an installed **Go 1.27 or newer**. All commands below start at the repository root. `GOTOOLCHAIN=local` selects the installed toolchain rather than downloading another. This is POSIX shell environment-assignment notation; on other shells, set that environment variable using the shell’s equivalent syntax.

These finite programs require no input or blocking communication. Run each command directly.

For each lesson:

1. Read the linked complete source and record a prediction before running it.
2. Run the baseline unchanged; record stdout, stderr, and exit status separately.
3. In a **disposable copy of the repository**, make only the specified hypothetical edit. Repeat the same command from that copy’s root.
4. Explain the result, then rerun the unchanged baseline in the original repository.

Every controlled variant in this chapter belongs only in that disposable copy. Do not accumulate edits between cases. To capture status directly in a POSIX shell, use `run_status=$?` immediately after each command, then `printf 'exit=%s\n' "$run_status"`. Do not pipe a failing command through another command and mistake the pipeline’s status for its result.

These are standalone programs, not test packages: no test-name selectors or test-run markers are involved. Baseline observations below have exit status 0 and empty stderr. The rejected variants have nonzero status, empty program stdout, and compiler diagnostics on stderr. Diagnostic wording and file locations are not portable exact output, so classify the cause rather than matching a full message.

## 1. A declared type is a constraint, not a display preference

Look at [the declaration of `n`](../lessons/006-explicit-variable-types/main.go). This is an extract, with surrounding code omitted:

```go
	var n int8 = 2
	fmt.Println(n)
```

**Predict:** Does the literal need to have been declared `int8` elsewhere? What will be printed?

```sh
GOTOOLCHAIN=local go run ./lessons/006-explicit-variable-types/main.go
```

The exact stdout is `2\n`. The integer constant `2` is acceptable in this context because it is representable in the destination type `int8`. The declaration does not merely ask the printer to show a value a certain way; it makes `n` an `int8` variable.

**Disposable hypothetical edit:** change only the declared type from `int8` to `bool`. Keep the initializer `2` and the print unchanged. Predict before repeating the command: this fails compilation. Boolean values are `true` and `false`; an integer constant is not assignable to `bool`. The program does not start, so there is no printed `2`, no runtime panic, and no conversion from a number to a truth value.

As a reference, the Go specification lists these numeric families: signed integers `int8`, `int16`, `int32`, `int64`, `int`; unsigned integers `uint8`, `uint16`, `uint32`, `uint64`, `uint`, `uintptr`; floating-point types `float32`, `float64`; and complex types `complex64`, `complex128`. Their widths and permitted operations follow the numeric-type rules. This list is not permission to mix distinct numeric types implicitly, and `uintptr` does not introduce pointer arithmetic. We will test one compatibility question here, not each family.

## 2. Inference chooses a type; it does not remove typing

Now read [default type inference](../lessons/007-default-variable-type/main.go). The declaration is `var n = 2`. The supplied observation uses `fmt.Printf("%T\n", n)`; `%T` reports the type rather than the numeric value. It is observation scaffolding, not a general formatting lesson.

**Predict:** Will the result be `int8`, `int`, or an untyped value?

```sh
GOTOOLCHAIN=local go run ./lessons/007-default-variable-type/main.go
```

The exact stdout is `int\n`. Trace the decision: the initializer is an untyped integer constant; this variable declaration supplies no explicit destination type; the default type is therefore `int`. From that point, `n` is a typed variable. “Inferred” describes how its type was selected, not a weaker kind of variable.

**Disposable hypothetical edit:** change only the initializer from `2` to `2.5`. The repeated command succeeds with exact stdout `float64\n`. That initializer is an untyped floating-point constant, whose default type here is `float64`. We changed the declaration’s input and thus the inferred type; we did not make an existing variable switch types during execution.

These declarations show two routes to a typed variable: a declared destination can accept a compatible constant, while an omitted destination causes the declaration to choose a default type.

## 3. Exact constant arithmetic can precede storage

To see why timing matters, read [constant arithmetic](../lessons/008-constant-computation/main.go). Extract:

```go
	const k = 100000000000000000000
	fmt.Println(k - k + 1)
```

**Predict:** Must the large value first fit in an `int` before subtraction can happen?

```sh
GOTOOLCHAIN=local go run ./lessons/008-constant-computation/main.go
```

The exact stdout is `1\n`. Trace the expression as constant arithmetic: both occurrences of `k` denote the same exact integer constant; subtraction yields zero; adding one yields the constant one. The final small result can be passed to the printing operation. There is no runtime integer variable holding the enormous initializer along the way.

**Disposable hypothetical edit:** replace only `const` with `var`. Keep both the initializer and the expression unchanged. Now the declaration must create a typed variable. With no explicit type, it selects `int`, and that initializer cannot be represented as an `int`. Compilation fails before subtraction or printing can execute.

This failure is not runtime overflow followed by cancellation. The later `k - k` cannot rescue an invalid declaration. Conversely, the successful constant case promises neither unlimited-size runtime integers nor unlimited compiler resources. It demonstrates exact constant computation within the language’s constant rules, not arbitrary-precision storage for ordinary variables.

## 4. Destination representability is a boundary check

Read [the `int8` boundary](../lessons/009-constant-representability/main.go). Extract:

```go
	const k = 127
	var n int8 = k
	fmt.Println(n)
```

**Predict:** Which declaration forces the value to fit a particular integer range?

```sh
GOTOOLCHAIN=local go run ./lessons/009-constant-representability/main.go
```

The exact stdout is `127\n`. The first declaration leaves `k` untyped. The second requires its value to be representable in `int8`, whose range is −128 through 127 inclusive. It passes at the upper boundary.

**Disposable hypothetical edit:** change only `127` to `128`. Predict the phase of failure as well as the result. The repeated command fails compilation because 128 is not representable as `int8`. It does not print a wrapped negative number, and it does not panic after starting.

This connects the previous two sections: postponing a type choice for a constant does not abolish constraints. Once a destination requires a representation, the value must fit. Untyped constants can serve different destination types only where the relevant assignment rules permit them.

## 5. Fitting numerically is not enough for a typed constant

Trace [the assignment of a typed constant](../lessons/010-typed-constants/main.go). Extract:

```go
	const k = 2
	var n int64 = k
	fmt.Println(n)
```

**Predict:** Is the absence of a type on `k` important, even though two is small?

```sh
GOTOOLCHAIN=local go run ./lessons/010-typed-constants/main.go
```

The exact stdout is `2\n`. The untyped constant is assignable to `int64` because its value is representable there.

**Disposable hypothetical edit:** change only the first declaration to `const k int8 = 2`. The repeated command fails compilation. Two still fits both integer types, but the expression `k` now has type `int8`. It does not automatically become `int64` just because the destination is wider.

Compare this with the `int8` overflow. There, an untyped constant failed a representability check. Here, the value is small enough, but an explicitly typed constant fails direct assignment to a different numeric type. “It fits” and “it is assignable” are not interchangeable explanations. Constant means the value is fixed; it does not mean the expression has no type.

## 6. Conversion makes the requested type explicit

Read [an explicit conversion](../lessons/011-explicit-conversion/main.go). The key declaration, as an extract, is:

```go
	var n int64 = int64(k)
```

The complete source declares `const k int8 = 2` before this line. **Predict:** Does the initializer still present an `int8` expression to the variable declaration?

```sh
GOTOOLCHAIN=local go run ./lessons/011-explicit-conversion/main.go
```

The exact stdout is `2\n`. Work through the types: `k` is an `int8` constant; `int64(k)` explicitly converts it to an `int64` constant while preserving the value two; that result can initialize the `int64` variable. The original `k` retains its own type.

Although the parentheses resemble a call, `int64` names a type here. This is a conversion expression, not a function call. Its effect in this example is established by the conversion and constant-expression rules, not by a function body running.

**Disposable hypothetical edit:** remove only the `int64(...)` conversion, assigning `k` directly. The repeated command fails compilation because `k` still has type `int8` and the destination has type `int64`. This controlled reversal shows exactly what the conversion contributes. It does not establish that every numeric conversion preserves values; value-changing conversions and other conversion failures are outside this experiment.

## Comprehension checks

Try answering before reading each explanation.

1. **Explicit and inferred types:** Why can the same literal `2` initialize an `int8` in one source but yield an `int` variable in another? **Answer:** The [explicit destination `int8`](../lessons/006-explicit-variable-types/main.go) supplies the type and requires representability. In [`var n = 2`](../lessons/007-default-variable-type/main.go) there is no explicit destination, so the untyped integer initializer receives its default type. The literal has not acquired one universal variable type independent of context.
2. **Constant arithmetic:** Why does changing `const` to `var` fail even though the printed expression simplifies to one? **Answer:** [Creating the variable](../lessons/008-constant-computation/main.go) requires a representable initializer first. The default `int` cannot hold that initializer; later arithmetic never executes. Constant arithmetic can instead compute the small result before storage is needed.
3. **Representability and assignability:** Are their failures both caused by a number being too large? **Answer:** No. The [out-of-range value](../lessons/009-constant-representability/main.go), 128, exceeds `int8`’s range. In the [typed assignment](../lessons/010-typed-constants/main.go), 2 fits, but `k` has explicit type `int8`, which is not directly assignable to `int64`.
4. **Conversion:** Does [the conversion](../lessons/011-explicit-conversion/main.go) change the declaration of `k`? **Answer:** No. It produces a converted expression with type `int64`; `k` remains an `int8` constant. Removing that expression exposes the original mismatch again.

## Keep the evidence categories separate

Across these six baseline programs, execution succeeds without a panic. Five controlled variants fail compilation; only the default-type variation runs and changes its type report. None is a vet rejection, test assertion failure, blocking operation, or race report. A nonzero status alone cannot identify which category occurred: inspect the cause, and do not count a missing tool or timeout as the predicted compiler rejection.

For the language rules, read “Constants,” “Representability,” and “Assignability” in your installed Go specification. The replay outputs show how those rules apply to these declarations. No outcome here depends on scheduling or a nondeterministic ordering. Carry forward this decision sequence: **constant or variable; typed or untyped; explicit destination or default type; representable and assignable; conversion requested or absent.** The next chapter turns from these value/type decisions to bindings, scope, and syntax.
