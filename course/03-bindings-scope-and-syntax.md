# Chapter 03 — Bindings, scope, and syntax

[Course index](README.md) · Previous: [Types, constants, and conversions](02-types-constants-conversions.md) · Next: [Functions, control, and example tests](04-functions-control-and-example-tests.md)

## Prerequisites and destination

Before starting, be able to read a variable declaration, distinguish a type from a value, predict an integer literal initializer’s default type, and recognize a boolean comparison. Review [types and initializers](02-types-constants-conversions.md) if needed. Here we use integers, a boolean, and a string, without reference-containing values.

**Which binding does a name refer to? Which operation changes a value? When does a line boundary change Go syntax?**

A declaration introduces a variable, and initialization supplies its starting value. An assignment can change an existing variable. Initializing one variable from another integer variable copies the value, not a link to the variable. A binding connects a name to a variable; its scope is the part of the source where that binding can be used. An inner declaration can hide (shadow) an outer binding with the same name. Finally, formatting displays source in a standard layout, while running executes the program. Some newlines matter to the parser even when other spacing does not.

## Read and run

Use Go 1.27 or newer and its matching `gofmt`. Run the commands from the repository root containing `go.mod`. The excerpts omit `package main`, the `fmt` import, and any surrounding code not shown. Each example links to the full file.

