# Chapter 03 — Bindings, scope, and syntax

[Course index](README.md) · Previous: [Types, constants, and conversions](02-types-constants-conversions.md) · Next: [Functions, control, and example tests](04-functions-control-and-example-tests.md)

## Prerequisites and destination

Before starting, be able to read a variable declaration, distinguish a type from a value, predict an integer literal initializer’s default type, and recognize a boolean comparison. The [previous chapter](02-types-constants-conversions.md) is the prerequisite checkpoint for types and initializers. Here we keep the values simple: integers, a boolean, and a string. No reference-containing values are needed.

The central question is not just **“What value does this name have?”** It is **“Which variable does this occurrence of the name denote, and what operation changed it?”** First trace each declaration and assignment. Then separate harmless layout changes from line boundaries that affect parsing.

## Read and run

Use Go 1.27 or newer and its matching `gofmt`. Start in the directory
containing `go.mod`. Read each linked file and predict which declaration
each name refers to. Then run the command and compare the printed lines.

For a deliberate compile error, make the edit in a separate
[practice copy](README.md#create-a-disposable-practice-checkout).
The compiler reports the problem before the program can print anything.
Look for the cause given in the example.

## 1. A variable already has a value before you assign one

Read [zero values](../lessons/012-zero-values/main.go). Each declaration omits an initializer. Extract:

```go
	var n int
	var b bool
	var s string
```

Predict the result of the source’s `fmt.Println(n, b, s == "")` before running:

```sh
go run ./lessons/012-zero-values/main.go
```

```text
0 false true
```

Trace the three arguments separately. The integer variable contains zero. The boolean contains false. The string contains the empty string, so comparing it with `""` produces true. The final `true` is a comparison result, not the string’s value printed directly. This makes the otherwise invisible empty string observable.

The rule is type-specific zero initialization, not “all variables start as the integer 0.” These declarations establish predictable state without requiring a later assignment before reading them. Later chapters examine values that can refer to shared storage.

**Try it.** Change only `var n int` to `var n int = 7`. Run it again. The line now reads `7 false true`. The boolean and string remain unchanged because only the integer’s initialization changed.

## 2. Copying an integer is not linking two names

Trace [copying an integer](../lessons/013-assign-copied-value/main.go). The source declares `a` with 2, initializes `b` from `a`, then assigns 5 to `a`.

Predict both printed values:

```sh
go run ./lessons/013-assign-copied-value/main.go
```

```text
5 2
```

A useful worked trace tracks variables rather than treating the initializer as a permanent equation:

| Step | Value in `a` | Value in `b` |
| --- | --- | --- |
| Declare `a` | 2 | Not declared yet |
| Initialize `b` from `a` | 2 | 2 |
| Assign 5 to `a` | 5 | 2 |

The initializer reads `a`’s current integer value and uses that value to initialize a different variable. Later assignment replaces only `a`’s stored value. It does not re-evaluate `b`’s initializer.

**Try it.** Change only `a = 5` to `a = 9`. The same command now prints `9 2`. Changing a later assignment is not the same experiment as changing `a`’s original initializer: `b` has already been initialized when this assignment executes. Keep that ordering explicit. This scalar example does not justify conclusions about shared data inside reference-containing values.

## 3. Declaration and assignment answer different questions

Compare the two lines in [the short-declaration example](../lessons/014-short-declarations/main.go). The program uses `n := 2`, followed by `n = 5`. The first statement introduces a local variable; the second updates the existing one.

```sh
go run ./lessons/014-short-declarations/main.go
```

```text
5
```

**Try it in a copy.** Replace only the second statement’s `=` with `:=`, making it `n := 5`. This is a compile failure: there is no new variable on that declaration’s left side in this scope. The program never reaches printing.

The distinction is structural, not a preference for one spelling. Ask “Am I introducing a variable here?” before choosing declaration syntax. The examples introduce mixed old/new names and multiple-value assignments in the next chapter.

## 4. A block limits where a binding can be named

Trace the nested block in [block scope](../lessons/015-lexical-scope/main.go). The nested block has no conditional or loop. Extract:

```go
	{
		inner := 2
		fmt.Println(inner)
	}
```

Predict whether `inner` is usable at the print, then run:

```sh
go run ./lessons/015-lexical-scope/main.go
```

```text
2
```

The declaration introduces a binding whose lexical scope starts after the declaration and ends at the end of that block. The print lies within those boundaries. A block can therefore matter even when it does not choose or repeat execution.

**Try it in a copy.** Move only `fmt.Println(inner)` after the nested block’s closing brace, keeping it inside `main`. Predict a compile failure, not a print of 2. At the new location, `inner` is undefined. The compiler also reports that the declaration left inside the block is unused.

Scope describes where a name can denote a binding in source text. It does not, by itself, establish a storage lifetime or prove when memory is reclaimed. This example needs no memory-lifetime model to explain its failure.

## 5. Same spelling, two distinct variables

Follow [the inner and outer bindings](../lessons/016-shadowed-bindings/main.go). Extract:

```go
	var n = 2
	{
		var n = 5
		fmt.Println(n)
	}
	fmt.Println(n)
```

Before running, name the variables in your reasoning: **outer `n`** and **inner `n`**. These are explanatory labels, not source edits.

```sh
go run ./lessons/016-shadowed-bindings/main.go
```

```text
5
2
```

The outer declaration creates an integer initialized to 2. The nested declaration creates another integer initialized to 5. Inside the inner variable’s scope, the print resolves `n` to that inner binding: it shadows the outer binding. After the block, the inner binding is no longer visible, so the last print resolves `n` to the unchanged outer variable.

Nothing “restores” the outer value to 2. It was never changed.

**Try it.** Replace only the inner `var n = 5` with `n = 5`. Now no inner variable is declared. Assignment finds the visible outer binding and changes it. Both prints therefore produce 5, on separate lines. Compare the traces:

| Operation inside the block | Inner print denotes | Final outer value |
| --- | --- | --- |
| Baseline declaration | Inner `n`, value 5 | 2 |
| Assignment | Outer `n`, now 5 | 5 |

Shadowing is a relationship between bindings and visibility, not a temporary assignment that is automatically undone.

## 6. Formatting output is not program output

Open [the unformatted program](../lessons/017-standard-layout/main.go). The tracked spacing is awkward but valid. Source extract:

```go
func main() {
fmt.Println(  2+3  )
}
```

What will the formatter display?

```sh
gofmt ./lessons/017-standard-layout/main.go
```

`gofmt` prints canonical **source text** and leaves the original file unchanged because there is no `-w`. Its canonical-output extract is:

```go
func main() {
	fmt.Println(2 + 3)
}
```

Now run the program itself.

```sh
go run ./lessons/017-standard-layout/main.go
```

```text
5
```

**Try it.** Change only the awkward statement’s spacing to `fmt.Println( 2 + 3 )`, leaving its tokens on the same line. Repeat both commands. The formatter displays the same source in both cases. Each time you run the program, it prints `5`.

Spacing within this expression leaves its tokens in the same order. Next, try a newline at the end of a function signature.

## 7. A newline can change the token boundary

Compare the line boundaries in [the newline before a brace](../lessons/018-semicolon-boundary/main.go). Baseline extract:

```go
func main() {
	fmt.Println(5)
}
```

```sh
go run ./lessons/018-semicolon-boundary/main.go
```

```text
5
```

**Try it in a copy.** Move only the opening brace from the `func main() {` line to the next line. The line then ends with `)`, a token that triggers automatic semicolon insertion at the line boundary. An inserted semicolon separates this function declaration’s signature from its body, so the edited declaration does not parse.

Repeat the same command in the disposable copy: expect a compile-time syntax failure before any program output, with a diagnostic identifying the semicolon/newline before the brace. Do not interpret this as a runtime problem or merely unconventional formatting. Formatting changed spacing within existing lines; moving the brace changes a line boundary that participates in parsing. Function design itself remains for the next chapter.

## Comprehension checks

1. **In the zero-value program, does the final `true` mean strings have a boolean zero value?** No. The string’s zero value is `""`; the printed boolean comes from comparing that value with `""`. See [zero values](../lessons/012-zero-values/main.go).
2. **Why does the changed assignment to `a` leave `b` at 2?** `b` received an integer value during initialization, before the assignment. It is not a continuing connection to `a`. See [copying an integer](../lessons/013-assign-copied-value/main.go).
3. **Why does the shadowing example print 2 last in the baseline but 5 last after the edit?** The declaration creates an inner binding and leaves the outer one unchanged; assignment creates no inner binding and updates the outer one. See [shadowing a binding](../lessons/016-shadowed-bindings/main.go).
4. **Does canonical formatting prove that moving the opening brace is safe?** No. Canonicalizing same-line spacing preserves this expression, whereas a newline after `)` triggers semicolon insertion and prevents the edited declaration from parsing. Compare [the unformatted program](../lessons/017-standard-layout/main.go) and [the newline before a brace](../lessons/018-semicolon-boundary/main.go).

Carry forward three separate questions: **Which binding? Which value-changing operation? Which parsing boundary?** Keeping those questions separate makes the next chapter’s function and control-flow examples easier to trace.
