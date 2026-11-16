# Chapter 03 — Bindings, scope, and syntax

[Course index](README.md) · Previous: [Types, constants, and conversions](02-types-constants-conversions.md) · Next: [Functions, control, and example tests](04-functions-control-and-example-tests.md)

## Prerequisites and destination

Before starting, be able to read a variable declaration, distinguish a type from a value, predict an integer literal initializer’s default type, and recognize a boolean comparison. The [previous chapter](02-types-constants-conversions.md) is the prerequisite checkpoint for types and initializers. Here we keep the values simple: integers, a boolean, and a string. No reference-containing values are needed.

The central question is not just **“What value does this name have?”** It is **“Which variable does this occurrence of the name denote, and what operation changed it?”** Goals 012–016 develop that distinction. Goals 017–018 then separate harmless layout changes from line boundaries that affect parsing.

## Replay discipline

Use an installed Go **1.27 or newer**, with its matching `gofmt`. All commands below start at the repository root. `GOTOOLCHAIN=local` selects the installed toolchain rather than downloading another one. The prefix syntax is POSIX-shell syntax; in other shells, set the same environment variable using that shell’s mechanism before invoking Go.

For each experiment:

1. Read the linked source and predict before running.
2. Run the unchanged baseline and compare stdout, stderr, and exit status.
3. Make the specified **disposable hypothetical edit** only in a disposable copy. Repeat the identical command there.
4. Confirm the cause of any failure, then rerun the unchanged baseline.

Keep each command’s exit status directly; do not hide a failed command behind a successful pipeline or a later command. The programs here are finite and nonblocking; they need no external timeout. There are no test selectors or test timeouts in these goals: their observations use `go run` and, for layout, `gofmt`.

Successful runs below have empty stderr and exit status 0. Output blocks show exact program stdout, including their line breaks. The controlled compile failures have empty stdout and a nonzero status (observed as 1). Compiler diagnostics can include paths and line numbers; compare their causes rather than expecting a portable full diagnostic transcript.

## 1. A variable already has a value before you assign one

[Goal 012](../goals/012-zero-values.md) and its [source](../lessons/012-zero-values/main.go) introduce initialization without an explicit initializer. Extract:

```go
	var n int
	var b bool
	var s string
```

Predict the result of the source’s `fmt.Println(n, b, s == "")` before running:

```sh
GOTOOLCHAIN=local go run ./lessons/012-zero-values/main.go
```

Expected stdout:

```text
0 false true
```

Trace the three arguments separately. The integer variable contains zero. The boolean contains false. The string contains the empty string, so comparing it with `""` produces true. The final `true` is a comparison result, not the string’s value printed directly. This makes the otherwise invisible empty string observable.

The rule is type-specific zero initialization, not “all variables start as the integer 0.” These declarations establish predictable state without requiring a later assignment before reading them. This example does not establish behavior for reference-bearing types; those remain outside the goal’s scope.

**Disposable hypothetical edit:** change only `var n int` to `var n int = 7`. Predict `7 false true` followed by a newline, then repeat the command in the copy. The boolean and string remain unchanged because only the integer’s initialization changed. This is a controlled test of one declaration, not a rewrite of the whole program.

## 2. Copying an integer is not linking two names

[Goal 013](../goals/013-assign-copied-value.md) and its [source](../lessons/013-assign-copied-value/main.go) distinguish initialization from later assignment. The source declares `a` with 2, initializes `b` from `a`, then assigns 5 to `a`.

Predict both printed values:

```sh
GOTOOLCHAIN=local go run ./lessons/013-assign-copied-value/main.go
```

Expected stdout:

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

**Disposable hypothetical edit:** change only `a = 5` to `a = 9`. The same command now prints `9 2` followed by a newline. Changing a later assignment is not the same experiment as changing `a`’s original initializer: `b` has already been initialized when this assignment executes. Keep that ordering explicit. This scalar example does not justify conclusions about shared data inside reference-containing values.

## 3. Declaration and assignment answer different questions

[Goal 014](../goals/014-short-declarations.md) and its [source](../lessons/014-short-declarations/main.go) use `n := 2`, followed by `n = 5`. The first statement introduces a local variable; the second updates the existing one.

```sh
GOTOOLCHAIN=local go run ./lessons/014-short-declarations/main.go
```

Predict and then observe:

```text
5
```

**Disposable hypothetical edit:** replace only the second statement’s `=` with `:=`, making it `n := 5`. This is a compile failure: there is no new variable on that declaration’s left side in this scope. The program never reaches printing. It is not an assertion failure, runtime panic, blocking operation, or race, and no vet rejection is involved in this `go run` experiment.

The distinction is structural, not a preference for one spelling. Ask “Am I introducing a variable here?” before choosing declaration syntax. This goal deliberately leaves mixed old/new names and multiple-value assignments for later.

## 4. A block limits where a binding can be named

[Goal 015](../goals/015-lexical-scope.md) and its [source](../lessons/015-lexical-scope/main.go) use a plain nested block—no conditional or loop. Extract:

```go
	{
		inner := 2
		fmt.Println(inner)
	}
```

Predict whether `inner` is usable at the print, then run:

```sh
GOTOOLCHAIN=local go run ./lessons/015-lexical-scope/main.go
```

Expected stdout:

```text
2
```

The declaration introduces a binding whose lexical scope starts after the declaration and ends at the end of that block. The print lies within those boundaries. A block can therefore matter even when it does not choose or repeat execution.

