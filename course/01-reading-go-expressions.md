# Chapter 01 — Reading Go expressions

[Course index](README.md) · Next: [Types, constants, and conversions](02-types-constants-conversions.md)

## Before you begin

Use Go 1.27 or newer. Open a terminal in the directory containing `go.mod`
and `lessons/`. All five commands start there. If you need help finding Go
or the right folder, see the [first-program instructions](../OPERATORS-GUIDE.md#open-the-repository-and-run-the-first-program).

## 1. Add two numbers

Open the [addition program](../lessons/001-read-expression/main.go).
Here is the complete file. What value will reach `fmt.Println`?

```go
package main

import "fmt"

// After initialization, execution enters main.
func main() {
	// The addition expression is evaluated before printing; Println adds a newline.
	fmt.Println(2 + 3)
}
```

`package main` marks an executable package. The import gives the program
access to `fmt`. After initialization, Go calls `main`. Inside its braces,
`2 + 3` produces a sum. `fmt.Println` prints that value and ends the line.

```sh
go run ./lessons/001-read-expression/main.go
```

```text
5
```

If you have work to protect, see the [practice options](README.md#create-a-disposable-practice-checkout) before editing.

**Try it.** Change the right operand from `3` to `4`. Predict the sum,
save the file and run the same command. You should see `6`.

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

1. **Why does changing [the initializer of `n`](../lessons/002-name-value/main.go) change both operands?** Both occurrences read the same variable.
2. **Does [printing `false`](../lessons/004-compare-values/main.go) mean the command failed?** No. The comparison produced that boolean value and the program printed it successfully.
3. **Where did the fraction go in [the division program](../lessons/005-divide-literals/main.go)?** Integer division produced `2` before printing began.
4. **How can `+` produce a number in one program and text in another?** Its operands determine the operation. With two integers it adds. With two strings it concatenates.

Next, [Types, constants, and conversions](02-types-constants-conversions.md) asks when a value must fit a particular type.
