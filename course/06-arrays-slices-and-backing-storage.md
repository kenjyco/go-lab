# Chapter 06 — Arrays, slices, and backing storage

[Course index](README.md) · Previous: [Strings, bytes, and runes](05-strings-bytes-and-runes.md) · Next: [Maps, structs, pointers, and parameters](07-maps-structs-pointers-and-parameters.md)

## Prerequisites and the question to carry

You should be able to trace an assignment, distinguish a variable from the value it holds, and follow a finite `for` loop. In the previous chapter, indexing a string let you read a byte but not write it. Here you'll write elements and ask: **When two variables are related by assignment, which later changes can one observe through the other?**

An array value contains its elements. A slice value describes a segment of an underlying array, also called its *backing array*. As you trace each example, distinguish changing the slice value in a variable from changing an element in that array.

## Replay discipline

Use Go 1.27 or newer and run each command from the repository root containing `go.mod`. The excerpts show the statements inside `main`; each example links to its complete file.

Predict before running the original program. To try an alternative, use a [disposable practice copy](README.md#create-a-disposable-practice-checkout): replace the marked line or region at that one location, then rerun the same command from the root of that copy. Each alternative starts from the original. The successful runs show standard output; the bounds experiment also shows what to look for on standard error when the program panics.

## 1. Array assignment copies element values

The [array assignment](../lessons/035-array-copy/main.go) example starts with `[2]int{2, 3}`, an array literal giving the two elements in order. The length is part of the type `[2]int`. The short declaration `b := a` initializes `b` with the value of `a`, and `[0]` selects the first element.

```go
	a := [2]int{2, 3}
	b := a
	b[0] = 9
	fmt.Println(a[0], b[0])
```

**Question** After the write to `b[0]`, what will the print read from each array?

```sh
go run ./lessons/035-array-copy/main.go
```

**Original output**

```text
2 9
```

**Answer** `b` starts with its own copy of the two integer values. The write changes its first element to `9`; the first element of `a` is still `2`. Copying element values isn't necessarily a deep copy: if an element itself refers to other storage, copying that value doesn't copy what it refers to.

**Try it.** Change the target of the write, not the initialization or the print.

**Original line**

```go
	b[0] = 9
```

**Replacement line**

```go
	a[0] = 9
```

**Question** What does the print show if the write goes to the array that supplied `b`'s starting value?

**Expected output after the edit**

```text
9 2
```

**Answer** The copy into `b` has already happened. Writing to `a` now changes only the first value printed.

## 2. Valid positions and copied iteration values

In the example that [indexes an array](../lessons/036-index-bounds/main.go), `a[i]` reads the element at the position stored in `i`. Go counts positions from zero.

```go
	a := [2]int{2, 3}
	i := 1
	fmt.Println(a[i])
```

**Question** Which element does `i` select, and what value will be printed?

```sh
go run ./lessons/036-index-bounds/main.go
```

**Original output**

```text
3
```

**Answer** Index `1` selects the second element. The valid indices run from zero through length minus one, so `1` is the last valid index here.

**Try it.** Increase the index by one, keeping it in a variable.

**Original line**

```go
	i := 1
```

**Replacement line**

```go
	i := 2
```

**Question** Does the program print an element now? If the index is invalid, when is it rejected?

**Expected panic headline after the edit**

```text
panic: runtime error: index out of range [2] with length 2
```

**Answer** `i` is a variable, so the invalid index is checked at runtime. Evaluating `a[i]` panics before `fmt.Println` can run. Standard output is empty, the panic is reported on standard error, and the command exits unsuccessfully. An out-of-range *constant* index would instead be rejected at compile time.

### Range gives you an index and an element value

In [range-element copies](../lessons/037-range-element-copy/main.go), `for i, v := range a` gives the loop body the current index `i` and the corresponding element value `v`. The blank identifier `_` discards the index in `_ = i`, keeping the program valid even though the original loop doesn't otherwise use `i`.

```go
	a := [2]int{2, 3}
	for i, v := range a {
		_ = i
		v = 9
		fmt.Println(v)
	}
	fmt.Println(a[0], a[1])
```

**Question** What does each execution of the loop body print, and what does the final line reveal about the array?

```sh
go run ./lessons/037-range-element-copy/main.go
```

**Original output**

```text
9
9
2 3
```

**Answer** Each `v` receives an integer value, not a way to access the array element itself. Assigning `9` to `v` changes what that iteration prints but doesn't write to `a`.

**Try it.** Use the index as the target of the write. Leave `_ = i` and both prints in place.

**Original line**

```go
		v = 9
```

**Replacement line**

```go
		a[i] = 9
```

**Question** When the body writes to `a[i]` instead, what will the print of `v` report on each iteration? What will the final print report?

**Expected output after the edit**

```text
2
3
9 9
```

**Answer** On the first iteration `v` already holds `2` when the write changes `a[0]`. On the second iteration it holds `3` when the write changes `a[1]`. Neither indexed write changes the value already in `v`, but both writes are visible in the final print. This example shows the difference between a copied `int` and an indexed write; it doesn't show that later array-range iterations always read the current original array after arbitrary mutations.

## 3. A slice has an extent and refers to storage

In the [slice view](../lessons/038-slice-extent/main.go) example, `a[:2]` starts at index zero (the omitted lower bound) and stops before index `2`. It doesn't copy the selected elements. `len(s)` reports how many elements are in the view, and `cap(s)` reports how far the view can extend from its starting position into the backing array in this example.

```go
	a := [3]int{2, 3, 4}
	s := a[:2]
	fmt.Println(len(s), cap(s))
```

**Question** Does the upper bound `2` set both printed numbers, or just one of them?

```sh
go run ./lessons/038-slice-extent/main.go
```

**Original output**

```text
2 3
```

**Answer** The slice includes two elements, but from its starting position there are three slots in the backing array, so its capacity is `3`. Length bounds indexing; capacity bounds extension. See [Slice expressions](https://go.dev/ref/spec#Slice_expressions) in the Go specification.

**Try it.** Change only the upper bound.

**Original line**

```go
	s := a[:2]
```

**Replacement line**

```go
	s := a[:1]
```

**Question** With this new view, how many positions can you index directly, and how many could the view extend to?

**Expected output after the edit**

```text
1 3
```

**Answer** Only index `0` is in the new length. The start and the end of the backing array haven't moved, so the view can still extend to length `3`. Capacity alone doesn't make an index valid.

### Reslicing changes a descriptor

Read [reslicing a copied descriptor](../lessons/039-slice-descriptor-copy/main.go). With both bounds omitted, `backing[:]` covers the entire array. Think of a slice value as a descriptor: it contains a reference to backing storage, a length, and a capacity. When reading `b = b[:2]`, separate forming the new view on the right from storing it in `b` on the left.

```go
	backing := [3]int{2, 3, 4}
	a := backing[:]
	b := a
	b = b[:2]
	fmt.Println(len(a), len(b))
```

**Question** Which length will the print read from `a`, and which from `b`?

```sh
go run ./lessons/039-slice-descriptor-copy/main.go
```

**Original output**

```text
3 2
```

**Answer** `b := a` copies the descriptor. The reslicing assignment replaces only the value in `b`, leaving the length recorded in `a` untouched. No element is written.

**Try it.** Shorten `b` further at the same assignment.

**Original line**

```go
	b = b[:2]
```

**Replacement line**

```go
	b = b[:1]
```

**Question** Does shortening the view to a single element change what `len(a)` reports?

**Expected output after the edit**

```text
3 1
```

**Answer** No. Only `b` receives the one-element descriptor; `a` still describes all three elements.

### Indexing can reach a shared element

Now compare [writing a shared element](../lessons/040-slice-shared-elements/main.go). This time the left side is `b[0]`, not `b`. It names an element rather than the variable holding the descriptor.

```go
	backing := [2]int{2, 3}
	a := backing[:]
	b := a
	b[0] = 9
	fmt.Println(a[0], b[0])
```

**Question** Will this print the same pair as the array copy in section 1? Trace where each indexed read goes.

```sh
go run ./lessons/040-slice-shared-elements/main.go
```

**Original output**

```text
9 9
```

**Answer** Both descriptors refer to the same backing array, and both start at its first element. The write reaches that element, so both reads see the new value. Assignment still copies a value; this time the copied value contains a reference to the same storage.

**Try it.** Change just the value written through `b`.

**Original line**

```go
	b[0] = 9
```

**Replacement line**

```go
	b[0] = 8
```

**Question** Which reads, if any, now report `8`? Does the write alter either view's extent?

**Expected output after the edit**

```text
8 8
```

**Answer** Both reads reach the same element again. The write doesn't change either descriptor: both slices still have length and capacity `2`.

## 4. Make chooses length and capacity separately

In [slice length and capacity](../lessons/041-make-slice/main.go), the built-in `make` supplies backing storage without a separately named array. In `make([]int, 1, 2)`, `[]int` is the slice type, and the next two arguments request a length and a capacity, in that order.

```go
	s := make([]int, 1, 2)
	fmt.Println(len(s), cap(s), s[0])
```

**Question** What three numbers will print, and which positions are already available for indexing?

```sh
go run ./lessons/041-make-slice/main.go
```

**Original output**

```text
1 2 0
```

**Answer** `make` returns the requested length and capacity with the backing elements initialized to their type's zero value, `0` for `int`. Only index `0` is within the initial length.

**Try it.** Increase the requested length while keeping the same capacity.

**Original line**

```go
	s := make([]int, 1, 2)
```

**Replacement line**

```go
	s := make([]int, 2, 2)
```

**Question** Which printed numbers change? Is the second position now indexable without reslicing?

**Expected output after the edit**

```text
2 2 0
```

**Answer** Only the reported length changes. Both positions are now within length, and both start at zero.

## 5. Append returns a descriptor; capacity determines sharing

The example [appending within capacity](../lessons/042-append-with-capacity/main.go) uses `append(a, 7)` to add one element after the existing elements and saves the returned slice in `b`. In the print, `a[:2][1]` first forms a view of length `2`, then reads index `1` through that view.

```go
	a := make([]int, 1, 2)
	b := append(a, 7)
	fmt.Println(len(a), len(b), a[:2][1])
```

**Question** What lengths will `a` and `b` report, and what will the extended view of `a` find in its second slot?

```sh
go run ./lessons/042-append-with-capacity/main.go
```

**Original output**

```text
1 2 7
```

**Answer** Trace the descriptor and the storage separately:

1. `make` gives `a` length `1` and capacity `2`.
2. Appending one element needs length `2`. The capacity is sufficient, so `append` must reuse the backing array and writes `7` at index `1`.
3. `b` receives the returned descriptor of length `2`. Nothing assigns a new descriptor to `a`, whose length remains `1`.
4. `a[:2]` temporarily extends the view within capacity, so its index `1` can read the appended value. Indexing `a[1]` directly would still be outside its length.

**Try it.** Keep the same starting slice and append a different value.

**Original line**

```go
	b := append(a, 7)
```

**Replacement line**

```go
	b := append(a, 8)
```

**Question** Which fields of the printed line reflect the new argument to `append`?

**Expected output after the edit**

```text
1 2 8
```

**Answer** Only the last field changes. The append writes the new value in the same slot and returns a view of the same length as before.

### When the result won't fit

In [appending beyond capacity](../lessons/043-append-new-storage/main.go), the original capacity is only `1`. The print checks the *first* element through each slice after a write through `b`; it doesn't print the appended element.

```go
	// Exceeding capacity requires new backing storage; no exact growth factor is guaranteed.
	a := make([]int, 1, 1)
	a[0] = 2
	b := append(a, 7)
	b[0] = 9
	fmt.Println(a[0], b[0])
```

**Question** After appending and then writing through `b[0]`, what value will each of the two reads find at index zero?

```sh
go run ./lessons/043-append-new-storage/main.go
```

**Original output**

```text
2 9
```

**Answer** Length `2` won't fit in capacity `1`. `append` uses new backing storage, copies the existing `2` into it, and adds `7` after it. The later write to `b[0]` changes only the copy in the new backing array.

**Try it.** Give `a` one spare slot without changing its starting length.

**Original line**

```go
	a := make([]int, 1, 1)
```

**Replacement line**

```go
	a := make([]int, 1, 2)
```

**Question** After the same append and the same indexed write, where does each read of index zero go now?

**Expected output after the edit**

```text
9 9
```

**Answer** The append now fits, so it must reuse the original backing array. Both reads reach the same first element, which the write changed to `9`; the second element is still `7`. The comparison shows when storage is shared, not how much extra capacity a growing append will choose. See [Appending to and copying slices](https://go.dev/ref/spec#Appending_and_copying_slices).

## 6. Zero length does not determine nil state

The [nil and empty slices](../lessons/044-nil-empty-slices/main.go) example creates one slice with a declaration that has no initializer and another with `make`. When `make` has only a type and a length, capacity defaults to that length. The print checks each slice's length and uses `== nil` to ask whether each is nil.

```go
	var a []int
	b := make([]int, 0)
	fmt.Println(len(a), len(b), a == nil, b == nil)
```

**Question** Do the two ways of obtaining a slice with no elements give the same result for the `nil` comparison?

```sh
go run ./lessons/044-nil-empty-slices/main.go
```

**Original output**

```text
0 0 true false
```

**Answer** The zero value of `[]int` is a nil slice. `make([]int, 0)` gives an initialized, non-nil slice of length zero. This distinction doesn't promise a distinct physical allocation for the initialized empty slice.

**Try it.** Initialize `a` the same way as `b`.

**Original line**

```go
	var a []int
```

**Replacement line**

```go
	a := make([]int, 0)
```

**Question** Which of the four printed fields, if any, will this change?

**Expected output after the edit**

```text
0 0 false false
```

**Answer** Only `a == nil` changes: `a` is still empty but is no longer nil. These are two comparisons to `nil`, not a comparison of slices to each other. Go does not permit slice-to-slice equality.

## 7. Independent elements require separate destination storage

The example [copying slice elements](../lessons/045-copy-slice-elements/main.go) starts with `[]int{2, 3}`, a slice literal that supplies two initial elements. The built-in `copy` takes the destination first and the source second. It writes into the existing destination and returns the number of elements copied (the smaller of the two lengths); this program ignores that count.

```go
	a := []int{2, 3}
	// copy transfers elements, not a recursive clone of storage they reference.
	b := make([]int, len(a))
	copy(b, a)
	b[0] = 9
	fmt.Println(a[0], b[0])
```

**Question** Which operation provides space for the destination elements, which fills it, and what pair will the print show after the write to `b[0]`?

```sh
go run ./lessons/045-copy-slice-elements/main.go
```

**Original output**

```text
2 9
```

**Answer** `make` gives `b` its own backing storage with room in its length for both elements. `copy` transfers the integer values into that storage. The later write changes only the first element of `b`.

**Try it.** Replace the two destination setup statements with one declaration. Keep the later indexed write and the print in place.

**Original region**

```go
	b := make([]int, len(a))
	copy(b, a)
```

**Replacement region**

```go
	b := a
```

**Question** With this setup, will the final print still show two different first-element values? Why?

**Expected output after the edit**

```text
9 9
```

**Answer** `b := a` copies only the descriptor, so there is now one shared first element. For independent integer elements, make the destination storage and copy into it explicitly. `copy` doesn't recursively clone storage referenced by more complex element values, and relying on append to separate storage can change the result when the starting capacity changes.

## Comprehension checks

**Question 1** Why can reslicing `b` leave `a` unchanged while writing `b[0]` affects both views?

**Answer 1** Reslicing replaces the descriptor in `b`; an indexed write changes an element that both descriptors can reach. Compare [reslicing a copied descriptor](../lessons/039-slice-descriptor-copy/main.go) with [writing a shared element](../lessons/040-slice-shared-elements/main.go).

**Question 2** Why does the spare-capacity example use `a[:2][1]` instead of `a[1]`?

**Answer 2** `a` still has length `1`. Its capacity allows the temporary view `a[:2]` to have length `2`, and index `1` is within that view's length. See [appending within capacity](../lessons/042-append-with-capacity/main.go).

**Question 3** Does changing the initial capacity from `1` to `2` merely make reuse more likely?

**Answer 3** No. In [appending beyond capacity](../lessons/043-append-new-storage/main.go), the capacity-`1` case must use new storage and prints `2 9`. With capacity `2`, the same append must reuse storage, so the later write is visible through both slices and the print shows `9 9`.

**Question 4** Does the bounds panic mean the compiler rejected the program?

**Answer 4** No. The example uses [a variable index](../lessons/036-index-bounds/main.go), so its invalid value triggers a panic at runtime. An out-of-range constant index would be rejected before the program ran.

**Question 5** What two questions help you trace assignments as you move on to maps, structs, pointers, and parameters?

**Answer 5** Ask what value was copied and what storage, if any, that value still refers to.
