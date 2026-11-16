# Chapter 01 — Reading Go expressions

[Course index](README.md) · Next: [Types, constants, and conversions](02-types-constants-conversions.md)

## Before you begin

You need to locate a file, open it as text, and run a terminal command. No earlier Go chapter is required. You should distinguish **source text** from the bytes a running program prints. This chapter develops Goals 001–005 in order: evaluate an expression, name a value, combine strings, produce a boolean, and distinguish two kinds of division.

The central habit is **predict, run, explain**. Do not begin by treating the terminal as a calculator. Locate the operands and operator, predict the value they produce, then account separately for how that value is printed. Each lesson is a complete, independent program, not a fragment to combine with its neighbors.

## 1. Find the expression inside the envelope

Open [the Goal 001 source](../lessons/001-read-expression/main.go) alongside [its specification](../goals/001-read-expression.md). Here is the complete source:

```go
package main

import "fmt"

// After initialization, execution enters main.
// The shell prefix GOTOOLCHAIN=local selects the installed toolchain; it is not Go syntax.
func main() {
	// The addition expression is evaluated before printing; Println adds a newline.
	fmt.Println(2 + 3)
}
```

Keep the envelope legible without making it today's main subject. `package main` identifies an executable program's package. The import makes `fmt` available. After initialization, execution enters `main`; the braces delimit its body. The expression to study is `2 + 3`, inside the call to `fmt.Println`.

Work from the inside outward:

1. The operands are the integer literals `2` and `3`.
2. Addition produces the value `5`.
3. `Println` prints that value and adds a newline.

Thus the output is one line containing `5`, not the source spelling `2 + 3`. In escaped notation, the exact standard output is `5\n`; `\n` denotes a newline byte, not two characters printed after the digit. The language's arithmetic rule explains the value; the library contract explains the newline. These are different parts of the explanation ([source](../lessons/001-read-expression/main.go), [Goal 001](../goals/001-read-expression.md)).

**Predict before running:** if only the operand `3` becomes `4`, which part of that trace changes? Addition now yields `6`; neither the entry point nor the printing behavior changes. This is a **disposable hypothetical edit**, not a change to your baseline.

## 2. Set up an observation you can interpret

Use an installed **Go 1.27 or newer**. All commands below start at the repository root, or at the corresponding root of a disposable copy. The `GOTOOLCHAIN=local` shell prefix selects the installed toolchain rather than automatic toolchain switching; it is not Go syntax ([Goal 001](../goals/001-read-expression.md), [source](../lessons/001-read-expression/main.go)). Check it first:

```sh
GOTOOLCHAIN=local go version
```

The `NAME=value command` prefix is POSIX-shell syntax. In another shell, set the same environment variable using that shell’s syntax before running `go`; do not copy the prefix unchanged into PowerShell. These five programs finish without input or blocking communication.

Run each lesson separately. The argument after `go run` is the same source-file target specified by its goal.

```sh
GOTOOLCHAIN=local go run ./lessons/001-read-expression/main.go
status=$?
printf 'exit status: %s\n' "$status"
```

Capture `$?` immediately, as above. A subsequent successful command or pipeline must not replace the status you meant to inspect. The `exit status:` line is shell reporting, **not program output**. For a successful baseline, expect standard output `5\n`, empty standard error, and status 0.

For every controlled experiment, keep the original baseline unchanged. Make a separate disposable copy of the repository, enter its root, change only the specified operand or initializer, and repeat the same command. Then return to the original repository root and rerun its baseline. This three-way comparison—baseline, one change, baseline recheck—is the verification discipline required by [Goals 001](../goals/001-read-expression.md), [002](../goals/002-name-value.md), [003](../goals/003-concatenate-strings.md), [004](../goals/004-compare-values.md), and [005](../goals/005-divide-literals.md).

## 3. A name supplies a value at two reads

Read [the Goal 002 program](../lessons/002-name-value/main.go) and [its specification](../goals/002-name-value.md). These are separate **extracts** from its body; surrounding comments and envelope are omitted:

