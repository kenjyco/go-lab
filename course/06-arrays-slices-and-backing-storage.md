# Chapter 06 — Arrays, slices, and backing storage

[Course index](README.md) · Previous: [Strings, bytes, and runes](05-strings-bytes-and-runes.md) · Next: [Maps, structs, pointers, and parameters](07-maps-structs-pointers-and-parameters.md)

## Prerequisites and the question to carry

You should be able to trace assignment, distinguish a variable from its value, and follow a finite `for` loop. The previous chapter separated string byte positions from decoded rune values and showed that indexing does not necessarily permit mutation. Now ask: **when two variables are related by assignment, which later changes can one observe through the other?**

The answer depends on the value copied. An array contains element values. A slice describes a segment of backing storage. Copying that description is not copying the elements it describes. We will first separate those two levels, then use them to predict `append` and explicit element copying.

## Replay discipline

Start every command at the repository root, using installed **Go 1.27 or newer**. `GOTOOLCHAIN=local` selects that installed toolchain. The environment-variable prefix shown here is POSIX shell syntax; other shells need their own syntax for setting the same variable.

Predict before running each baseline. All controlled variants below are **disposable hypothetical edits**: make only the stated change in a disposable copy, repeat the identical command there, then rerun the unchanged baseline. Never edit the baseline for these experiments. Compare stdout, stderr, and exit status directly rather than masking a failure with a pipeline or later command.

These are finite, nonblocking `go run` programs; no external timeout is needed. Successful runs exit 0 with empty stderr. Every output below ends with a newline. These lessons observe programs directly, not through test assertions. The one failing variation is a runtime panic, not vet rejection, assertion failure, blocking, or a race.

## 1. Array assignment copies element values

Read [array assignment](../lessons/035-array-copy/main.go). An array's fixed length is part of its type: this example uses `[2]int`, not merely “some integers.” Assignment copies its element values.

**Predict:** after `b := a`, does writing `b[0]` change `a[0]`?

```sh
GOTOOLCHAIN=local go run ./lessons/035-array-copy/main.go
```

Expected stdout:

```text
2 9
```

Trace the values: `a` begins with elements 2 and 3; `b` receives those values; writing 9 to `b`'s first element leaves `a`'s first element at 2. **Disposable hypothetical edit:** replace only `b[0] = 9` with `a[0] = 9`. Predict which value stays unchanged before replaying. The output becomes `9 2`.

This is element-value copying, not a promise of recursive deep copying for every possible element type. Here the elements are integers, so there is no further referenced storage to consider. Keep that boundary in mind when we reach slices.

## 2. Valid positions and copied iteration values

Check how [the program indexes an array](../lessons/036-index-bounds/main.go). Extract:

```go
	a := [2]int{2, 3}
	i := 1
	fmt.Println(a[i])
```

**Predict:** is the last valid index 1 or 2?

```sh
GOTOOLCHAIN=local go run ./lessons/036-index-bounds/main.go
```

The baseline prints `3`. Valid indices are zero through length minus one. **Disposable hypothetical edit:** change only `i := 1` to `i := 2`. The variable index is now outside the array's length. The command exits nonzero, with empty stdout and an index-out-of-range panic on stderr; it does not print a successful element value. Stack paths and full diagnostics are not portable expected strings.

The failure occurs at runtime because `i` is a variable. A constant out-of-range index would instead be rejected at compile time. That distinction explains the experiment's choice of a variable; it is not an invitation to replace this bounded case with another failure.

Now read [range-element copies](../lessons/037-range-element-copy/main.go). Extract:

```go
	for i, v := range a {
		_ = i
		// Assigning v changes only the copy; assigning a[i] targets array storage.
		v = 9
		fmt.Println(v)
	}
```

**Predict:** will printing the array after this loop show two nines?

```sh
GOTOOLCHAIN=local go run ./lessons/037-range-element-copy/main.go
```

Expected stdout:

```text
9
9
2 3
```

The range element variable receives a copied `int`. Assigning to `v` changes that local value, not an array element. **Disposable hypothetical edit:** replace only `v = 9` with `a[i] = 9`, retaining `_ = i` and the print of `v`. Expected changed stdout:

