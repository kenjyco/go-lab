# Chapter 08 — Defined types, methods, and interfaces

[Course index](README.md) · Previous: [Maps, structs, pointers, and parameters](07-maps-structs-pointers-and-parameters.md) · Next: [Variadics and error contracts](09-variadics-and-error-contracts.md)

## Prerequisites: keep the copying model

Before continuing, you should be able to trace assignment into a parameter, copying an integer struct field, and copying a pointer without copying its target. The previous chapter's central distinction still applies: replacing a local value differs from changing storage reached through that value. Also recall that an untyped constant can initialize a typed variable when its value is representable, whereas converting an already typed value is a separate operation.

Goals 057–063 add three questions to that model:

- **Identity:** is this another name for a type, or a distinct type?
- **Behavior:** which methods belong to the type of this value?
- **Payload:** when an interface receives a value, what type and value does it retain?

These questions build toward a surprising but consistent result: an interface holding a nil pointer need not itself be nil.

## Replay discipline

Start every command below at the repository root, using installed **Go 1.27 or newer**. `GOTOOLCHAIN=local` selects the installed toolchain rather than downloading another one. The environment-variable prefix is POSIX shell syntax; other shells require their native environment-setting syntax.

Predict before running. Each controlled variant is a **disposable hypothetical edit**, made only in a disposable copy. Repeat that lesson's exact baseline command there, inspect stdout, stderr, and exit status, then rerun the unchanged baseline. Do not modify the baseline or combine multiple edits. No setup or copy commands are prescribed here.

All seven programs are finite and nonblocking; no external timeout is needed. They use printed observations, not named tests. Successful runs below exit 0 with empty stderr; every displayed output line ends in a newline. The two failing variants are **compile failures**, with empty stdout and nonzero command status. They are not vet rejections, failed test assertions, panics, blocking, or race reports. Diagnostic wording and source positions can vary, so identify the type-rule violation rather than matching a full diagnostic string.

## 1. Naming a type is not always creating a type

Read [Goal 057](../goals/057-defined-type-alias.md) and its [source](../lessons/057-defined-type-alias/main.go). The declaration is this extract:

```go
type Count = int
```

The assignment and observation are this extract:

```go
	var c Count = 2
	var n int = c
	fmt.Println(n)
```

**Predict:** is an explicit conversion necessary between `Count` and `int` here?

```sh
GOTOOLCHAIN=local go run ./lessons/057-defined-type-alias/main.go
```

Expected stdout:

```text
2
```

The equals sign makes `Count` an **alias**: it names the existing type `int`. The declarations of `c` and `n` therefore use the same type, despite their different spellings.

**Disposable hypothetical edit:** remove only `=` from the type declaration. Repeating the command now fails to compile: `Count` becomes a distinct defined type whose underlying type is `int`. The assignment from the typed variable `c` to `n` is no longer permitted without conversion. Shared underlying representation does not make these two defined types identical.

Trace the changed program carefully. Initializing `c` from the untyped constant `2` still works: the constant is representable in `Count`. The later assignment uses a **typed variable**, not an untyped constant. Its stored numeric value being 2 does not invoke the constant rule again. The previously learned `int(c)` conversion could resolve that mismatch, but it is not this controlled experiment.

This is a type-identity boundary, not a storage-sharing boundary. No method or pointer is involved, and the compiler rejects the changed program before any print executes.

## 2. A receiver is another value received by a call

### A value receiver changes its local copy

Read [Goal 058](../goals/058-value-receiver.md) and its [source](../lessons/058-value-receiver/main.go). This separate program defines `Count` as a struct with integer field `N`. Its method body is the following extract:

```go
func (c Count) Inc() Count {
	// N is an integer field: increment only this copy, then return it.
	c.N++
	return c
}
```

The receiver declaration `(c Count)` associates `Inc` with `Count` and names the received value `c`. The trailing `Count` is the result type. In `original.Inc()`, the receiver comes from the expression before the dot; it still follows the copying rule learned for parameters.

**Predict:** starting with `original.N` equal to 2, will both the original and returned result contain 3?

```sh
GOTOOLCHAIN=local go run ./lessons/058-value-receiver/main.go
```

Expected stdout:

```text
2 3
```

