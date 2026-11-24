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
These two extracts show where the variable gets its value and where Go reads it.

```go
	var n = 2
```

```go
	fmt.Println(n + n)
```

Each occurrence of `n` reads the same variable. What sum do you expect?

```sh
go run ./lessons/002-name-value/main.go
```

```text
4
```

**Try it.** Change the initializer from `2` to `5`. Both reads now give
`5`, so the program prints `10`.

## 3. Join two strings

Read this line from the [string program](../lessons/003-concatenate-strings/main.go).

```go
	fmt.Println("a" + "b")
```

With string operands, `+` joins the bytes of the left string to those of
the right string, in that order. Will you see the quotes or a space?

```sh
go run ./lessons/003-concatenate-strings/main.go
```

```text
ab
```

The quotes mark the boundaries of each literal in the source. The strings
contain just the two letters between them. **Try it.** Change `"b"` to
`"c"`. The first letter stays the same and the program prints `ac`.

## 4. Print a comparison

Read the expression in the [integer comparison](../lessons/004-compare-values/main.go).

```go
	fmt.Println(2 < 3)
```

The operator `<` asks whether its left operand is less than its right
operand. What value answers that question for these two numbers?

```sh
go run ./lessons/004-compare-values/main.go
```

```text
true
```

**Try it.** Change the left operand from `2` to `4`. The program prints
`false` and finishes successfully. Both `true` and `false` are boolean
values you can print directly.

## 5. Divide integer and floating-point constants

Open the [division program](../lessons/005-divide-literals/main.go).

```go
	fmt.Println(5 / 2)
```

Both operands are integer constants. Integer division truncates the
quotient toward zero. What value does the printer receive?

```sh
go run ./lessons/005-divide-literals/main.go
```

```text
2
```

**Try it.** Change only `5` to `5.0`. The floating-point constant makes
this a floating-point division. Its result includes the fractional part,
so the program prints `2.5`.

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