```go
	var n = 2
```

```go
	fmt.Println(n + n)
```

The declaration introduces a variable named `n` and initializes it with `2`. In the expression on the next executable line, each occurrence of `n` reads that variable's value. The trace is therefore: initialize `n` to `2`; read `2` for the left operand; read `2` for the right operand; add to get `4`; print `4` and a newline.

Do not describe this as textual substitution. The declaration creates a named variable; it does not instruct a text editor to replace every letter `n` with a digit. Naming lets multiple expression locations refer to the chosen value. No reassignment, pointers, or shared-storage experiment is needed to establish that point ([source](../lessons/002-name-value/main.go), [Goal 002](../goals/002-name-value.md)).

**Predict first:** the disposable hypothetical edit changes only the initializer from `2` to `5`. Both reads then obtain `5`, so the addition produces `10`, not `7`. Run:

```sh
GOTOOLCHAIN=local go run ./lessons/002-name-value/main.go
status=$?
printf 'exit status: %s\n' "$status"
```

The unchanged baseline prints `4\n`; the controlled copy prints `10\n`. Both should have empty standard error and status 0. The unchanged baseline recheck should again print `4\n`.

## 4. Read the operands, not just the operator

### Text: the same plus sign, a different operation

[Goal 003](../goals/003-concatenate-strings.md) uses [this source](../lessons/003-concatenate-strings/main.go). Extract:

```go
	fmt.Println("a" + "b")
```

Here the operands are string literals, not numbers. For strings, `+` concatenates byte sequences: the bytes of the left string followed by the bytes of the right string. The quotes delimit the source literals; they are not part of the resulting text. The trace is `"a"` followed by `"b"`, producing `"ab"`, then printing the two letters and a newline. There is no inserted space and no numeric conversion ([source](../lessons/003-concatenate-strings/main.go), [Goal 003](../goals/003-concatenate-strings.md)).

**Predict first:** change only `"b"` to `"c"` in a disposable hypothetical edit. The left bytes stay fixed, and the right bytes change; expect `ac\n` instead of baseline `ab\n`.

```sh
GOTOOLCHAIN=local go run ./lessons/003-concatenate-strings/main.go
status=$?
printf 'exit status: %s\n' "$status"
```

Both cases should exit 0 with empty standard error. This example establishes concatenation, not indexing, character processing, or the rules for converting numbers to text.

### Comparison: a value, not a branch

The [Goal 004 source](../lessons/004-compare-values/main.go) contains this extract, governed by [Goal 004](../goals/004-compare-values.md):

```go
	fmt.Println(2 < 3)
```

The comparison asks whether the left value is less than the right value. It produces the boolean value `true`. `Println` then prints that value and a newline. Nothing here chooses between branches: there is no `if` statement. A condition can itself be a value passed to printing.

**Predict first:** changing only the left operand from `2` to `4` is a disposable hypothetical edit. The comparison becomes false, so output changes from `true\n` to `false\n`. False is a perfectly successful result, not an error status ([source](../lessons/004-compare-values/main.go), [Goal 004](../goals/004-compare-values.md)).

```sh
GOTOOLCHAIN=local go run ./lessons/004-compare-values/main.go
status=$?
printf 'exit status: %s\n' "$status"
```

Both versions should exit 0 with empty standard error.

## 5. Division makes the operand distinction unavoidable

Read [the Goal 005 source](../lessons/005-divide-literals/main.go) and [its specification](../goals/005-divide-literals.md). Extract:

```go
	fmt.Println(5 / 2)
```

A familiar mathematical fraction can mislead you here. Both literals are integer constants, so this is integer division. Integer division truncates toward zero. For these positive operands, the quotient is `2`: the fractional part is discarded by the division, not hidden later by printing. `Println` receives the result `2`, so baseline output is `2\n`.