Try edits only in a [disposable practice copy](README.md#create-a-disposable-practice-checkout). Replace the original with the alternative at the same location, then repeat the command from the root of that copy. A compiler rejection happens before the program can print anything. For help getting started, see the [first-program instructions](../OPERATORS-GUIDE.md#open-the-repository-and-run-the-first-program). Diagnostic wording can vary with the toolchain; source coordinates are omitted below.

## 1. A variable already has a value before you assign one

The [zero-value program](../lessons/012-zero-values/main.go) declares three variables without explicit initializers. `s == ""` asks whether `s` equals the empty string.

```go
	var n int
	var b bool
	var s string
	fmt.Println(n, b, s == "")
```

**Question** What will each of the three arguments contribute to the printed line?

```sh
go run ./lessons/012-zero-values/main.go
```

**Original output**

```text
0 false true
```

**Answer** Each variable starts with its type’s zero value: `0` for `int`, `false` for `bool`, and `""` for `string`. The last `true` is the result of the comparison, not the string itself. This makes the otherwise invisible empty string observable.

Zero values depend on the type: integer, floating-point, and complex types all start at numeric zero, not necessarily a value of type `int`. No later assignment is needed before reading these variables. Later chapters cover values that can refer to shared storage. See [The zero value](https://go.dev/ref/spec#The_zero_value) in the Go specification.

**Try it.** Give only `n` an explicit initializer.

**Original line**

```go
	var n int
```

**Replacement line**

```go
	var n int = 7
```

**Question** Which parts of the printed line change, and which stay the same?

**Expected output after the edit**

```text
7 false true
```

**Answer** Only `n` starts with a different value. The other two variables still receive their types’ zero values, so the comparison is still true.

## 2. Copying an integer is not linking two names

In the [integer-copy program](../lessons/013-assign-copied-value/main.go), read the statements from top to bottom. Notice where `b` gets its starting value and where the assignment to `a` occurs.

```go
	var a = 2
	var b = a
	a = 5
	fmt.Println(a, b)
```

**Question** What two values will the final line print, in order?

```sh
go run ./lessons/013-assign-copied-value/main.go
```

**Original output**

```text
5 2
```

**Answer** The initializer reads `a` once, when `b` is declared. The later assignment changes `a` without re-evaluating `b`’s initializer.

| Step | Value in `a` | Value in `b` |
| --- | --- | --- |
| Declare `a` | 2 | Not declared yet |
| Initialize `b` from `a` | 2 | 2 |
| Assign 5 to `a` | 5 | 2 |

**Try it.** Change the assignment, not the initializer for `a`.

**Original line**

```go
	a = 5
```

**Replacement line**

```go
	a = 9
```

**Question** At the moment this assignment runs, what value has `b` already received? What will the print show?

**Expected output after the edit**

```text
9 2
```

**Answer** `b` already received `2`, so only the first printed value changes. Editing `a`’s original initializer instead would change the value `b` receives. This example copies an integer; it does not tell us whether other kinds of values can refer to shared data.

## 3. Declaration and assignment answer different questions

In the [short-declaration example](../lessons/014-short-declarations/main.go), `:=` is the short form for declaring and initializing a local variable. The `=` on the next line assigns to an existing variable.

```go
	n := 2
	n = 5
	fmt.Println(n)
```

**Question** Which statement introduces `n`, and what value will the print read?

```sh
go run ./lessons/014-short-declarations/main.go
```

**Original output**

```text
5
```

**Answer** `n := 2` introduces `n`. The assignment replaces its starting value with `5` before the print reads it.

**Try it.** Use `:=` on the second statement too.

**Original line**

```go
	n = 5
```

**Replacement line**

```go
	n := 5
```

**Question** A short declaration needs at least one new non-blank variable. Does the edited line introduce one in this block?

**Observed compiler diagnostic after the edit**

```text
no new variables on left side of :=
```

**Answer** No. The only name on the left is `n`, already declared in that same block. Compilation stops before the print can run. The next chapter covers assignments with multiple values and short declarations that mix old and new names. See [Short variable declarations](https://go.dev/ref/spec#Short_variable_declarations) in the Go specification.

## 4. A block limits where a binding can be named

The [block-scope example](../lessons/015-lexical-scope/main.go) uses a plain block inside `main`. The inner braces are not part of a conditional or a loop.

```go
	{
		inner := 2
		fmt.Println(inner)
	}
```

**Question** Is `inner` usable at this print? If so, what will the program print?

```sh
go run ./lessons/015-lexical-scope/main.go
```

**Original output**

```text
2
```

**Answer** The local variable’s scope begins at the end of its declaration and ends at the end of the block. The print is inside those boundaries, so it reads `2`. A plain block can limit visibility without choosing or repeating execution.

**Try it.** Move the print past the inner closing brace, keeping it inside `main`.

**Original region**

```go
	{
		inner := 2
		fmt.Println(inner)
	}
```

**Replacement region**

```go
	{
		inner := 2
	}
	fmt.Println(inner)
```

**Question** Which scope boundary does the print cross? Does the moved print still count as a use of the declaration?

**Observed compiler diagnostic after the edit**

```text
declared and not used: inner
undefined: inner
```

**Answer** After the closing brace, the print cannot refer to the inner binding. That leaves the local variable unused and the name at the new print location undefined. The program does not run. Scope describes visibility in source, not how long storage lasts or when memory is reclaimed. See [Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope) in the Go specification.

## 5. Same spelling, two distinct variables

In the [shadowing example](../lessons/016-shadowed-bindings/main.go), call the two declared variables **outer `n`** and **inner `n`** as you trace them. These are labels for your reasoning, not edits to the source.

```go
	var n = 2
	{
		var n = 5
		fmt.Println(n)
	}
	fmt.Println(n)
```

**Question** Which declaration does each print refer to, and what value does it read?

```sh
go run ./lessons/016-shadowed-bindings/main.go
```

**Original output**

```text
5
2
```

**Answer** Inside the block, the inner `n` shadows the outer `n`, so the first print reads `5`. After the block, only the outer `n` is visible, so the second print reads `2`. Nothing restores the outer value: it was never changed.

**Try it.** Replace just the declaration inside the block with an assignment.

**Original line**

```go
		var n = 5
```

**Replacement line**

```go
		n = 5
```

**Question** Without an inner declaration, which variable does the assignment change? What does each print read now?

**Expected output after the edit**

```text
5
5
```

**Answer** The assignment finds the visible outer `n` and changes it to `5`. Both prints read that same variable.

| Operation inside the block | Inner print denotes | Final outer value |
| --- | --- | --- |
| Original declaration | Inner `n`, value 5 | 2 |
| Assignment | Outer `n`, now 5 | 5 |

## 6. Formatting output is not program output

The [unformatted program](../lessons/017-standard-layout/main.go) uses valid Go with deliberately awkward spacing. Compare what a formatter displays with what running the program prints.

```go
func main() {
fmt.Println(  2+3  )
}
```

**Question** How might `gofmt` lay out this function body? What will the program itself print?

```sh
gofmt ./lessons/017-standard-layout/main.go
```

**Canonical source extract**

```go
func main() {
	fmt.Println(2 + 3)
}
```

```sh
go run ./lessons/017-standard-layout/main.go
```

**Original output**

```text
5
```

**Answer** `gofmt` indents the statement and standardizes spacing in the source it displays. Without `-w`, it leaves the file unchanged. `go run` executes the original program: the addition produces `5`, and `fmt.Println` prints that value followed by a newline. See the [gofmt command documentation](https://pkg.go.dev/cmd/gofmt).

**Try it.** Change only the spacing on the print line, keeping it unindented.

**Original line**

```go
fmt.Println(  2+3  )
```

**Replacement line**

```go
fmt.Println( 2 + 3 )
```

**Question** Will either command display something different after this edit? Why or why not?

**Expected output after the edit** (`go run`)

```text
5
```

**Answer** The tokens stay in the same order on the same line, so the program still adds the same two numbers. The full canonical source printed by `gofmt` is also identical for both versions.

## 7. A newline can change the token boundary

The [newline example](../lessons/018-semicolon-boundary/main.go) keeps the opening brace of `main` on the same line as the function signature. Notice which token ends that line.

```go
func main() {
	fmt.Println(5)
}
```

**Question** What does the original program print with the body attached to the signature this way?

```sh
go run ./lessons/018-semicolon-boundary/main.go
```

**Original output**

```text
5
```

**Answer** The opening `{` starts the body on the signature line. The program runs and prints the `5` supplied to `fmt.Println`.

**Try it.** Move only the opening brace to the next line.

**Original region**

```go
func main() {
	fmt.Println(5)
}
```

**Replacement region**

```go
func main()
{
	fmt.Println(5)
}
```

**Question** The signature line now ends with `)`. What does Go insert at that line boundary, and can the brace still start the function body?

**Observed compiler diagnostic after the edit**

```text
syntax error: unexpected semicolon or newline before {
```

**Answer** Go automatically inserts a semicolon after the closing `)` at the end of the line. This separates the signature from the body, so the edited declaration does not parse and the program never runs. Unlike the spacing edit in the previous example, this newline changes the syntax, not just how the source looks. See [Semicolons](https://go.dev/ref/spec#Semicolons) in the Go specification. Function design is for the next chapter.

## Comprehension checks

1. **Question** In the [zero-value program](../lessons/012-zero-values/main.go), does the final `true` mean strings have a boolean zero value?

   **Answer** No. The string’s zero value is `""`. The printed boolean comes from comparing that value with `""`.

2. **Question** Why does the changed assignment to `a` leave `b` at `2` in the [integer-copy program](../lessons/013-assign-copied-value/main.go)?

   **Answer** `b` received an integer value during initialization, before the assignment. It has no continuing connection to `a`.

3. **Question** Why does the [shadowing example](../lessons/016-shadowed-bindings/main.go) print `2` last in the original but `5` last after the edit?

   **Answer** The declaration creates an inner binding and leaves the outer one unchanged. The assignment creates no inner binding and updates the outer one.

4. **Question** Does canonical formatting prove that moving the opening brace is safe? Compare [the unformatted program](../lessons/017-standard-layout/main.go) and [the newline example](../lessons/018-semicolon-boundary/main.go).

   **Answer** No. Canonicalizing the same-line spacing preserves the expression, whereas a newline after `)` triggers semicolon insertion and prevents the edited declaration from parsing.

Carry forward three questions: **Which binding? Which value-changing operation? Which parsing boundary?** Keep them separate as you move on to [Functions, control, and example tests](04-functions-control-and-example-tests.md).