Worked trace:

1. `original` holds a struct whose integer field is 2.
2. The call copies that struct value into receiver `c`.
3. `c.N++` changes the receiver copy's field to 3.
4. Returning `c` supplies the value stored in `result`; `original.N` remains 2.

**Disposable hypothetical edit:** change only the initial `N` from 2 to 5. The same command prints `5 6`. This varies the data while preserving the copy mechanism.

A value receiver is not a promise of immutability. This example has an integer field; a receiver containing references could still reach shared storage. The field-copy lesson remains applicable rather than being overridden by method syntax.

### A pointer receiver reaches the original target

Now read [Goal 059](../goals/059-pointer-receiver.md) and its [source](../lessons/059-pointer-receiver/main.go). Method declaration extract:

```go
func (c *Count) Inc() { c.N++ }
```

This receiver gets a pointer value. In this context, selecting `c.N` accesses the field of the pointed-to struct. The caller explicitly supplies `&c` with `(&c).Inc()`.

**Predict:** does copying that pointer isolate the target from mutation?

```sh
GOTOOLCHAIN=local go run ./lessons/059-pointer-receiver/main.go
```

It prints `3`. The pointer value is copied into the receiver, but that copy still designates the caller's `Count`. The field write reaches that target. **Disposable hypothetical edit:** change only the initial field from 2 to 5; stdout becomes `6`.

Compare the two lessons without pretending they are the same program with one edited receiver. Goal 058 increments a struct copy and returns it. Goal 059 receives an explicit pointer, mutates its target, and returns no result. Neither example establishes nil-pointer behavior or a general performance advantage for one receiver style.

## 3. Method sets answer interface assignment questions

[Goal 060](../goals/060-interface-method-set.md) and its [source](../lessons/060-interface-method-set/main.go) introduce a one-method interface. The relevant extract is:

```go
	var i interface{ Inc() } = &c
	i.Inc()
```

`interface{ Inc() }` requires a method named `Inc` with no parameters and no results. A concrete type satisfies that requirement through its **method set**; this program needs no separate declaration saying that `*Count` implements the interface.

Here `Inc` has a pointer receiver. It belongs to `*Count`'s method set, not `Count`'s.

**Predict:** after storing `&c` in the interface, does calling through `i` still reach `c`?

```sh
GOTOOLCHAIN=local go run ./lessons/060-interface-method-set/main.go
```

It prints `3`. The interface contains a pointer to the original struct, and the method call uses that pointer to increment its field.

**Disposable hypothetical edit:** change only the interface initializer from `&c` to `c`. Compilation fails because `Count` lacks the required `Inc` in its method set. The program does not run and then discover a missing method; interface satisfaction is checked before execution.

### Why a direct call can still work

[Goal 061](../goals/061-addressable-method-call.md) and its [source](../lessons/061-addressable-method-call/main.go) deliberately contrast that rejection with a direct call on a variable. The baseline uses `c.Inc()` even though `Inc` has a pointer receiver.

**Predict:** will this fail for the same reason as assigning `c` to the preceding interface?

```sh
GOTOOLCHAIN=local go run ./lessons/061-addressable-method-call/main.go
```

It prints `3`. The variable `c` is **addressable**: its address can be taken. Because `*Count` has the method, this call permits implicit address-taking; `c.Inc()` is shorthand here for `(&c).Inc()`.

**Disposable hypothetical edit:** replace only the call with `(&c).Inc()`. The result remains `3`, with exit status 0.

Separate the two questions:

| Question | Rule in these programs |
| --- | --- |
| May this addressable variable make the direct call? | Call syntax permits taking its address implicitly. |
| Does the value's type satisfy the interface? | The type's method set must contain the required method. |

Call convenience does not add a method to `Count`'s method set. Do not generalize from an addressable variable to every expression, or from a successful direct call to interface satisfaction. These lessons do not need method values or method expressions to establish that boundary.

## 4. An interface is not automatically a live view

Read [Goal 062](../goals/062-interface-payload.md) and its [source](../lessons/062-interface-payload/main.go). Here `Value` has a value receiver:

```go
func (c Count) Value() int { return c.N }
```

Both `Count` and `*Count` have that method in their method sets. The baseline's assignment and later mutation are this extract:

