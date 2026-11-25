# Chapter 02 — Types, constants, and conversions

[Course index](README.md) · [Previous: Reading Go expressions](01-reading-go-expressions.md) · [Next: Bindings, scope, and syntax](03-bindings-scope-and-syntax.md)

## Prerequisites and destination

From Chapter 01, bring the distinction between an expression and its printed result. You should be able to read literals, named values, comparisons, and integer and floating-point division in a small `main` function, and run the file.

**When does a value acquire or require a type, and what does that type permit?**

A variable always has a type. If you write the type, it constrains what can initialize the variable. If you omit it, Go infers the type. An untyped constant can initialize variables of different types where its value is representable and assignment is allowed. A typed constant keeps its type, but an explicit conversion can produce an expression of another type when Go permits it.

Go checks these rules before running the program. Two programs can print the same number for different reasons; an invalid declaration can prevent printing altogether.

## Read and run

Use Go 1.27 or newer. Run each command from the repository root containing `go.mod` and `lessons/`. The excerpts show the relevant lines inside `main`; the linked full files include the surrounding code.

Read each version before checking its prediction. Run the original first. Then, in a separate [practice copy](README.md#create-a-disposable-practice-checkout), swap the labeled original line for its replacement and repeat the command from that copy's root.

A compiler rejection means the program never starts: there is no program stdout, the diagnostic goes to stderr, and the command exits nonzero. The diagnostics below show the observed message text without source coordinates; wording can vary with the Go version. A missing Go command or a wrong directory can also cause a nonzero exit. For help telling these apart, see the [operators guide](../OPERATORS-GUIDE.md#recognize-intended-failures).

## 1. A declared type is a constraint, not a display preference

In the [explicit-type program](../lessons/006-explicit-variable-types/main.go), `int8` is the declared type of `n`, and `2` is its initializer.

```go
	var n int8 = 2
	fmt.Println(n)
```

**Predict.** Can the literal initialize `n` without being explicitly typed as `int8`? What do you expect the original program to print?

```sh
go run ./lessons/006-explicit-variable-types/main.go
```

Original output

```text
2
```

The untyped integer constant `2` is representable in `int8`. The declaration makes `n` an `int8` variable; it is not an instruction to the printer.

**Try it.** Change only the declared type.

**Original line**

```go
	var n int8 = 2
```

**Replacement line**

```go
	var n bool = 2
```

Can the same initializer be used for `bool`? Will the program print a different value, or does a rule stop it before printing?

Observed compiler diagnostic after the edit

```text
cannot use 2 (untyped int constant) as bool value in variable declaration
```

The `bool` type has values `true` and `false`. This declaration does not turn `2` into a truth value. The compiler rejects it before the program can print or panic.

As a reference, the [numeric types](https://go.dev/ref/spec#Numeric_types) include signed integers `int8`, `int16`, `int32`, `int64`, `int`; unsigned integers `uint8`, `uint16`, `uint32`, `uint64`, `uint`, `uintptr`; floating-point types `float32`, `float64`; and complex types `complex64`, `complex128`. The spec describes their widths and operations. This example checks one kind of compatibility, not every family: distinct numeric types do not mix implicitly, and `uintptr` does not provide pointer arithmetic.

## 2. Inference chooses a type; it does not remove typing

The [default-type program](../lessons/007-default-variable-type/main.go) omits a type on the declaration. In the print line, `%T` reports the type of `n` rather than its value, and `\n` ends the line. This is just a way to observe the inferred type.

```go
	var n = 2
	fmt.Printf("%T\n", n)
```

**Predict.** Will the original print `int8`, `int`, or an untyped value?

```sh
go run ./lessons/007-default-variable-type/main.go
```

Original output

```text
int
```

Without a declared destination type, the untyped integer initializer supplies its default type, `int`.

**Try it.** Give the declaration a floating-point literal instead.

**Original line**

```go
	var n = 2
```

**Replacement line**

```go
	var n = 2.5
```

What type will the same print line report now? What about the initializer guides that choice?

Expected output after the edit

```text
float64
```

The untyped floating-point initializer defaults to `float64`. We changed the type chosen at declaration, not the type of a variable during execution. In both versions, `n` has a type.

## 3. Exact constant arithmetic can precede storage

In the [constant-arithmetic program](../lessons/008-constant-computation/main.go), `const` names a fixed value. Follow the two uses of `k` in the print expression.

```go
	const k = 100000000000000000000
	fmt.Println(k - k + 1)
```

**Predict.** What should the original print? Must the large value first fit in an `int` for that expression to work?

```sh
go run ./lessons/008-constant-computation/main.go
```

Original output

```text
1
```

Both occurrences of `k` denote the same exact integer constant. Subtraction gives zero and adding one gives the constant `1`, which fits in the default `int` when passed to `fmt.Println`. No runtime variable has to hold the large initializer along the way.

**Try it.** Keep the number and the print expression unchanged. Replace `const` with `var`.

**Original line**

```go
	const k = 100000000000000000000
```

**Replacement line**

```go
	var k = 100000000000000000000
```

Which type would the variable declaration choose? Can it hold the initializer, or will the compiler reject the declaration before subtraction?

Observed compiler diagnostic after the edit

```text
cannot use 100000000000000000000 (untyped int constant) as int value in variable declaration (overflows)
```

With `var`, the initializer has to fit the inferred type `int` at the declaration. It does not, so subtraction never executes. This is not runtime overflow followed by cancellation. The constant case shows exact computation, not unlimited runtime integers or unlimited compiler resources.

## 4. Destination representability is a boundary check

In the [`int8` boundary program](../lessons/009-constant-representability/main.go), the initializer of `n` comes from the constant `k`. A value is representable in `int8` if it can be expressed there exactly; the integer range is −128 through 127 inclusive.

```go
	const k = 127
	var n int8 = k
	fmt.Println(n)
```

**Predict.** Which declaration requires the value to fit a particular range? What will the original print?

```sh
go run ./lessons/009-constant-representability/main.go
```

Original output

```text
127
```

The first declaration leaves `k` untyped. The declaration of `n` checks whether its value fits `int8`. The original passes at the upper boundary.

**Try it.** Increase only the constant by one.

**Original line**

```go
	const k = 127
```

**Replacement line**

```go
	const k = 128
```

Does the edited program reach the print line? Which declaration or check decides?

Observed compiler diagnostic after the edit

```text
cannot use k (untyped int constant 128) as int8 value in variable declaration (overflows)
```

The untyped constant `128` is valid on its own; it is the `int8` initialization that fails. There is no wrapped negative result or runtime panic. Leaving a constant untyped postpones the choice of type; it does not remove the destination's constraints.

## 5. Fitting numerically is not enough for a typed constant

Read the [typed-constant exercise](../lessons/010-typed-constants/main.go). As in the last example, `n` has a declared type and takes its initial value from `k`. This time the destination is `int64`.

```go
	const k = 2
	var n int64 = k
	fmt.Println(n)
```

**Predict.** What will the original print? Does the absence of a type on `k` matter to the initialization?

```sh
go run ./lessons/010-typed-constants/main.go
```

Original output

```text
2
```

In the original, `k` is untyped and assignable to `int64` because its value is representable there.

**Try it.** Give `k` an explicit type without changing its value.

**Original line**

```go
	const k = 2
```

**Replacement line**

```go
	const k int8 = 2
```

The number fits both integer types. Is that enough to let `k` initialize `n` after the edit? Which rule would you check?

Observed compiler diagnostic after the edit

```text
cannot use k (constant 2 of type int8) as int64 value in variable declaration
```

Here `k` has type `int8`. The wider destination does not automatically turn it into `int64`. Unlike the previous failure, the number is not too large: the typed expression is not directly assignable. A constant has a fixed value, but it need not be untyped.

## 6. Conversion makes the requested type explicit

In the [explicit-conversion program](../lessons/011-explicit-conversion/main.go), the initializer uses `int64(k)`. The parentheses look like a call, but `int64` names a type, not a function.

```go
	const k int8 = 2
	var n int64 = int64(k)
	fmt.Println(n)
```

**Predict.** What type does the initializer present to the variable declaration? What will the original print?

```sh
go run ./lessons/011-explicit-conversion/main.go
```

Original output

```text
2
```

Trace the types: `k` is an `int8` constant; `int64(k)` produces an `int64` constant with the same value; that result initializes `n`. The conversion changes neither the declaration nor the type of `k`. Its effect here follows from the constant-expression rules, not from running a function body.

**Try it.** Use `k` directly instead of converting it.

**Original line**

```go
	var n int64 = int64(k)
```

**Replacement line**

```go
	var n int64 = k
```

Which types will the compiler compare after the edit? Will it allow the program to reach the print line?

Observed compiler diagnostic after the edit

```text
cannot use k (constant 2 of type int8) as int64 value in variable declaration
```

Without the conversion, the initializer is still `int8`, and the same mismatch as in the previous example prevents execution. This edit isolates one value-preserving conversion; other numeric conversions can change values, and not every conversion is allowed.

## Comprehension checks

Try answering before reading each explanation.

1. **Question** Why can the same literal `2` initialize an `int8` in one program but yield an `int` variable in another?

   **Answer** The [explicit destination `int8`](../lessons/006-explicit-variable-types/main.go) supplies the type and requires the value to fit. In [`var n = 2`](../lessons/007-default-variable-type/main.go) there is no explicit destination type, so Go uses the untyped integer initializer's default type. The literal does not impose one variable type in every context.

2. **Question** Why does changing `const` to `var` fail even though the printed expression simplifies to one?

   **Answer** [Creating the variable](../lessons/008-constant-computation/main.go) requires the initializer to fit the default `int`. It cannot, and the later arithmetic never executes. The constant expression can compute the small result without storing the large value in a variable.

3. **Question** Are the representability and assignability failures both caused by a number being too large?

   **Answer** No. The [out-of-range value](../lessons/009-constant-representability/main.go), 128, exceeds `int8`'s range. In the [typed assignment](../lessons/010-typed-constants/main.go), 2 fits, but the `int8` constant is not directly assignable to `int64`.

4. **Question** Does [the conversion](../lessons/011-explicit-conversion/main.go) change the declaration of `k`?

   **Answer** No. It produces an expression of type `int64`; `k` remains an `int8` constant. Removing the conversion exposes the original mismatch again.

For the language rules, see [Constants](https://go.dev/ref/spec#Constants), [Representability](https://go.dev/ref/spec#Representability), [Assignability](https://go.dev/ref/spec#Assignability), and [Conversions](https://go.dev/ref/spec#Conversions) in the Go specification.

Next, [Bindings, scope, and syntax](03-bindings-scope-and-syntax.md) follows a name through declarations, assignments, and nested blocks.