**Disposable hypothetical edit:** move only `fmt.Println(inner)` after the nested block’s closing brace, keeping it inside `main`. Predict a compile failure, not a print of 2. At the new location, `inner` is undefined. The declaration inside the block is now also unused; both conditions were diagnosed in the controlled observation. Checking only “nonzero exit” would miss whether the intended scope error actually occurred.

Scope describes where a name can denote a binding in source text. It does not, by itself, establish a storage lifetime or prove when memory is reclaimed. This example needs no memory-lifetime model to explain its failure.

## 5. Same spelling, two distinct variables

[Goal 016](../goals/016-shadowed-bindings.md) and its [source](../lessons/016-shadowed-bindings/main.go) combine declaration, assignment, and scope. Extract:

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
GOTOOLCHAIN=local go run ./lessons/016-shadowed-bindings/main.go
```

Expected stdout:

```text
5
2
```

The outer declaration creates an integer initialized to 2. The nested declaration creates another integer initialized to 5. Inside the inner variable’s scope, the print resolves `n` to that inner binding: it shadows the outer binding. After the block, the inner binding is no longer visible, so the last print resolves `n` to the unchanged outer variable.

Nothing “restores” the outer value to 2. It was never changed.

**Disposable hypothetical edit:** replace only the inner `var n = 5` with `n = 5`. Now no inner variable is declared. Assignment finds the visible outer binding and changes it. Both prints therefore produce 5, on separate lines. Compare the traces:

| Operation inside the block | Inner print denotes | Final outer value |
| --- | --- | --- |
| Baseline declaration | Inner `n`, value 5 | 2 |
| Controlled assignment | Outer `n`, now 5 | 5 |

Shadowing is a relationship between bindings and visibility, not a temporary assignment that is automatically undone.

## 6. Formatting output is not program output

[Goal 017](../goals/017-standard-layout.md) and its [source](../lessons/017-standard-layout/main.go) deliberately use awkward but valid spacing. Source extract:

```go
func main() {
fmt.Println(  2+3  )
}
```

Predict two different kinds of stdout before running these commands separately:

```sh
gofmt ./lessons/017-standard-layout/main.go
GOTOOLCHAIN=local go run ./lessons/017-standard-layout/main.go
```

`gofmt` prints canonical **source text** and leaves the original file unchanged because there is no `-w`. Its canonical-output extract is:

```go
func main() {
	fmt.Println(2 + 3)
}
```

The run prints program output instead:

```text
5
```

**Disposable hypothetical edit:** change only the awkward statement’s spacing to `fmt.Println( 2 + 3 )`, leaving its tokens on the same line. Repeat both commands. The complete canonical source output is byte-identical between baseline and variation, and both runs print `5\n`. Both commands succeed with empty stderr.

The controlled observation is narrow: these spaces do not alter the expression or result. It is not evidence that every possible whitespace edit preserves parsing. Nor does printing formatted text mean that `gofmt` has rewritten the input file.

## 7. A newline can change the token boundary

[Goal 018](../goals/018-semicolon-boundary.md) and its [source](../lessons/018-semicolon-boundary/main.go) test the limit of that layout conclusion. Baseline extract:

```go
func main() {
	fmt.Println(5)
}
```

```sh
GOTOOLCHAIN=local go run ./lessons/018-semicolon-boundary/main.go
```

Predict and observe `5\n`, exit 0.

**Disposable hypothetical edit:** move only the opening brace from the `func main() {` line to the next line. The line then ends with `)`, a token that triggers automatic semicolon insertion at the line boundary. An inserted semicolon separates this function declaration’s signature from its body, so the edited declaration does not parse.

Repeat the same command in the disposable copy: expect a compile-time syntax failure before any program output, with a diagnostic identifying the semicolon/newline before the brace. Do not interpret this as a runtime problem or merely unconventional formatting. Goal 017 changed spacing within existing lines; this goal changes a line boundary that participates in parsing. Function design itself remains for the next chapter.

## Comprehension checks

1. **In Goal 012, does the final `true` mean strings have a boolean zero value?** No. The string’s zero value is `""`; the printed boolean comes from comparing that value with `""`. See the [source](../lessons/012-zero-values/main.go) and [goal](../goals/012-zero-values.md).
2. **Why does Goal 013’s changed assignment leave `b` at 2?** `b` received an integer value during initialization, before the assignment. It is not a continuing connection to `a`. See the [source](../lessons/013-assign-copied-value/main.go) and [goal](../goals/013-assign-copied-value.md).
3. **Why does Goal 016 print 2 last in the baseline but 5 last after the controlled edit?** The declaration creates an inner binding and leaves the outer one unchanged; assignment creates no inner binding and updates the outer one. See the [source](../lessons/016-shadowed-bindings/main.go) and [goal](../goals/016-shadowed-bindings.md).
4. **Does Goal 017 prove that moving the brace in Goal 018 is safe?** No. Canonicalizing same-line spacing preserves this expression, whereas a newline after `)` triggers semicolon insertion and prevents the edited declaration from parsing. Compare [017 source](../lessons/017-standard-layout/main.go), [017 goal](../goals/017-standard-layout.md), [018 source](../lessons/018-semicolon-boundary/main.go), and [018 goal](../goals/018-semicolon-boundary.md).

Carry forward three separate questions: **Which binding? Which value-changing operation? Which parsing boundary?** Keeping those questions separate makes the next chapter’s function and control-flow examples easier to trace.
