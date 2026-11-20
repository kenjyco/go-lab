# Chapter 01 — Reading Go expressions

[Course index](README.md) · Next: [Types, constants, and conversions](02-types-constants-conversions.md)

## Before you begin

Use an installed **Go 1.27 or newer** and open a terminal at the repository
root, the directory containing `go.mod` and `lessons/`. No prior Go knowledge
is required. Check the selected toolchain in a POSIX shell such as sh, bash,
or zsh:

```sh
GOTOOLCHAIN=local go version
```

The prefix selects the installed toolchain for that command. For other shells,
see the [first-program instructions](../OPERATORS-GUIDE.md#open-the-repository-and-run-the-first-program).

## 1. Find the expression inside the envelope

Open the [addition program](../lessons/001-read-expression/main.go).
Before running it, predict the line that `fmt.Println(2 + 3)` will print.
Here is the complete source:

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

## 2. Set up an observation you can interpret

Run the unchanged program from the repository root:

```sh
GOTOOLCHAIN=local go run ./lessons/001-read-expression/main.go
run_status=$?
printf 'exit status: %s\n' "$run_status"
```

Expect stdout `5\n`, empty stderr, and exit status 0. Here `\n` denotes a
newline byte. The shell prints the separate `exit status:` line. Capture
`$?` immediately after `go run` so it still describes that process.

`package main` identifies an executable package, and the import makes `fmt`
available. After initialization, execution enters `main`. Inside the braces,
addition evaluates the operands `2` and `3`. `fmt.Println` receives their
sum, prints `5`, and adds the newline.

**Optional variation.** In a [disposable copy](README.md#create-a-disposable-practice-checkout),
edit only the right operand from `3` to `4` in the same file. From that
copy's root, repeat the command. Predict `6\n`, empty stderr, and status 0.
Return to the unchanged original root and repeat the command once more.
It should still print `5\n` with empty stderr and status 0.

## 3. A name supplies a value at two reads

Find the two reads in [the named-value program](../lessons/002-name-value/main.go). These are separate **extracts** from its body; surrounding comments and envelope are omitted:

```go
	var n = 2
```

```go
	fmt.Println(n + n)
```

The declaration introduces a variable named `n` and initializes it with `2`. In the expression on the next executable line, each occurrence of `n` reads that variable's value. The trace is therefore: initialize `n` to `2`; read `2` for the left operand; read `2` for the right operand; add to get `4`; print `4` and a newline.

Do not describe this as textual substitution. The declaration creates a named variable; it does not instruct a text editor to replace every letter `n` with a digit. Naming lets multiple expression locations refer to the chosen value. No reassignment, pointers, or shared-storage experiment is needed to establish that point.

**Predict first:** the disposable hypothetical edit changes only the initializer from `2` to `5`. Both reads then obtain `5`, so the addition produces `10`, not `7`. Run:

```sh
GOTOOLCHAIN=local go run ./lessons/002-name-value/main.go
run_status=$?
printf 'exit status: %s\n' "$run_status"
```

The unchanged baseline prints `4\n`; the controlled copy prints `10\n`. Both should have empty standard error and status 0. The unchanged baseline recheck should again print `4\n`.

## 4. Read the operands, not just the operator

### Text: the same plus sign, a different operation

Inspect [the string operands](../lessons/003-concatenate-strings/main.go). Extract:

```go
	fmt.Println("a" + "b")
```

Here the operands are string literals, not numbers. For strings, `+` concatenates byte sequences: the bytes of the left string followed by the bytes of the right string. The quotes delimit the source literals; they are not part of the resulting text. The trace is `"a"` followed by `"b"`, producing `"ab"`, then printing the two letters and a newline. There is no inserted space and no numeric conversion.

**Predict first:** change only `"b"` to `"c"` in a disposable hypothetical edit. The left bytes stay fixed, and the right bytes change; expect `ac\n` instead of baseline `ab\n`.

```sh
GOTOOLCHAIN=local go run ./lessons/003-concatenate-strings/main.go
run_status=$?
printf 'exit status: %s\n' "$run_status"
```

Both cases should exit 0 with empty standard error. This example establishes concatenation, not indexing, character processing, or the rules for converting numbers to text.

### Comparison: a value, not a branch

The [integer comparison](../lessons/004-compare-values/main.go) program contains this extract:

```go
	fmt.Println(2 < 3)
```

The comparison asks whether the left value is less than the right value. It produces the boolean value `true`. `Println` then prints that value and a newline. Nothing here chooses between branches: there is no `if` statement. A condition can itself be a value passed to printing.

**Predict first:** changing only the left operand from `2` to `4` is a disposable hypothetical edit. The comparison becomes false, so output changes from `true\n` to `false\n`. False is a perfectly successful result, not an error status.

```sh
GOTOOLCHAIN=local go run ./lessons/004-compare-values/main.go
run_status=$?
printf 'exit status: %s\n' "$run_status"
```

Both versions should exit 0 with empty standard error.

## 5. Division makes the operand distinction unavoidable

Inspect [the division expression](../lessons/005-divide-literals/main.go). Extract:

```go
	fmt.Println(5 / 2)
```

A familiar mathematical fraction can mislead you here. Both literals are integer constants, so this is integer division. Integer division truncates toward zero. For these positive operands, the quotient is `2`: the fractional part is discarded by the division, not hidden later by printing. `Println` receives the result `2`, so baseline output is `2\n`.

Now predict a **disposable hypothetical edit**: change only `5` to `5.0`. Although those spellings describe the same mathematical magnitude, they have different constant kinds. The resulting floating constant expression retains the fractional result `2.5`; output is `2.5\n`. The denominator and `/` did not change. This isolates why operator spelling alone is insufficient to predict a result.

```sh
GOTOOLCHAIN=local go run ./lessons/005-divide-literals/main.go
run_status=$?
printf 'exit status: %s\n' "$run_status"
```

Both cases should exit 0 with empty standard error. Do not generalize this constant example into “all numeric types mix automatically.” Explicit types, conversions, and overflow experiments are outside this chapter's boundary. The important result is narrower: operand kinds help determine division semantics.

## 6. Compare predictions with observations

The specified replays produced the following results, including unchanged-baseline rechecks. Here `\n` represents a newline; every listed case had empty standard error and status 0.

| Expression and source | Baseline stdout | Only disposable hypothetical edit | Changed stdout | Baseline recheck |
| --- | --- | --- | --- | --- |
| [integer addition](../lessons/001-read-expression/main.go) | `5\n` | operand `3` → `4` | `6\n` | `5\n` |
| [reading `n` twice](../lessons/002-name-value/main.go) | `4\n` | initializer `2` → `5` | `10\n` | `4\n` |
| [string concatenation](../lessons/003-concatenate-strings/main.go) | `ab\n` | `"b"` → `"c"` | `ac\n` | `ab\n` |
| [integer comparison](../lessons/004-compare-values/main.go) | `true\n` | left operand `2` → `4` | `false\n` | `true\n` |
| [integer division](../lessons/005-divide-literals/main.go) | `2\n` | numerator `5` → `5.0` | `2.5\n` | `2\n` |

These observations support the predictions; a run alone does not establish a universal language rule. Consult the installed Go specification’s expressions section for language guarantees and `go doc fmt.Println` for printing behavior. Implementation internals are a separate evidence category.

There are no test targets or test-name selectors in these five examples: these are file-based program runs, not assertion tests. None of the prescribed variants should fail compilation, be rejected by vet, fail an assertion, panic, block indefinitely, or report a race. Those outcomes are distinct, not interchangeable meanings of “failed.” A compile failure prevents program execution; a panic is a runtime failure; a timeout may reflect setup or blocking rather than a wrong value. Do not accept any nonzero status as confirmation of an expected result. Investigate unexpected failures without modifying the baseline. Tool diagnostic wording, paths, and timings are not portable expected output.

## Check your understanding

1. **Why does changing [the initializer of `n`](../lessons/002-name-value/main.go) change both operands?** Both occurrences read the same initialized variable. The edit changes the value available to both reads, not just one printed digit.
2. **Does [printing `false`](../lessons/004-compare-values/main.go) mean the command failed?** No. It is the correct boolean result of the changed comparison; printing it still exits successfully. A result value and an exit status answer different questions.
3. **In [the division program](../lessons/005-divide-literals/main.go), is the fraction lost during printing?** No. Integer division already produced `2`. Changing the numerator's literal kind changes the division result before printing.
4. **Why rerun the unchanged baseline?** It checks that the original result remains reproducible and that the controlled edit stayed isolated. It complements, rather than replaces, tracing the operands to explain the result.

You can now read outward from operands to a value and then to output. Next, [Types, constants, and conversions](02-types-constants-conversions.md) develops the distinctions that the division example has made visible.