```text
2
3
9 9
```

In the first body execution, `v` already holds 2 when the indexed write changes `a[0]`. Printing `v` still prints 2. The second execution similarly prints 3 while changing `a[1]`. This array-range experiment establishes the copied-int distinction. It does **not** establish that later array-range iterations always read the current original array after arbitrary intervening mutations; array-expression evaluation and more complex element values are outside this experiment.

## 3. A slice has an extent and refers to storage

Trace how the program forms [a slice view](../lessons/038-slice-extent/main.go). The expression `s := a[:2]` selects two elements of `[3]int{2, 3, 4}`. The slice gives access to the backing-array elements without copying them.

Two numbers answer different questions:

- **Length** bounds element indexing through this slice.
- **Capacity** limits extension from this slice's starting position into its backing array.

**Predict:** does selecting two elements also reduce capacity to two?

```sh
GOTOOLCHAIN=local go run ./lessons/038-slice-extent/main.go
```

The output is `2 3`. **Disposable hypothetical edit:** change only `a[:2]` to `a[:1]`. Output becomes `1 3`: shortening the visible extent has not moved the start or the backing array's end. Capacity is not extra permission to index beyond length; extension and indexing are separate operations.

Read [reslicing a copied descriptor](../lessons/039-slice-descriptor-copy/main.go). A useful model of a slice value is a descriptor containing length, capacity, and a reference to backing storage. Assignment copies that descriptor.

**Predict:** if `a` covers three elements, `b := a`, and only `b` is resliced, does `a` become shorter?

```sh
GOTOOLCHAIN=local go run ./lessons/039-slice-descriptor-copy/main.go
```

The baseline prints `3 2`. **Disposable hypothetical edit:** replace only `b = b[:2]` with `b = b[:1]`; output becomes `3 1`. Reslicing produces a new extent stored in `b`. It does not update the separate descriptor held by `a`.

But separate descriptors need not mean separate elements. Trace [writing a shared element](../lessons/040-slice-shared-elements/main.go). The program copies a slice over a two-element array and writes `b[0] = 9`.

**Predict:** should this match the array copy’s `2 9`?

```sh
GOTOOLCHAIN=local go run ./lessons/040-slice-shared-elements/main.go
```

It prints `9 9`. Both copied descriptors still refer to the same backing element. **Disposable hypothetical edit:** change only the assigned value from 9 to 8; output becomes `8 8`. Neither slice's length or capacity changes. Assignment has not acquired a new “reference assignment” rule: the slice value was copied, and that value includes a reference to shared storage.

## 4. Make chooses length and capacity separately

Read [slice length and capacity](../lessons/041-make-slice/main.go). Extract:

```go
	s := make([]int, 1, 2)
	fmt.Println(len(s), cap(s), s[0])
```

**Predict:** is the initial element unspecified, and does capacity make both positions immediately indexable?

```sh
GOTOOLCHAIN=local go run ./lessons/041-make-slice/main.go
```

The output is `1 2 0`. `make` provides initialized backing storage, with integer elements zeroed, and returns the requested length and capacity. Only index zero is within this slice's length. **Disposable hypothetical edit:** change only `make([]int, 1, 2)` to `make([]int, 2, 2)`. Output becomes `2 2 0`. The chosen length now includes both positions; zero initialization is unchanged.

## 5. Append returns a descriptor; capacity determines sharing

Read [appending within capacity](../lessons/042-append-with-capacity/main.go). **Predict:** which length changes when the returned slice is assigned to `b`?

```sh
GOTOOLCHAIN=local go run ./lessons/042-append-with-capacity/main.go
```

The output is `1 2 7`. Trace the operations:

1. `a := make([]int, 1, 2)` gives length 1, capacity 2.
2. `b := append(a, 7)` needs length 2. Capacity suffices, so append **must reuse** the backing array and writes 7 into its next element.
3. The returned descriptor gives `b` length 2. The descriptor in `a` still has length 1.
4. The print uses `a[:2][1]`: first extend the view within capacity, then index that extended view. It sees 7 in shared storage.