```go
	original := Count{N: 2}
	var i interface{ Value() int } = original
	original.N = 9
	fmt.Println(i.Value())
```

**Predict:** does the interface remember the variable `original`, or receive its value at assignment time?

```sh
GOTOOLCHAIN=local go run ./lessons/062-interface-payload/main.go
```

It prints `2`. Reason about an interface as holding a **dynamic type** and **dynamic value**. This is a semantic model, not a required physical memory layout.

| Step | Baseline interface state | `original.N` |
| --- | --- | --- |
| Assign `original` to `i` | dynamic type `Count`, copied struct with `N=2` | 2 |
| Assign 9 to `original.N` | same copied struct with `N=2` | 9 |
| Call `i.Value()` | value receiver reads the stored struct copy | 9 |

The last column describes the source variable, not the method result. The result remains 2.

**Disposable hypothetical edit:** change only the interface initializer to `&original`. The command now prints `9`. Its dynamic type is `*Count`, and its dynamic value is a copied pointer still targeting `original`. When the later call obtains a value receiver from that target, the target's field is already 9. A value receiver does not imply a snapshot taken when the pointer entered the interface.

Both runs obey copying. What differs is **which value** was copied: a struct containing an integer, or a pointer to that struct. Interface assignment is neither an automatic recursive clone nor an automatic live connection to the source binding.

## 5. Nil pointer payload versus nil interface

Finally, read [Goal 063](../goals/063-typed-nil-interface.md) and its [source](../lessons/063-typed-nil-interface/main.go). `*T` supplies the required method. The observation is this extract:

```go
	var p *T
	var i interface{ M() } = p
	fmt.Println(p == nil, i == nil)
```

**Predict both booleans before running:** does assigning a nil pointer necessarily produce a nil interface?

```sh
GOTOOLCHAIN=local go run ./lessons/063-typed-nil-interface/main.go
```

Expected stdout:

```text
true false
```

The zero-valued pointer `p` is nil. Assigning it to `i` nevertheless supplies dynamic type `*T` and a nil pointer value of that type. The interface therefore is not nil. A nil interface has neither a dynamic type nor a dynamic value.

**Disposable hypothetical edit:** change only the interface initializer from `p` to literal `nil`. Stdout becomes `true true`. The pointer variable is unchanged, but the interface now has no dynamic type or value.

No method invocation is needed as a nil test. These comparisons do not establish that arbitrary methods on nil pointers are safe; method behavior would depend on their bodies. Interface satisfaction answers which methods a type supplies, not whether a particular receiver value can safely execute arbitrary code. This nil distinction will matter again when the interface is an error result.

## Comprehension checks

1. **Why does removing `=` reject the assignment of `c`, but not the initialization from `2`?** The initializer is an untyped representable constant; `c` is a typed variable of the new distinct type. Equal numeric contents do not erase type identity. See [057 source](../lessons/057-defined-type-alias/main.go) and [goal](../goals/057-defined-type-alias.md).
2. **Does successful `c.Inc()` prove that `Count` satisfies `interface{ Inc() }`?** No. An addressable variable permits implicit address-taking for that call. The interface checks method sets, and this pointer-receiver method belongs to `*Count`. See [060 source](../lessons/060-interface-method-set/main.go)/[goal](../goals/060-interface-method-set.md) and [061 source](../lessons/061-addressable-method-call/main.go)/[goal](../goals/061-addressable-method-call.md).
3. **Why can the same value-receiver method return 2 in one interface run and 9 in the other?** One interface stores a struct copy; the other stores a pointer to a subsequently updated struct. Receiver copying occurs at the call and does not undo the pointer's sharing. See [062 source](../lessons/062-interface-payload/main.go) and [goal](../goals/062-interface-payload.md).
4. **What does `i != nil` establish in the typed-nil lesson?** That the interface is not the nil interface—not that its dynamic pointer is non-nil. No method call or panic occurs in the experiment. See [063 source](../lessons/063-typed-nil-interface/main.go) and [goal](../goals/063-typed-nil-interface.md).

Carry forward the sequence: identify the type, check its methods, then trace the copied payload. The next chapter applies these distinctions to variadic arguments and error contracts.