Now predict a **disposable hypothetical edit**: change only `5` to `5.0`. Although those spellings describe the same mathematical magnitude, they have different constant kinds. The resulting floating constant expression retains the fractional result `2.5`; output is `2.5\n`. The denominator and `/` did not change. This isolates why operator spelling alone is insufficient to predict a result ([source](../lessons/005-divide-literals/main.go), [Goal 005](../goals/005-divide-literals.md)).

```sh
GOTOOLCHAIN=local go run ./lessons/005-divide-literals/main.go
status=$?
printf 'exit status: %s\n' "$status"
```

Both cases should exit 0 with empty standard error. Do not generalize this constant example into “all numeric types mix automatically.” Explicit types, conversions, and overflow experiments are outside this chapter's boundary. The important result is narrower: operand kinds help determine division semantics.

## 6. Compare predictions with observations

The specified replays produced the following results, including unchanged-baseline rechecks. Here `\n` represents a newline; every listed case had empty standard error and status 0.

| Goal and source | Baseline stdout | Only disposable hypothetical edit | Changed stdout | Baseline recheck |
| --- | --- | --- | --- | --- |
| [001](../goals/001-read-expression.md), [source](../lessons/001-read-expression/main.go) | `5\n` | operand `3` → `4` | `6\n` | `5\n` |
| [002](../goals/002-name-value.md), [source](../lessons/002-name-value/main.go) | `4\n` | initializer `2` → `5` | `10\n` | `4\n` |
| [003](../goals/003-concatenate-strings.md), [source](../lessons/003-concatenate-strings/main.go) | `ab\n` | `"b"` → `"c"` | `ac\n` | `ab\n` |
| [004](../goals/004-compare-values.md), [source](../lessons/004-compare-values/main.go) | `true\n` | left operand `2` → `4` | `false\n` | `true\n` |
| [005](../goals/005-divide-literals.md), [source](../lessons/005-divide-literals/main.go) | `2\n` | numerator `5` → `5.0` | `2.5\n` | `2\n` |

These observations support the predictions; a run alone does not establish a universal language rule. Consult the specification sections named in each goal for language guarantees and `fmt.Println` documentation for printing behavior. Implementation internals are a separate evidence category.

There are no test targets or test-name selectors in these five goals: these are file-based program runs, not assertion tests. None of the prescribed variants should fail compilation, be rejected by vet, fail an assertion, panic, block indefinitely, or report a race. Those outcomes are distinct, not interchangeable meanings of “failed.” A compile failure prevents program execution; a panic is a runtime failure; a timeout may reflect setup or blocking rather than a wrong value. Do not accept any nonzero status as confirmation of an expected result. Investigate unexpected failures without modifying the baseline. Tool diagnostic wording, paths, and timings are not portable expected output.

## Check your understanding

1. **Why does changing one initializer in Goal 002 change both operands?** Both occurrences read the same initialized variable. The edit changes the value available to both reads, not just one printed digit ([source](../lessons/002-name-value/main.go), [goal](../goals/002-name-value.md)).
2. **Does `false` in Goal 004 mean the command failed?** No. It is the correct boolean result of the changed comparison; printing it still exits successfully. A result value and an exit status answer different questions ([source](../lessons/004-compare-values/main.go), [goal](../goals/004-compare-values.md)).
3. **Is Goal 005's baseline losing the fraction during printing?** No. Integer division already produced `2`. Changing the numerator's literal kind changes the division result before printing ([source](../lessons/005-divide-literals/main.go), [goal](../goals/005-divide-literals.md)).
4. **Why rerun the unchanged baseline?** It checks that the original result remains reproducible and that the controlled edit stayed isolated. It complements, rather than replaces, the operand-by-operand explanation required throughout [Goals 001](../goals/001-read-expression.md)–[005](../goals/005-divide-literals.md).

You can now read outward from operands to a value and then to output. Next, [Types, constants, and conversions](02-types-constants-conversions.md) develops the distinctions that the division example has made visible.