**Disposable hypothetical edit:** change only the appended value from 7 to 8. Output becomes `1 2 8`. This confirms shared storage without pretending that `a`'s length changed.

Contrast [appending beyond capacity](../lessons/043-append-new-storage/main.go). Extract:

```go
	a := make([]int, 1, 1)
	a[0] = 2
	b := append(a, 7)
	b[0] = 9
```

**Predict:** does the last write still reach `a`?

```sh
GOTOOLCHAIN=local go run ./lessons/043-append-new-storage/main.go
```

The baseline prints `2 9`. Appending requires length 2, but capacity is only 1. New backing storage is required; the existing element value is copied there before the append completes. The later `b[0]` write reaches the new storage, not `a`'s old storage.

**Disposable hypothetical edit:** change only the initial capacity from 1 to 2. Before replaying, trace the same statements with sufficient capacity. Output becomes `9 9`: reuse is required, so both first-element accesses reach the same element. No exact growth factor or excess capacity is guaranteed when new storage is needed. These outputs demonstrate sharing versus separation, not an allocation-size formula.

## 6. Zero length does not determine nil state

Compare [nil and empty slices](../lessons/044-nil-empty-slices/main.go). **Predict:** must two zero lengths imply the same nil state?

```sh
GOTOOLCHAIN=local go run ./lessons/044-nil-empty-slices/main.go
```

The output is `0 0 true false`. The declaration `var a []int` gives the nil zero value. `b := make([]int, 0)` gives a non-nil slice of length zero. This semantic distinction does not promise a distinct physical allocation for the initialized empty slice.

**Disposable hypothetical edit:** replace only `var a []int` with `a := make([]int, 0)`. Output becomes `0 0 false false`. The program compares each slice to `nil`; it does not compare slices to one another. Slice-to-slice equality is not permitted by the comparison rules.

## 7. Independent elements require separate destination storage

Read [copying slice elements](../lessons/045-copy-slice-elements/main.go). Extract:

```go
	b := make([]int, len(a))
	copy(b, a)
	b[0] = 9
	fmt.Println(a[0], b[0])
```

Here `a` starts as `[]int{2, 3}`. **Predict:** which operation supplies storage, and which transfers values?

```sh
GOTOOLCHAIN=local go run ./lessons/045-copy-slice-elements/main.go
```

Output is `2 9`. `make` supplies separate destination elements; `copy` fills that existing destination with source element values. The later write reaches only `b`'s storage. **Disposable hypothetical edit:** replace just the two allocation-and-copy statements with `b := a`. Output becomes `9 9`, returning to descriptor copying and shared elements.

For these integers, separate destination elements give the desired independence. `copy` is not a recursive clone of storage referenced by more complex elements. Nor should accidental append reallocation be treated as an explicit copying strategy: the append experiment showed how changing capacity changes sharing.

## Comprehension checks

1. **Why can reslicing `b` leave `a` unchanged while writing `b[0]` affects both?** Reslicing replaces one copied descriptor; indexing reaches shared backing elements. The experiments deliberately isolate those operations: [reslicing a copied descriptor](../lessons/039-slice-descriptor-copy/main.go), [writing a shared element](../lessons/040-slice-shared-elements/main.go).
2. **Why does the spare-capacity example use `a[:2][1]`, not simply rely on capacity for indexing?** `a` retains length 1. Capacity permits extending the view to length 2; only then is index 1 within length. See [appending within capacity](../lessons/042-append-with-capacity/main.go).
3. **Does changing the initial capacity merely make reuse more likely?** No. Sufficient capacity requires reuse; insufficient capacity requires new backing storage. That causal change explains `2 9` versus `9 9`. See [appending beyond capacity](../lessons/043-append-new-storage/main.go).
4. **Does the out-of-bounds panic mean the compiler rejected the program?** No. Its variable index is checked at runtime and panics. Compile rejection of an invalid constant index is a different boundary. See [a variable index](../lessons/036-index-bounds/main.go).

Carry forward two questions: **what value was copied, and what storage does that value still refer to?** They will organize the next chapter's treatment of maps, structs, pointers, and parameters without turning ordinary assignment into several unrelated rules.
