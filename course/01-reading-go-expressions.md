# Chapter 01 — Reading Go expressions

[Course index](README.md) · Next: [Types, constants, and conversions](02-types-constants-conversions.md)

## Before you begin

Use Go 1.27 or newer. Open a terminal in the directory containing `go.mod`
and `lessons/`. All five commands start there. If you need help finding Go
or the right folder, see the [first-program instructions](../OPERATORS-GUIDE.md#open-the-repository-and-run-the-first-program).

## 1. Add two numbers

Open the [addition program](../lessons/001-read-expression/main.go).
`package main` identifies the executable package. `import "fmt"` makes
Go's standard-library `fmt` package available in this file.

`func main()` declares the program's entry function. Go calls it after
program initialization. The braces `{` and `}` enclose its body.
[Program execution in the Go specification](https://go.dev/ref/spec#Program_execution)

Inside the body, `fmt.Println(2 + 3)` calls a function. Its one argument
is the expression `2 + 3`. The numbers `2` and `3` are the operands,
and the operator `+` adds them.

`go run` compiles and runs the program you name. Here is the complete file.

```go
package main

import "fmt"

func main() {
	fmt.Println(2 + 3)
}
```

**Predict.** What value does the expression supply to `fmt.Println`?
Check your prediction by running the program from the repository root
containing `go.mod` and `lessons/`. [Go command reference](https://pkg.go.dev/cmd/go#hdr-Compile_and_run_Go_program)

```sh
go run ./lessons/001-read-expression/main.go
```

```text
5
```

`fmt.Println` prints the resulting value and ends the line with a newline.
[`fmt.Println` reference](https://pkg.go.dev/fmt#Println)

**Try it.** To try the edit locally, see the [practice options](README.md#create-a-disposable-practice-checkout).
Replace the right operand `3` with `4` on the same line.

**Original line**

```go
fmt.Println(2 + 3)
```

**Replacement line**

```go
fmt.Println(2 + 4)
```

What do you predict the new program will print, and why?
If you made the edit, save the file and run the same command again.

```text
6
```

The operands are now `2` and `4`, so addition produces `6`.

## 2. Read a variable twice

Open the [named-value program](../lessons/002-name-value/main.go).
The declaration gives the variable `n` its initial value. The next line
reads that same variable twice.

```go
	var n = 2
	fmt.Println(n + n)
```

**Predict.** What sum will the original program print?

```sh
go run ./lessons/002-name-value/main.go
```

```text
4
```

**Try it.** Replace just the declaration in your practice copy.

**Original line**

```go
	var n = 2
```

**Replacement line**

```go
	var n = 5
```

What will the program print now? Why does changing one initializer affect
both operands of `n + n`?

Expected output after the edit

```text
10
```

Both reads now supply `5` to the same addition. The print expression stays
`n + n`.

## 3. Join two strings

With two string operands, `+` joins (concatenates) the strings. Read the
expression in the [string program](../lessons/003-concatenate-strings/main.go).

```go
	fmt.Println("a" + "b")
```

**Predict.** What will you see on the terminal? Will the line include
quotation marks or a space between the letters?

```sh
go run ./lessons/003-concatenate-strings/main.go
```

```text
ab
```

The quotes delimit each string literal in the source. Joining the strings
places the two letters side by side.

**Try it.** Replace the print line in your practice copy.

**Original line**

```go
	fmt.Println("a" + "b")
```

**Replacement line**

```go
	fmt.Println("a" + "c")
```

Which part of the output will stay the same, and which will change?

Expected output after the edit

```text
ac
```

Only the second string changed. Concatenation keeps the operands in order,
so `a` still comes first and `c` follows it.

## 4. Print a comparison

The operator `<` asks whether the left value is less than the right value.
The answer is a boolean, either `true` or `false`. Read the expression in
the [integer comparison](../lessons/004-compare-values/main.go).

```go
	fmt.Println(2 < 3)
```

**Predict.** Which boolean will this comparison print?

```sh
go run ./lessons/004-compare-values/main.go
```

```text
true
```

**Try it.** In your practice copy, change the left operand on the print line.

**Original line**

```go
	fmt.Println(2 < 3)
```

**Replacement line**

```go
	fmt.Println(4 < 3)
```

How does the new left operand change the truth of the comparison?

Expected output after the edit

```text
false
```

Four is greater than three, so `4 < 3` evaluates to `false`. The program
successfully prints that boolean value.

## 5. Divide integer and floating-point constants

The [division program](../lessons/005-divide-literals/main.go) divides
two integer constants. Integer division truncates the quotient toward zero.

```go
	fmt.Println(5 / 2)
```

**Predict.** What value does `5 / 2` produce before printing begins?

```sh
go run ./lessons/005-divide-literals/main.go
```

```text
2
```

**Try it.** In your practice copy, replace only the numerator on this line.

**Original line**

```go
	fmt.Println(5 / 2)
```

**Replacement line**

```go
	fmt.Println(5.0 / 2)
```

The operator and denominator stay the same. What quotient do you expect
with `5.0` as the numerator?

Expected output after the edit

```text
2.5
```

`5.0` is a floating-point constant, so this division produces a
floating-point constant and keeps the fractional part. `fmt.Println`
receives the result of that arithmetic.

## Compare your predictions

| Source | Original value | Change one input | Changed value |
| --- | --- | --- | --- |
| [Integer addition](../lessons/001-read-expression/main.go) | `5` | Right operand `3` → `4` | `6` |
| [Reading `n` twice](../lessons/002-name-value/main.go) | `4` | Initializer `2` → `5` | `10` |
| [String concatenation](../lessons/003-concatenate-strings/main.go) | `ab` | `"b"` → `"c"` | `ac` |
| [Integer comparison](../lessons/004-compare-values/main.go) | `true` | Left operand `2` → `4` | `false` |
| [Integer division](../lessons/005-divide-literals/main.go) | `2` | Numerator `5` → `5.0` | `2.5` |

## Check your understanding

1. **Question** Why does changing [the initializer of `n`](../lessons/002-name-value/main.go) change both operands?

   **Answer** Both occurrences read the same variable.

2. **Question** Does [printing `false`](../lessons/004-compare-values/main.go) mean the command failed?

   **Answer** No. The comparison produced that boolean value and the program printed it successfully.

3. **Question** Where did the fraction go in [the division program](../lessons/005-divide-literals/main.go)?

   **Answer** Integer division produced `2` before printing began.

4. **Question** How can `+` produce a number in one program and text in another?

   **Answer** Its operands determine the operation. With two integers it adds. With two strings it concatenates.

Next, [Types, constants, and conversions](02-types-constants-conversions.md) asks when a value must fit a particular type.
